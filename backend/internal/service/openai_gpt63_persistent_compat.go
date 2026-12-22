package service

import (
	"fmt"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// SEERCAT-CUSTOM(gpt63-persistent): some relays expect the UI spelling
// instead of the Codex wire value. Apply only after model and group policy
// resolution. Never modify the client's bytes, which can be retried elsewhere.
const openAIGPT63PersistentCompatKey = "openai_gpt63_persistent_compat"

func rewriteGPT63PersistentForAccount(account *Account, model string, body []byte) ([]byte, bool, error) {
	if account == nil || (!account.IsOpenAIApiKey() && !account.IsOpenAIOAuth()) ||
		!account.getExtraBool(openAIGPT63PersistentCompatKey) {
		return body, false, nil
	}
	root := parseRawJSONView(body)
	if model == "" {
		model = root.Get("model").String()
	}
	if openai.GPT63ModelID(model) == "" {
		return body, false, nil
	}

	// Keep historical configuration updates intact. Only the active update
	// can override the turn effort, as in applyReasoningEffortPolicy.
	paths := []string{"reasoning.effort", "reasoning_effort"}
	if input := root.Get("input"); input.IsArray() {
		active := -1
		input.ForEach(func(key, item gjson.Result) bool {
			if item.Get("type").Str != responsesConfigurationUpdate {
				return true
			}
			value := strings.TrimSpace(item.Get("reasoning.effort").Str)
			if isGPT63PersistentEffort(model, value) {
				active = int(key.Int())
			} else if normalizeReasoningEffortMappingSource(value) != "" || value == "persistent" {
				active = -1
			}
			return true
		})
		if active >= 0 {
			paths = append(paths, fmt.Sprintf("input.%d.reasoning.effort", active))
		}
	}
	out, changed := body, false
	for _, path := range paths {
		if !isGPT63PersistentEffort(model, root.Get(path).Str) {
			continue
		}
		next, err := sjson.SetBytes(out, path, "persistent")
		if err != nil {
			return body, false, fmt.Errorf("rewrite GPT-6.3 %s: %w", path, err)
		}
		out, changed = next, true
	}
	return out, changed, nil
}

// SEERCAT-CUSTOM(gpt63-persistent): a compact retry may switch models in
// either direction. Apply the model policy to the wire only, so retry edits
// (e.g. removing rejected fields) never inherit the previous model's effort.
func (a *gpt63PersistentAttempt) outboundBody(model string, body []byte) ([]byte, error) {
	out, changed, err := enforceOpenAIGPT63PersistentCeilingFromContext(a.ctx, a.account, model, body)
	if IsReasoningEffortPolicyDenied(err) {
		writeOpenAIReasoningEffortPolicyDeniedResponse(a.c, err)
	}
	a.policyChanged = changed
	return out, err
}
