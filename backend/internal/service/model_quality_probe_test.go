//go:build unit

// SEERCAT-CUSTOM(model-quality) — no external requests or real credentials.
package service

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai_compat"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

type modelQualityTransport struct {
	queuedHTTPUpstream
	accountID int64
	proxy     string
	err       error
}

func (m *modelQualityTransport) DoWithTLS(req *http.Request, proxy string, id int64, concurrency int, profile *tlsfingerprint.Profile) (*http.Response, error) {
	m.accountID, m.proxy = id, proxy
	if m.err != nil {
		m.requests = append(m.requests, req)
		return nil, m.err
	}
	return m.queuedHTTPUpstream.DoWithTLS(req, proxy, id, concurrency, profile)
}

func TestModelQualityProbeRequests(t *testing.T) {
	const responses = `{"status":"completed","model":"reported","output":[{"type":"message","content":[{"type":"output_text","text":"<html/>"}]}]}`
	const chat = `{"model":"reported","choices":[{"message":{"content":"<html/>"},"finish_reason":"stop"}]}`
	const claude = `{"model":"reported","type":"message","content":[{"type":"text","text":"<html/>"}],"stop_reason":"end_turn"}`
	const gemini = `{"modelVersion":"reported","candidates":[{"content":{"parts":[{"text":"<html/>"}]},"finishReason":"STOP"}]}`
	for _, tc := range []struct {
		name, platform, typ, model, effort, response, path, auth, prompt string
	}{
		{"responses", PlatformOpenAI, AccountTypeAPIKey, "gpt-5.4", "high", responses, "/v1/responses", "Authorization", "input.0.content.0.text"},
		{"oauth", PlatformOpenAI, AccountTypeOAuth, "gpt-5.4", "medium", responses, "/backend-api/codex/responses", "Authorization", "input.0.content.0.text"},
		{"setup", PlatformOpenAI, AccountTypeSetupToken, "gpt-5.4", "", responses, "/backend-api/codex/responses", "Authorization", "input.0.content.0.text"},
		{"chat", PlatformOpenAI, AccountTypeAPIKey, "gpt-5.4", "low", chat, "/v1/chat/completions", "Authorization", "messages.0.content"},
		{"claude", PlatformAnthropic, AccountTypeAPIKey, "claude-sonnet-4-6", "", claude, "/v1/messages", "X-Api-Key", "messages.0.content"},
		{"claude-oauth", PlatformAnthropic, AccountTypeOAuth, "claude-sonnet-4-6", "", claude, "/v1/messages", "Authorization", "messages.0.content"},
		{"gemini", PlatformGemini, AccountTypeAPIKey, "gemini-2.5-pro", "", gemini, "/v1beta/models/gemini-2.5-pro:streamGenerateContent", "X-Goog-Api-Key", "contents.0.parts.0.text"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := &modelQualityTransport{}
			m.responses = []*http.Response{newJSONResponse(200, tc.response)}
			s := &AccountTestService{httpUpstream: m, cfg: &config.Config{}}
			proxy := &Proxy{ID: 5, Protocol: "http", Host: "proxy.example", Port: 8080, Status: StatusActive}
			a := &Account{
				ID: 42, Platform: tc.platform, Type: tc.typ,
				Credentials: map[string]any{"api_key": "test-key", "access_token": "test-token", "model_mapping": map[string]any{"alias": tc.model}},
				Extra:       map[string]any{openai_compat.ExtraKeyResponsesSupported: tc.name != "chat"},
				Proxy:       proxy, ProxyID: &proxy.ID,
			}
			out, err := s.ProbeModelQuality(context.Background(), a, "alias", tc.effort, nil)
			require.NoError(t, err)
			require.Equal(t, tc.model, out.UpstreamModel)
			require.Equal(t, "reported", out.ResponseModel)
			require.Equal(t, "<html/>", out.Text)
			require.Positive(t, out.TTFTMS)
			require.Equal(t, a.ID, m.accountID)
			require.Equal(t, proxy.URL(), m.proxy)
			require.Len(t, m.requests, 1)
			req := m.requests[0]
			require.Equal(t, http.MethodPost, req.Method)
			require.Equal(t, tc.path, req.URL.Path)
			expected := "test-key"
			if a.IsOAuth() {
				expected = "test-token"
			}
			if tc.auth == "Authorization" {
				expected = "Bearer " + expected
			}
			require.Equal(t, expected, req.Header.Get(tc.auth))
			body, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			require.Equal(t, 1, strings.Count(string(body), ModelQualityPrompt))
			obj := gjson.ParseBytes(body)
			require.Equal(t, ModelQualityPrompt, obj.Get(tc.prompt).Str)
			require.Empty(t, obj.Get("instructions").Str)
			require.False(t, obj.Get("system").Exists())
			if tc.platform != PlatformGemini {
				require.Equal(t, tc.model, obj.Get("model").Str)
				require.True(t, obj.Get("stream").Bool())
			}
			effortField := "reasoning.effort"
			if tc.name == "chat" {
				effortField = "reasoning_effort"
			}
			require.Equal(t, tc.effort, obj.Get(effortField).Str)
			require.Equal(t, tc.effort != "", obj.Get(effortField).Exists())
		})
	}
}

func TestModelQualityProbeSkipAndPassthrough(t *testing.T) {
	a := &Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: map[string]any{
		"model_mapping": map[string]any{"alias": "gpt-5.4", "image": "gpt-image-1"},
	}}
	require.Equal(t, "unsupported_model", modelQualityAccountSkip(a, "not-allowed", ""))
	require.Equal(t, "unsupported_model", modelQualityAccountSkip(a, "image", ""))
	require.Equal(t, "unsupported_effort", modelQualityAccountSkip(a, "alias", "custom"))
	require.Equal(t, "", modelQualityAccountSkip(a, "alias", "xhigh"))
	a.Extra = map[string]any{"openai_passthrough": true}
	require.Equal(t, "alias", modelQualityUpstreamModel(a, "alias"))
	a.Platform = PlatformAnthropic
	require.Equal(t, "unsupported_effort", modelQualityAccountSkip(a, "alias", "medium"))
	a = &Account{Platform: PlatformGemini, Type: AccountTypeAPIKey}
	require.Equal(t, "unsupported_model", modelQualityAccountSkip(a, "../test", ""))
	a.Type = AccountTypeOAuth
	require.Equal(t, "unsupported_account", modelQualityAccountSkip(a, "gemini-2.5-pro", ""))
	a.Platform = "other"
	require.Equal(t, "unsupported_platform", modelQualityAccountSkip(a, "test", ""))
}

func TestModelQualityProbeNoMutationOrRetry(t *testing.T) {
	for _, tc := range []struct {
		want         string
		status       int
		transportErr error
	}{
		{"HTTP 429", 429, nil}, {"HTTP 401", 401, nil}, {"HTTP 503", 503, nil},
		{"upstream_error", 200, nil}, {"upstream_error", 0, errors.New("request failed: test-key")},
	} {
		t.Run(tc.want, func(t *testing.T) {
			m := &modelQualityTransport{err: tc.transportErr}
			m.responses = []*http.Response{newJSONResponse(tc.status, `{"error":{"message":"test-key"}}`)}
			repo := &openAIAccountTestRepo{}
			s := &AccountTestService{httpUpstream: m, cfg: &config.Config{}, accountRepo: repo}
			a := &Account{ID: 42, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: map[string]any{"api_key": "test-key"}}
			out, err := s.ProbeModelQuality(context.Background(), a, "gpt-5.4", "", nil)
			require.EqualError(t, err, tc.want)
			require.Empty(t, out.Text)
			require.Len(t, m.requests, 1)
			require.Zero(t, repo.setErrorID)
			require.Zero(t, repo.rateLimitedID)
			require.Zero(t, repo.clearedErrorID)
			require.Nil(t, repo.updatedExtra)
		})
	}
	m := &modelQualityTransport{}
	s := &AccountTestService{httpUpstream: m, cfg: &config.Config{}}
	a := &Account{ID: 42, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: map[string]any{}}
	_, err := s.ProbeModelQuality(context.Background(), a, "gpt-5.4", "", nil)
	require.EqualError(t, err, "missing_credentials")
	a.Credentials = map[string]any{"api_key": "test-key", "base_url": "file:///path"}
	_, err = s.ProbeModelQuality(context.Background(), a, "gpt-5.4", "", nil)
	require.EqualError(t, err, "invalid_upstream")
	a.ProxyID = &a.ID
	_, err = s.ProbeModelQuality(context.Background(), a, "gpt-5.4", "", nil)
	require.EqualError(t, err, "proxy_unavailable")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = s.ProbeModelQuality(ctx, a, "gpt-5.4", "", nil)
	require.ErrorIs(t, err, context.Canceled)
	require.Empty(t, m.requests)
}

func TestModelQualityProbeStream(t *testing.T) {
	for _, tc := range []struct {
		name, stream string
		reasoning    int64
	}{
		{"responses", `: keepalive
event: response.created
data: {"response":{"model":"actual"}}

event: response.output_text.delta
data: {"delta":
data: "<svg>鹈鹕"}

data: {"type":"response.output_text.delta","delta":"</svg>"}
data: {"type":"response.output_text.done","text":"<svg>鹈鹕</svg>"}
data: {"type":"response.completed","response":{"status":"completed","usage":{"input_tokens":13,"output_tokens":17,"output_tokens_details":{"reasoning_tokens":3}}}}
`, 3},
		{"item only", `data: {"type":"response.output_item.done","item":{"type":"message","content":[{"type":"output_text","text":"<svg>鹈鹕</svg>"}]}}

data: {"type":"response.completed","response":{"status":"completed","model":"actual","usage":{"input_tokens":13,"output_tokens":17}}}
`, 0},
		{"chat", `event: message
data: {"model":"actual","choices":[{"delta":{"reasoning_content":"ignore"}}]}

data: {"choices":[{"delta":{"content":"<svg>鹈鹕</svg>"}}]}

data: {"choices":[{"delta":{},"finish_reason":"stop"}]}

data: {"choices":[],"usage":{"prompt_tokens":13,"completion_tokens":17,"completion_tokens_details":{"reasoning_tokens":3}}}

data: [DONE]
`, 3},
		{"claude", `event: message_start
data: {"message":{"model":"actual","usage":{"input_tokens":13}}}

event: content_block_delta
data: {"delta":{"type":"thinking_delta","thinking":"ignore"}}

event: content_block_delta
data: {"delta":{"type":"text_delta","text":"<svg>鹈鹕</svg>"}}

event: message_delta
data: {"delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":17}}

event: message_stop
data: {}
`, 0},
		{"gemini", `data: {"modelVersion":"actual","candidates":[{"content":{"parts":[{"thought":true,"text":"ignore"},{"text":"<svg>鹈鹕"}]}}]}

data: {"candidates":[{"content":{"parts":[{"text":"</svg>"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":13,"candidatesTokenCount":17,"thoughtsTokenCount":3}}
`, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out ModelQualityOutput
			body := iotest.OneByteReader(strings.NewReader(strings.ReplaceAll(tc.stream, "\n", "\r\n")))
			require.NoError(t, readModelQualityResponse(t.Context(), body, time.Now(), &out, nil))
			require.Equal(t, "actual", out.ResponseModel)
			require.Equal(t, "<svg>鹈鹕</svg>", out.Text)
			require.Equal(t, int64(13), out.InputTokens)
			require.Equal(t, int64(17), out.OutputTokens)
			require.Equal(t, tc.reasoning, out.ReasoningTokens)
			require.Positive(t, out.TTFTMS)
		})
	}
}

func TestModelQualityProbeIncompleteOrOversized(t *testing.T) {
	const delta = "data: {\"type\":\"response.output_text.delta\",\"delta\":\"partial\"}\n\n"
	for _, tc := range []struct{ body, code string }{
		{delta, "incomplete_response"},
		{delta + "data: [DONE]\n", "incomplete_response"},
		{delta + `data: {"type":"response.failed","response":{"error":{"message":"secret"}}}`, "upstream_error"},
		{delta + `data: {"type":"response.incomplete"}`, "incomplete_response"},
		{delta + `data: {"type":"response.completed","response":{"error":{"message":"secret"}}}`, "upstream_error"},
		{`{"choices":[{"message":{"content":"partial"},"finish_reason":"length"}]}`, "incomplete_response"},
		{`{"type":"message","stop_reason":"max_tokens"}`, "incomplete_response"},
		{`{"candidates":[{"finishReason":"SAFETY"}]}`, "incomplete_response"},
		{`{"status":"completed","output":[]}`, "empty_output"},
		{`{"status":"completed","output_text":"` + strings.Repeat("a", modelQualityTextLimit+1) + `"}`, "output_too_large"},
		{delta + `data: {"type":"response.output_text.delta","delta":"` + strings.Repeat("a", modelQualityTextLimit) + `"}`, "output_too_large"},
		{`data: INVALID`, "invalid_response"},
		{"{\"status\":\"completed\",\"output_text\":\"\xff\"}", "invalid_response"},
	} {
		var out ModelQualityOutput
		err := readModelQualityResponse(t.Context(), strings.NewReader(tc.body), time.Now(), &out, nil)
		require.EqualError(t, err, tc.code)
		require.Empty(t, out.Text)
	}
}
