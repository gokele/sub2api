//go:build unit

package service

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// SEERCAT-CUSTOM(gpt63-persistent): observe real HTTP and in-band SSE failures
// from a local upstream double. Neither source prompts nor credentials may leak.
func TestGPT63PersistentFailureDiagnostics(t *testing.T) {
	const failed = `{"type":"response.failed","response":{"id":"resp_local","status":"failed","error":{"type":"invalid_request_error","status_code":400,"code":"invalid_prompt","message":"invalid_prompt"}}}`
	const stream = "event: response.output_text.delta\ndata: {\"type\":\"response.output_text.delta\",\"delta\":\"partial\"}\n\nevent: response.failed\ndata: " + failed + "\n\n"
	for _, tc := range []struct {
		name, effort, ceiling, want   string
		pass, sse, enabled, converted bool
	}{
		{"normal SSE", "disabled", "", "persistent", false, true, true, true},
		{"passthrough SSE", "disabled", "", "persistent", true, true, true, true},
		{"normal HTTP", "disabled", "", "disabled", false, false, false, false},
		{"passthrough HTTP", "disabled", "high", "high", true, false, true, false},
		{"already persistent", "persistent", "", "persistent", false, true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			account := rawChatCompletionsTestAccount()
			account.Extra = map[string]any{openAIGPT63PersistentCompatKey: tc.enabled, "openai_passthrough": tc.pass}
			body := []byte(fmt.Sprintf(`{"model":"gpt-6.3-astra","reasoning":{"effort":%q},"input":"private-prompt-123","stream":%t}`, tc.effort, tc.sse))
			resp := &http.Response{
				StatusCode: http.StatusBadRequest, Header: http.Header{"Content-Type": {"application/json"}},
				Body: io.NopCloser(strings.NewReader(`{"error":{"code":"invalid_prompt","type":"invalid_request_error","message":"invalid_prompt"}}`)),
			}
			if tc.sse {
				resp.StatusCode = http.StatusOK
				resp.Header.Set("Content-Type", "text/event-stream")
				resp.Body = io.NopCloser(strings.NewReader(stream))
			}
			capture := &httpUpstreamRecorder{resp: resp}
			svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: capture}
			req := adaptiveProtocolTestContext("/v1/responses", body)
			ctx := WithOpenAIReasoningEffortPolicy(t.Context(), tc.ceiling, nil, ReasoningEffortOverLimitDowngrade)
			_, err := svc.Forward(ctx, req, account, body)
			require.Error(t, err)
			require.Len(t, capture.requests, 1)
			raw, ok := req.Get(OpsUpstreamErrorsKey)
			require.True(t, ok)
			events := raw.([]*OpsUpstreamErrorEvent)
			require.Len(t, events, 1)
			if tc.sse {
				require.Equal(t, openAIStreamFailedAfterOutputKind, events[0].Kind)
				require.Equal(t, http.StatusBadGateway, events[0].UpstreamStatusCode)
			}
			require.Equal(t, tc.want, gjson.GetBytes(capture.lastBody, "reasoning.effort").Str)
			require.Equal(t, &gpt63PersistentDiagnostics{Enabled: tc.enabled, Effort: tc.want, Converted: tc.converted, GroupCeiling: tc.ceiling}, events[0].GPT63Persistent)
			payload := marshalOpsUpstreamErrors(events)
			require.NotNil(t, payload)
			require.Contains(t, *payload, `"gpt63_persistent"`)
			require.NotContains(t, *payload, "private-prompt-123")
			require.NotContains(t, *payload, "sk-test")
		})
	}
}

// SEERCAT-CUSTOM(gpt63-persistent): API key passthrough keeps max_tool_calls
// until explicitly rejected. Only the terminal attempt should report an error.
func TestGPT63PersistentPassthroughMaxToolCallsRetry(t *testing.T) {
	const original = `{"model":"gpt-6.3-astra","stream":false,"input":"private-prompt-123",
		"reasoning":{"effort":"disabled"},"max_tool_calls":2,
		"tools":[null,{"type":"none"},{"type":"web_search"}],"tool_choice":"none"}`
	body := []byte(original)
	account := newOpenAIRejectedFieldTestAccount()
	account.Extra["openai_passthrough"] = true
	account.Extra[openAIGPT63PersistentCompatKey] = true
	upstream := &httpUpstreamRecorder{responses: []*http.Response{
		newOpenAIRejectedFieldTestResponse(http.StatusBadRequest, `{"error":{"code":"unsupported_parameter","message":"Unsupported parameter: max_tool_calls","param":"max_tool_calls"}}`),
		newOpenAIRejectedFieldTestResponse(http.StatusBadRequest, `{"error":{"code":"invalid_prompt","message":"invalid_prompt"}}`),
	}}
	req := newOpenAIRejectedFieldTestContext(body)
	_, err := newOpenAIRejectedFieldTestService(upstream).Forward(t.Context(), req, account, body)
	require.Error(t, err)
	require.Equal(t, original, string(body))
	require.Len(t, upstream.bodies, 2)
	require.Equal(t, int64(2), gjson.GetBytes(upstream.bodies[0], "max_tool_calls").Int())
	require.False(t, gjson.GetBytes(upstream.bodies[1], "max_tool_calls").Exists())
	for _, sent := range upstream.bodies {
		require.Equal(t, "gpt-6.3-astra", gjson.GetBytes(sent, "model").Str)
		require.Equal(t, "persistent", gjson.GetBytes(sent, "reasoning.effort").Str)
		require.JSONEq(t, `[{"type":"web_search"}]`, gjson.GetBytes(sent, "tools").Raw)
		require.Equal(t, "none", gjson.GetBytes(sent, "tool_choice").Str)
	}
	events := req.MustGet(OpsUpstreamErrorsKey).([]*OpsUpstreamErrorEvent)
	require.Len(t, events, 1)
	require.True(t, events[0].Passthrough)
	require.Equal(t, "invalid_prompt", events[0].Message)
	require.Equal(t, &gpt63PersistentDiagnostics{Enabled: true, Effort: "persistent", Converted: true}, events[0].GPT63Persistent)
	payload := marshalOpsUpstreamErrors(events)
	require.NotNil(t, payload)
	require.NotContains(t, *payload, "private-prompt-123")
	require.NotContains(t, *payload, "sk-test")
}

func TestGPT63PersistentDiagnosticIsolation(t *testing.T) {
	account := rawChatCompletionsTestAccount()
	c := adaptiveProtocolTestContext("/v1/responses", nil)
	d := gpt63PersistentAttempt{c: c, ctx: t.Context(), account: account}
	appendEvent := func(id int64) {
		appendOpsUpstreamError(c, OpsUpstreamErrorEvent{AccountID: id, Platform: PlatformOpenAI, Kind: "http_error"})
	}
	appendEvent(account.ID)
	d.start(c.Request, []byte(`{"model":"gpt-6.3-astra","input":[{"type":"configuration_update","reasoning":{"effort":"disabled"}},{"type":"configuration_update","reasoning":{"effort":"high"}},{"type":"configuration_update","reasoning":{"effort":"   "}},{"type":"configuration_update","reasoning":{"effort":"untrusted-secret-field"}}]}`))
	appendEvent(account.ID + 1)
	appendEvent(account.ID)
	d.finish()
	d.start(c.Request, []byte(`{"model":"gpt-6.3-astra","reasoning_effort":"untrusted-secret-field"}`))
	appendEvent(account.ID)
	d.finish()
	d.start(c.Request, []byte(`{"model":"gpt-6.3-astra"}`))
	appendEvent(account.ID)
	d.finish()
	d.start(c.Request, []byte(`{"model":"gpt-6.2-sol","reasoning_effort":"disabled"}`))
	appendEvent(account.ID)
	d.finish()
	d.start(c.Request, []byte(`{"model":"gpt-6.3-astra"}`))
	c.Request = httptest.NewRequest("POST", "/v1/responses", nil)
	appendEvent(account.ID)
	d.finish()
	events := d.events()
	require.Nil(t, events[0].GPT63Persistent)
	require.Nil(t, events[1].GPT63Persistent)
	require.Equal(t, &gpt63PersistentDiagnostics{Effort: "high", HistoryDisabled: true}, events[2].GPT63Persistent)
	require.Equal(t, "other", events[3].GPT63Persistent.Effort)
	require.NotContains(t, *marshalOpsUpstreamErrors(events), "untrusted-secret-field")
	require.Equal(t, "missing", events[4].GPT63Persistent.Effort)
	require.Nil(t, events[5].GPT63Persistent)
	require.Nil(t, events[6].GPT63Persistent)
	require.Nil(t, d.body)
}
