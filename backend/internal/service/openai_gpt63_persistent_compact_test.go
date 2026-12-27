//go:build unit

package service

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// SEERCAT-CUSTOM(gpt63-persistent): a native compact retry changes the
// upstream model. Both the wire effort and usage must follow that attempt.
func TestGPT63PersistentCompactFallback(t *testing.T) {
	const astra, other = "gpt-6.3-astra", "gpt-5.4"
	for _, transport := range []struct {
		name                       string
		oauth, passthrough, stream bool
	}{
		{"HTTP", false, false, false},
		{"HTTP passthrough", false, true, false},
		{"OAuth SSE", true, false, true},
		{"OAuth SSE passthrough", true, true, true},
		{"OAuth buffered SSE", true, false, false},
		{"OAuth buffered SSE passthrough", true, true, false},
	} {
		for _, tc := range []struct {
			name, from, to     string
			enabled            bool
			ceiling, overLimit string
			first, retry       string
		}{
			{"to Astra", other, astra, true, "", "", "disabled", "persistent"},
			{"from Astra", astra, other, true, "", "", "persistent", "disabled"},
			{"switch off", other, astra, false, "", "", "disabled", "disabled"},
			{"downgrade", other, astra, true, "high", ReasoningEffortOverLimitDowngrade, "disabled", "high"},
			{"leave capped Astra", astra, other, true, "high", ReasoningEffortOverLimitDowngrade, "high", "disabled"},
			{"deny", other, astra, true, "high", ReasoningEffortOverLimitDeny, "disabled", ""},
		} {
			t.Run(transport.name+"/"+tc.name, func(t *testing.T) {
				account := newOpenAIRejectedFieldTestAccount()
				if transport.oauth {
					account = newOpenAIOAuthNamespaceTestAccount()
					account.Extra = make(map[string]any)
				}
				account.Extra[openAIGPT63PersistentCompatKey] = tc.enabled
				account.Extra["openai_passthrough"] = transport.passthrough
				original := fmt.Sprintf(`{"model":%q,"stream":%t,"instructions":"compact","reasoning":{"effort":"disabled"},"input":[{"type":"compaction_trigger"}]}`, tc.from, transport.stream)
				body := []byte(original)
				req := newOpenAIRejectedFieldTestContext(body)
				req.Request.Header.Set("User-Agent", "codex_cli_rs/0.177.3")
				MarkOpenAINativeCompactionV2(req)
				var failed, completed *http.Response
				if transport.oauth {
					failed = bufferedHostedItemsSSEResponse("event: response.failed\n" +
						fmt.Sprintf(`data: {"type":"response.failed","response":{"model":%q,"status":"failed","error":{"code":"model_not_found","message":"model not found"}}}`, tc.from) + "\n\n")
					completed = openAICompatSSECompletedResponse("resp_compact", tc.to)
				} else {
					failed = newOpenAIRejectedFieldTestResponse(http.StatusBadRequest, `{"error":{"code":"context_length_exceeded","message":"context window exceeded"}}`)
					completed = newOpenAIRejectedFieldTestResponse(http.StatusOK, fmt.Sprintf(`{"id":"resp_compact","model":%q,"status":"completed","output":[],"usage":{"input_tokens":1,"output_tokens":1}}`, tc.to))
				}
				upstream := &httpUpstreamRecorder{responses: []*http.Response{failed, completed}}
				svc := newOpenAIRejectedFieldTestService(upstream)
				svc.cfg.Gateway.OpenAICompactModel = tc.to
				ctx := WithOpenAIReasoningEffortPolicy(t.Context(), tc.ceiling, nil, tc.overLimit)
				result, err := svc.Forward(ctx, req, account, body)
				require.Equal(t, original, string(body))
				require.NotEmpty(t, upstream.bodies)
				require.Equal(t, tc.from, gjson.GetBytes(upstream.bodies[0], "model").Str)
				require.Equal(t, tc.first, gjson.GetBytes(upstream.bodies[0], "reasoning.effort").Str)
				if tc.overLimit == ReasoningEffortOverLimitDeny {
					require.True(t, IsReasoningEffortPolicyDenied(err))
					require.Equal(t, http.StatusForbidden, req.Writer.Status())
					require.Len(t, upstream.bodies, 1)
					return
				}
				require.NoError(t, err)
				require.Len(t, upstream.bodies, 2)
				require.True(t, HasCompactionTriggerInInput(upstream.bodies[1]))
				require.Equal(t, tc.to, gjson.GetBytes(upstream.bodies[1], "model").Str)
				require.Equal(t, tc.retry, gjson.GetBytes(upstream.bodies[1], "reasoning.effort").Str)
				require.Equal(t, tc.to, result.UpstreamModel)
				require.False(t, result.UpstreamResponseModelConflict)
				require.Equal(t, tc.to, result.UpstreamResponseModel)
				if tc.retry == "high" {
					require.NotNil(t, result.ReasoningEffort)
					require.Equal(t, "high", *result.ReasoningEffort)
				} else if tc.to == astra {
					// The usage label is independent of the account's wire spelling.
					require.NotNil(t, result.ReasoningEffort)
					require.Equal(t, ReasoningEffortPersistent, *result.ReasoningEffort)
				} else {
					require.Nil(t, result.ReasoningEffort)
				}
				events := req.MustGet(OpsUpstreamErrorsKey).([]*OpsUpstreamErrorEvent)
				require.Len(t, events, 1)
				require.Equal(t, "compact_model_fallback", events[0].Reason)
				if tc.from == astra {
					require.Equal(t, &gpt63PersistentDiagnostics{Enabled: true, Effort: tc.first, Converted: tc.ceiling == "", GroupCeiling: tc.ceiling}, events[0].GPT63Persistent)
				} else {
					require.Nil(t, events[0].GPT63Persistent)
				}
			})
		}
	}
}

// SEERCAT-CUSTOM(gpt63-persistent): changing models must not resurrect a
// rejected field, rewrite old configuration updates, or mix attempt diagnostics.
func TestGPT63PersistentCompactAfterRejectedField(t *testing.T) {
	const astra, other = "gpt-6.3-astra", "gpt-5.4"
	for _, tc := range []struct {
		from, to string
	}{
		{astra, other},
		{other, astra},
	} {
		t.Run(tc.from, func(t *testing.T) {
			body := []byte(fmt.Sprintf(`{"model":%q,"stream":false,"max_tool_calls":2,
				"input":[{"type":"configuration_update","reasoning":{"effort":"disabled"}},
					{"type":"configuration_update","reasoning":{"effort":"disabled"}},
					{"type":"compaction_trigger"}]}`, tc.from))
			account := newOpenAIRejectedFieldTestAccount()
			account.Extra["openai_passthrough"] = true
			account.Extra[openAIGPT63PersistentCompatKey] = true
			upstream := &httpUpstreamRecorder{responses: []*http.Response{
				newOpenAIRejectedFieldTestResponse(http.StatusBadRequest, `{"error":{"code":"unsupported_parameter","message":"Unsupported parameter: max_tool_calls","param":"max_tool_calls"}}`),
				newOpenAIRejectedFieldTestResponse(http.StatusBadRequest, `{"error":{"code":"model_not_found","message":"model not found"}}`),
				newOpenAIRejectedFieldTestResponse(http.StatusBadRequest, `{"error":{"code":"invalid_prompt","message":"invalid_prompt"}}`),
			}}
			req := newOpenAIRejectedFieldTestContext(body)
			MarkOpenAINativeCompactionV2(req)
			svc := newOpenAIRejectedFieldTestService(upstream)
			svc.cfg.Gateway.OpenAICompactModel = tc.to
			_, err := svc.Forward(t.Context(), req, account, body)
			require.Error(t, err)
			require.Len(t, upstream.bodies, 3)
			events := req.MustGet(OpsUpstreamErrorsKey).([]*OpsUpstreamErrorEvent)
			require.Len(t, events, 2)
			require.Equal(t, "compact_model_fallback", events[0].Reason)
			require.Equal(t, "invalid_prompt", events[1].Message)
			for i, model := range []string{tc.from, tc.from, tc.to} {
				sent := upstream.bodies[i]
				require.Equal(t, model, gjson.GetBytes(sent, "model").Str)
				require.Equal(t, i == 0, gjson.GetBytes(sent, "max_tool_calls").Exists())
				require.Equal(t, "disabled", gjson.GetBytes(sent, "input.0.reasoning.effort").Str)
				want := "disabled"
				if model == astra {
					want = "persistent"
				}
				require.Equal(t, want, gjson.GetBytes(sent, "input.1.reasoning.effort").Str)
			}
			for i, model := range []string{tc.from, tc.to} {
				if model == astra {
					require.Equal(t, &gpt63PersistentDiagnostics{Enabled: true, Effort: "persistent", Converted: true, HistoryDisabled: true}, events[i].GPT63Persistent)
				} else {
					require.Nil(t, events[i].GPT63Persistent)
				}
			}
		})
	}
}
