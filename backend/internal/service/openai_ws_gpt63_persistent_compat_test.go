//go:build unit

package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	coderws "github.com/coder/websocket"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// SEERCAT-CUSTOM(gpt63-persistent): use the same upstream recorder for pooled
// WriteJSON and passthrough WriteFrame, without dialing a real upstream.
type persistentWSRecorder struct{ *stagedPassthroughConn }

func (c *persistentWSRecorder) WriteJSON(ctx context.Context, value any) error {
	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.WriteFrame(ctx, coderws.MessageText, payload)
}

func TestGPT63PersistentWSAccountCompatibility(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const target = "gpt-6.3-astra"
	for _, tc := range []struct {
		mode, ceiling, want string
		enabled             bool
	}{
		{OpenAIWSIngressModeCtxPool, "", "persistent", true},
		{OpenAIWSIngressModePassthrough, "", "persistent", true},
		{OpenAIWSIngressModePassthrough, "", "disabled", false},
		{OpenAIWSIngressModePassthrough, "max", "max", true},
		{OpenAIWSIngressModePassthrough, "max", "deny", true},
	} {
		t.Run(tc.mode+"/"+tc.want, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			cfg := passthroughLifecycleConfig()
			cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 1
			upstream := newStagedPassthroughConn()
			svc := newPassthroughLifecycleService(cfg, upstream)
			account := passthroughLifecycleAccount()
			account.Extra[openAIGPT63PersistentCompatKey] = tc.enabled
			account.Extra["openai_apikey_responses_websockets_v2_mode"] = tc.mode
			hooks := &OpenAIWSIngressHooks{MaxReasoningEffort: tc.ceiling}
			if tc.want == "deny" {
				hooks.MaxReasoningEffortOverLimit = ReasoningEffortOverLimitDeny
			}
			if tc.mode == OpenAIWSIngressModeCtxPool {
				account.Credentials["model_mapping"] = map[string]any{"public": target}
				pool := newOpenAIWSConnPool(cfg)
				defer pool.Close()
				pool.setClientDialerForTest(&openAIWSSingleConnDialer{conn: &persistentWSRecorder{upstream}})
				svc.openaiWSPool = pool
			} else {
				hooks.MapRequestModel = func(turn int, model string) (string, error) {
					if turn == 1 && model == "public" {
						return target, nil
					}
					return "", nil
				}
			}
			server, serverErr := startPassthroughHookRecordingServer(t, ctx, svc, account, hooks)
			defer server.Close()
			client := dialPassthroughLifecycleClientWithPayload(t, server, `{"type":"response.create","model":"public","reasoning":{"effort":"disabled"}}`)
			defer func() { _ = client.CloseNow() }()
			if tc.want == "deny" {
				select {
				case err := <-serverErr:
					require.ErrorContains(t, err, "exceeds")
					require.Empty(t, upstream.writes)
				case <-ctx.Done():
					t.Fatal("timed out waiting for group policy rejection")
				}
				return
			}
			check := func(path, expectedModel, expectedEffort string) {
				t.Helper()
				frame := requirePassthroughUpstreamWrite(t, upstream, 3*time.Second)
				require.Equal(t, expectedModel, gjson.GetBytes(frame, "model").String())
				require.Equal(t, expectedEffort, gjson.GetBytes(frame, path).String(), string(frame))
				upstream.Send(`{"type":"response.completed","response":{"id":"resp_compat","usage":{"input_tokens":1,"output_tokens":1}}}`)
				event, err := readPassthroughLifecycleFrame(t, client, 3*time.Second)
				require.NoError(t, err)
				require.Equal(t, "response.completed", gjson.GetBytes(event, "type").String())
			}
			check("reasoning.effort", target, tc.want)
			// No explicit model on the next turn. Use the resolved session model.
			require.NoError(t, client.Write(ctx, coderws.MessageBinary, []byte(`{"type":"response.create","input":[{"type":"configuration_update","reasoning":{"effort":"disabled"}}]}`)))
			check("input.0.reasoning.effort", target, tc.want)
			if tc.mode == OpenAIWSIngressModePassthrough {
				update := `{"type":"session.update","session":{"model":"gpt-6.2-astra"},"reasoning":{"effort":"disabled"}}`
				require.NoError(t, client.Write(ctx, coderws.MessageText, []byte(update)))
				require.JSONEq(t, update, string(requirePassthroughUpstreamWrite(t, upstream, 3*time.Second)))
				require.NoError(t, client.Write(ctx, coderws.MessageText, []byte(`{"type":"response.create","reasoning":{"effort":"disabled"}}`)))
				check("reasoning.effort", "gpt-6.2-astra", "disabled")
			}
		})
	}
}

func TestGPT63PersistentWSHTTPBridgeWireOnly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
		Body:       io.NopCloser(strings.NewReader(`data: {"type":"response.completed","response":{"id":"resp_bridge","status":"completed"}}` + "\n\n")),
	}}
	svc := &OpenAIGatewayService{cfg: passthroughLifecycleConfig(), httpUpstream: upstream}
	account := passthroughLifecycleAccount()
	account.Extra[openAIGPT63PersistentCompatKey] = true
	payload := []byte(`{"type":"response.create","model":"gpt-6.3-astra","reasoning":{"effort":"disabled"},"input":"hi"}`)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/responses", nil)
	_, err := svc.proxyOpenAIWSHTTPBridgeTurn(context.Background(), c, account, "test-token", payload, len(payload),
		"gpt-6.3-astra", "", "", "", "", 1, nil, func([]byte) error { return nil })
	require.NoError(t, err)
	require.Equal(t, "persistent", gjson.GetBytes(upstream.lastBody, "reasoning.effort").String())
	require.Equal(t, "disabled", gjson.GetBytes(payload, "reasoning.effort").String())
}
