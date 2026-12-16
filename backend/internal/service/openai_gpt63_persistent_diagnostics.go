package service

import (
	"context"
	"net/http"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

// SEERCAT-CUSTOM(gpt63-persistent): only fixed labels and flags enter the
// existing Ops error JSON. No prompt, model text, credentials or raw fields.
type gpt63PersistentDiagnostics struct {
	Enabled         bool   `json:"enabled"`
	Effort          string `json:"effort"`
	Converted       bool   `json:"converted"`
	GroupCeiling    string `json:"group_ceiling,omitempty"`
	HistoryDisabled bool   `json:"history_disabled,omitempty"`
}

// This scope is local to one forward call. Inspect the actual outgoing JSON
// only when that attempt added an error. Never store the body on Gin, a log
// event or an asynchronous task. An in-place retry closes the previous scope
// before building the next HTTP request.
type gpt63PersistentAttempt struct {
	ctx           context.Context
	c             *gin.Context
	account       *Account
	policyChanged bool
	request       *http.Request
	first         int
	body          []byte
}

func (a *gpt63PersistentAttempt) events() []*OpsUpstreamErrorEvent {
	raw, _ := a.c.Get(OpsUpstreamErrorsKey)
	events, _ := raw.([]*OpsUpstreamErrorEvent)
	return events
}

func (a *gpt63PersistentAttempt) start(upstream *http.Request, body []byte) {
	if a.c == nil || a.c.Request == nil || a.account == nil || a.account.ID <= 0 ||
		(!a.account.IsOpenAIApiKey() && !a.account.IsOpenAIOAuth()) ||
		upstream == nil || upstream.URL == nil || !strings.HasSuffix(strings.TrimRight(upstream.URL.Path, "/"), "/responses") {
		return
	}
	a.request = a.c.Request
	a.first = len(a.events())
	a.body = body
}

func (a *gpt63PersistentAttempt) finish() {
	body := a.body
	a.body = nil
	if len(body) == 0 || a.c.Request != a.request {
		return
	}
	events := a.events()
	if len(events) <= a.first {
		return
	}
	root := parseRawJSONView(body)
	if openai.GPT63ModelID(root.Get("model").Str) == "" {
		return
	}
	var diag *gpt63PersistentDiagnostics
	for _, event := range events[a.first:] {
		if event == nil || event.Platform != PlatformOpenAI || event.AccountID != a.account.ID || event.GPT63Persistent != nil {
			continue
		}
		if diag == nil {
			ceiling, _ := openAIGPT63PersistentLimits(a.ctx)
			diag = gpt63PersistentSummary(root, a.account.getExtraBool(openAIGPT63PersistentCompatKey), a.policyChanged, ceiling)
		}
		event.GPT63Persistent = diag
	}
}

func gpt63PersistentSummary(root gjson.Result, enabled, changed bool, ceiling string) *gpt63PersistentDiagnostics {
	diag := &gpt63PersistentDiagnostics{Enabled: enabled, Effort: "missing"}
	if strings.TrimSpace(ceiling) != "" {
		diag.GroupCeiling = NormalizeMaxReasoningEffort(ceiling)
		if diag.GroupCeiling == "" {
			diag.GroupCeiling = "other"
		}
	}
	for _, path := range []string{"reasoning.effort", "reasoning_effort"} {
		if v := root.Get(path); v.Exists() && strings.TrimSpace(v.Str) != "" {
			diag.Effort = gpt63DiagnosticEffort(v)
			break
		}
	}
	// A later configuration update overrides the effort for this turn. An
	// older disabled update can legitimately remain in the transmitted history.
	latest := ""
	if input := root.Get("input"); input.IsArray() {
		input.ForEach(func(_, item gjson.Result) bool {
			if item.Get("type").Str != responsesConfigurationUpdate {
				return true
			}
			v := item.Get("reasoning.effort")
			value := strings.TrimSpace(v.Str)
			// Match rewriteGPT63PersistentForAccount: blank and unrecognized
			// entries do not supersede an earlier valid configuration update.
			if strings.EqualFold(value, "disabled") || value == "persistent" || normalizeReasoningEffortMappingSource(value) != "" {
				diag.HistoryDisabled = diag.HistoryDisabled || latest == "disabled"
				latest = gpt63DiagnosticEffort(v)
			}
			return true
		})
	}
	if latest != "" {
		diag.Effort = latest
	}
	// Without a ceiling, the sole change made by the final policy hook is
	// the compatibility rewrite. A client-supplied persistent is not a conversion.
	diag.Converted = enabled && changed && diag.GroupCeiling == ""
	return diag
}

func gpt63DiagnosticEffort(v gjson.Result) string {
	switch strings.ToLower(strings.TrimSpace(v.Str)) {
	case "disabled":
		return "disabled"
	case "persistent":
		return "persistent"
	case "none":
		return "none"
	}
	if known := NormalizeMaxReasoningEffort(v.Str); known != "" {
		return known
	}
	return "other"
}
