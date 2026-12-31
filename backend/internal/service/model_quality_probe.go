// SEERCAT-CUSTOM(model-quality) — single-account, single-request pelican probe.
package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/openai_compat"
)

func modelQualityAccountSkip(a *Account, model, effort string) string {
	if a == nil || a.IsShadow() || a.IsOpenAIAgentIdentity() || a.IsSyntheticUITest() {
		return "unsupported_account"
	}
	switch a.Platform {
	case PlatformOpenAI, PlatformAnthropic:
		if !a.IsOAuth() && a.Type != AccountTypeAPIKey {
			return "unsupported_account"
		}
	case PlatformGemini:
		if a.Type != AccountTypeAPIKey {
			return "unsupported_account"
		}
	default:
		return "unsupported_platform"
	}
	if effort != "" && (a.Platform != PlatformOpenAI ||
		(effort != "low" && effort != "medium" && effort != "high" && effort != "xhigh")) {
		return "unsupported_effort"
	}
	if strings.TrimSpace(model) == "" || !a.IsModelSupported(model) {
		return "unsupported_model"
	}
	mapped := modelQualityUpstreamModel(a, model)
	if mapped == "" || isOpenAIImageModel(mapped) || isGeminiImageOutputModel(mapped) ||
		(a.Platform == PlatformGemini && !IsSafeGeminiModelPathSegment(mapped)) {
		return "unsupported_model"
	}
	return ""
}

func modelQualityUpstreamModel(a *Account, model string) string {
	if !a.IsOpenAIPassthroughEnabled() && !a.IsAnthropicAPIKeyPassthroughEnabled() {
		model = a.GetMappedModel(model)
	}
	if a.Platform == PlatformOpenAI && a.IsOAuth() {
		model = normalizeOpenAIModelForUpstream(a, model)
	}
	return strings.TrimSpace(model)
}

// ProbeModelQuality bypasses the scheduler: never retry, refresh credentials,
// recover an account, or turn an upstream error into a persistent state change.
// Only stable error codes can leave this method, never URLs, bodies or headers.
func (s *AccountTestService) ProbeModelQuality(ctx context.Context, a *Account, model, effort string, report func(ModelQualityProgress) error) (ModelQualityOutput, error) {
	var out ModelQualityOutput
	if err := ctx.Err(); err != nil {
		return out, err
	}
	if code := modelQualityAccountSkip(a, model, effort); code != "" {
		return out, errors.New(code)
	}
	out.UpstreamModel = modelQualityUpstreamModel(a, model)
	if s == nil || s.httpUpstream == nil {
		return out, errors.New("probe_unavailable")
	}
	var proxyURL string
	if a.ProxyID != nil {
		if a.Proxy == nil || a.Proxy.IsExpired(time.Now()) || (a.Proxy.Status != "" && !a.Proxy.IsActive()) {
			return out, errors.New("proxy_unavailable")
		}
		proxyURL = a.Proxy.URL()
	}
	token := a.GetCredential("api_key")
	if a.IsOAuth() {
		token = a.GetCredential("access_token")
	}
	if strings.TrimSpace(token) == "" {
		return out, errors.New("missing_credentials")
	}
	req, err := s.modelQualityRequest(ctx, a, model, out.UpstreamModel, effort, token)
	if err != nil {
		return out, errors.New("invalid_upstream")
	}
	start := time.Now()
	var resp *http.Response
	if a.Platform == PlatformOpenAI {
		resp, err = s.doOpenAIAccountTestUpstream(req, proxyURL, a, true)
	} else {
		resp, err = s.httpUpstream.DoWithTLS(req, proxyURL, a.ID, a.Concurrency, s.tlsFPProfileService.ResolveTLSProfile(a))
	}
	if resp != nil && resp.Body != nil {
		defer resp.Body.Close()
	}
	if ctx.Err() != nil {
		return out, ctx.Err()
	}
	if err != nil || resp == nil || resp.Body == nil {
		return out, errors.New("upstream_error")
	}
	if resp.StatusCode != http.StatusOK {
		return out, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	err = readModelQualityResponse(ctx, resp.Body, start, &out, report)
	if ctx.Err() != nil {
		out.Text = ""
		return out, ctx.Err()
	}
	return out, err
}

func (s *AccountTestService) modelQualityRequest(ctx context.Context, a *Account, requested, model, effort, token string) (*http.Request, error) {
	if a.Platform == PlatformGemini {
		data, err := json.Marshal(map[string]any{
			"contents": []map[string]any{{"role": "user", "parts": []map[string]string{{"text": ModelQualityPrompt}}}},
		})
		if err != nil {
			return nil, err
		}
		req, err := s.buildGeminiAPIKeyRequest(ctx, a, model, data)
		if err != nil {
			return nil, err
		}
		a.ApplyHeaderOverrides(ctx, req.Header)
		return req, nil
	}

	var base string
	if !a.IsOAuth() {
		base = a.GetBaseURL()
		if a.Platform == PlatformOpenAI {
			base = a.GetOpenAIBaseURL()
		}
		var err error
		base, err = s.validateUpstreamBaseURL(base)
		if err != nil {
			return nil, err
		}
	}

	var url string
	var payload map[string]any
	chat := a.Platform == PlatformOpenAI && !a.IsOAuth() && !openai_compat.ShouldUseResponsesAPI(a.Extra)
	switch {
	case a.Platform == PlatformAnthropic:
		url = testClaudeAPIURL
		if !a.IsOAuth() {
			url = buildAnthropicMessagesURL(base)
		}
		payload = createOpenAIChatCompletionsTestPayload(model, ModelQualityPrompt)
		payload["max_tokens"] = 8192
	case chat:
		url = buildOpenAIChatCompletionsURL(base)
		payload = createOpenAIChatCompletionsTestPayload(model, ModelQualityPrompt)
		payload["stream_options"] = map[string]bool{"include_usage": true}
		if effort != "" {
			payload["reasoning_effort"] = effort
		}
	default:
		payload = map[string]any{
			"model": model, "stream": true,
			"input": []map[string]any{{"role": "user", "content": []map[string]string{{"type": "input_text", "text": ModelQualityPrompt}}}},
		}
		if a.IsOAuth() {
			url = chatgptCodexAPIURL
			payload["store"] = false
			payload["instructions"] = ""
		} else {
			url = buildOpenAIResponsesURLForPlatform(a.Platform, base)
		}
		if effort != "" {
			payload["reasoning"] = map[string]string{"effort": effort}
		}
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	if a.Platform == PlatformOpenAI {
		ctx = WithHTTPUpstreamProfile(ctx, HTTPUpstreamProfileOpenAI)
		body, _, err = rewriteGPT63PersistentForAccount(a, model, body)
		if err != nil {
			return nil, err
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "text/event-stream")
	if a.Platform == PlatformAnthropic {
		return req, s.applyClaudeAccountTestHeaders(req, a, token, requested)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	if a.IsOAuth() {
		req.Host = "chatgpt.com"
		req.Header.Set("OpenAI-Beta", "responses=experimental")
		identity := resolveCodexOutboundIdentity("")
		req.Header.Set("Originator", identity.originator)
		req.Header.Set("User-Agent", identity.userAgent)
		setOpenAIChatGPTAccountHeaders(req.Header, a)
		enforceCodexIdentityHeadersWithUA(req.Header, a.GetOpenAIUserAgent())
	} else if !chat && !isOfficialOpenAIModelsBaseURL(url) {
		applyOpenAICodexProbeHeaders(req.Header)
	}
	a.ApplyHeaderOverrides(ctx, req.Header)
	return req, nil
}
