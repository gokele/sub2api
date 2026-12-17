//go:build unit

package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// SEERCAT-CUSTOM(gpt63-persistent): only patch the requested setting, including false.
func TestGPT63PersistentBulkUpdate(t *testing.T) {
	ids := []int64{11, 23}
	for _, tc := range []struct {
		name     string
		filtered bool
		enabled  bool
	}{
		{"enable selected", false, true},
		{"disable filtered", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &accountRepoStubForBulkUpdate{
				listData: []Account{{ID: 11}, {ID: 23}},
				getByIDsAccounts: []*Account{
					{ID: 11, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Extra: map[string]any{"openai_passthrough": true}},
					{ID: 23, Platform: PlatformOpenAI, Type: AccountTypeAPIKey},
				},
			}
			svc := &adminServiceImpl{accountRepo: repo}
			input := &BulkUpdateAccountsInput{Extra: map[string]any{openAIGPT63PersistentCompatKey: tc.enabled}}
			if tc.filtered {
				input.Filters = &BulkUpdateAccountFilters{Platform: PlatformOpenAI}
			} else {
				input.AccountIDs = ids
			}
			result, err := svc.BulkUpdateAccounts(t.Context(), input)
			require.NoError(t, err)
			require.Equal(t, tc.filtered, repo.listCalled)
			require.Equal(t, ids, result.SuccessIDs)
			require.Equal(t, 1, repo.bulkUpdateCalls)
			require.Equal(t, ids, repo.bulkUpdateIDs)
			require.Equal(t, map[string]any{openAIGPT63PersistentCompatKey: tc.enabled}, repo.lastBulkUpdate.Extra)
			require.Empty(t, repo.lastBulkUpdate.Credentials)
		})
	}
}

func TestGPT63PersistentBulkUpdateRejectsInvalidChangesBeforeWrite(t *testing.T) {
	parentID := int64(11)
	first := &Account{ID: parentID, Platform: PlatformOpenAI, Type: AccountTypeOAuth}
	for _, tc := range []struct {
		name   string
		second *Account
	}{
		{"missing", nil},
		{"other platform", &Account{ID: 23, Platform: PlatformAnthropic, Type: AccountTypeOAuth}},
		{"setup token", &Account{ID: 23, Platform: PlatformOpenAI, Type: AccountTypeSetupToken}},
		{"shadow", &Account{ID: 23, Platform: PlatformOpenAI, Type: AccountTypeOAuth, ParentAccountID: &parentID}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &accountRepoStubForBulkUpdate{
				listData:         []Account{{ID: parentID}, {ID: 23}},
				getByIDsAccounts: []*Account{first, tc.second},
			}
			svc := &adminServiceImpl{accountRepo: repo}
			_, err := svc.BulkUpdateAccounts(t.Context(), &BulkUpdateAccountsInput{
				Filters: &BulkUpdateAccountFilters{Platform: PlatformOpenAI},
				Extra:   map[string]any{openAIGPT63PersistentCompatKey: false},
				Status:  StatusDisabled,
			})
			requireApplicationErrorReason(t, err, "OPENAI_BULK_TARGET_INVALID")
			require.ErrorContains(t, err, "account 23")
			require.Zero(t, repo.bulkUpdateCalls)
		})
	}
	for _, value := range []any{nil, 1, "false"} {
		repo := &accountRepoStubForBulkUpdate{getByIDsAccounts: []*Account{first}}
		svc := &adminServiceImpl{accountRepo: repo}
		_, err := svc.BulkUpdateAccounts(t.Context(), &BulkUpdateAccountsInput{
			AccountIDs: []int64{parentID},
			Extra:      map[string]any{openAIGPT63PersistentCompatKey: value},
		})
		requireApplicationErrorReason(t, err, "OPENAI_GPT63_PERSISTENT_COMPAT_INVALID")
		require.Zero(t, repo.bulkUpdateCalls)
	}
}

// SEERCAT-CUSTOM(gpt63-persistent): isolate account, model, policy and request shapes.
func TestGPT63PersistentAccountRewrite(t *testing.T) {
	const model = "gpt-6.3-astra"
	account := rawChatCompletionsTestAccount()
	payload := []byte(`{"model":"gpt-6.3-astra","reasoning":{"effort":"disabled"},"input":"disabled"}`)
	for _, tc := range []struct {
		name, platform, kind, target string
		flag                         any
		want                         bool
	}{
		{"missing", PlatformOpenAI, AccountTypeAPIKey, model, nil, false},
		{"off", PlatformOpenAI, AccountTypeAPIKey, model, false, false},
		{"not boolean", PlatformOpenAI, AccountTypeAPIKey, model, "true", false},
		{"OAuth", PlatformOpenAI, AccountTypeOAuth, "", true, true},
		{"dated", PlatformOpenAI, AccountTypeAPIKey, "gpt-6.3-astra-2026-12-11", true, true},
		{"model remapped to old", PlatformOpenAI, AccountTypeAPIKey, "gpt-6.2-astra", true, false},
		{"other provider", PlatformAnthropic, AccountTypeAPIKey, model, true, false},
		{"setup token", PlatformOpenAI, AccountTypeSetupToken, model, true, false},
		{"lookalike", PlatformOpenAI, AccountTypeAPIKey, "gpt-6.3-astra-preview", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			account.Type, account.Platform = tc.kind, tc.platform
			account.Extra = map[string]any{openAIGPT63PersistentCompatKey: tc.flag}
			got, changed, err := rewriteGPT63PersistentForAccount(account, tc.target, payload)
			require.NoError(t, err)
			require.Equal(t, tc.want, changed)
			if tc.want {
				require.Equal(t, "persistent", gjson.GetBytes(got, "reasoning.effort").String())
				require.Equal(t, "disabled", gjson.GetBytes(got, "input").String())
			} else {
				require.Equal(t, payload, got)
			}
			require.Equal(t, "disabled", gjson.GetBytes(payload, "reasoning.effort").String())
		})
	}
}

func TestGPT63PersistentOnlyActiveFields(t *testing.T) {
	account := rawChatCompletionsTestAccount()
	account.Extra = map[string]any{openAIGPT63PersistentCompatKey: true}
	const model = "gpt-6.3-astra"
	const original = `{"reasoning":{"effort":"high"},"input":[{"type":"configuration_update","reasoning":{"effort":"disabled"}},{"type":"configuration_update","reasoning":{"effort":"low"}},{"type":"message","content":"disabled","reasoning":{"effort":"disabled"}},{"type":"configuration_update","reasoning":{"effort":"disabled"}},{"type":"configuration_update","reasoning":{}}]}`
	result, changed, err := rewriteGPT63PersistentForAccount(account, model, []byte(original))
	require.NoError(t, err)
	require.True(t, changed)
	require.Equal(t, "persistent", gjson.GetBytes(result, "input.3.reasoning.effort").Str)
	require.Equal(t, original, strings.Replace(string(result), "persistent", "disabled", 1))
	for _, body := range []string{
		string(result),
		`{"reasoning":{"effort":"max"},"input":[{"type":"configuration_update","reasoning":{"effort":"disabled"}},{"type":"configuration_update","reasoning":{"effort":"low"}}]}`,
		`{"input":"disabled","tools":[{"type":"function","parameters":{"reasoning":{"effort":"disabled"}}}]}`,
		`{"reasoning":{"mode":"disabled","experimental":{"persistent":{"deadline":"24h"}}},"thinking":{"type":"disabled"}}`,
	} {
		unchanged, modified, err := rewriteGPT63PersistentForAccount(account, model, []byte(body))
		require.NoError(t, err)
		require.False(t, modified)
		require.Equal(t, body, string(unchanged))
	}
	for _, src := range []string{"disabled", " disabled "} {
		chat, changed, err := rewriteGPT63PersistentForAccount(account, model, []byte(fmt.Sprintf(`{"reasoning_effort":%q}`, src)))
		require.NoError(t, err)
		require.True(t, changed)
		require.Equal(t, `{"reasoning_effort":"persistent"}`, string(chat))
	}
}

// SEERCAT-CUSTOM(gpt63-persistent): converted turns have no fixed effort.
func TestGPT63PersistentForwardedUsage(t *testing.T) {
	const astra = "gpt-6.3-astra"
	account := rawChatCompletionsTestAccount()
	account.Extra = map[string]any{openAIGPT63PersistentCompatKey: true}
	body := []byte(`{"reasoning":{"effort":"low"},"input":[
		{"type":"configuration_update","reasoning":{"effort":"high"}},
		{"type":"configuration_update","reasoning":{"effort":"disabled"}},
		{"type":"configuration_update","reasoning":{"effort":"unknown"}}
	]}`)
	wire, changed, err := rewriteGPT63PersistentForAccount(account, astra, body)
	require.NoError(t, err)
	require.True(t, changed)
	require.Equal(t, "persistent", gjson.GetBytes(wire, "input.1.reasoning.effort").Str)
	var parsed map[string]any
	require.NoError(t, json.Unmarshal(wire, &parsed))
	high := "high"
	for _, tc := range []struct {
		upstream, requested string
		want                *string
	}{
		{astra, "public", nil},
		{"gpt-6.2-astra", astra, &high},
	} {
		t.Run(tc.upstream, func(t *testing.T) {
			require.Equal(t, tc.want, extractOpenAIReasoningEffortFromView(newOpenAIRequestView(wire), tc.upstream, tc.requested))
			require.Equal(t, tc.want, extractOpenAIReasoningEffortFromBody(wire, tc.upstream, tc.requested))
			require.Equal(t, tc.want, extractOpenAIReasoningEffort(parsed, tc.upstream, tc.requested))
		})
	}
}

func TestGPT63PersistentRelayForward(t *testing.T) {
	const model = "gpt-6.3-astra"
	for _, tc := range []struct {
		name, ceiling, overLimit, want string
		passthrough, stream            bool
	}{
		{"mapped alias", "", "", "persistent", false, false},
		{"SSE", "", "", "persistent", false, true},
		{"passthrough SSE", "", "", "persistent", true, true},
		{"ceiling", "max", ReasoningEffortOverLimitDowngrade, "max", false, false},
		{"deny", "high", ReasoningEffortOverLimitDeny, "", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			account := rawChatCompletionsTestAccount()
			account.Extra = map[string]any{openAIGPT63PersistentCompatKey: true, "openai_passthrough": tc.passthrough}
			requested := model
			if !tc.passthrough {
				requested = "public"
				account.Credentials["model_mapping"] = map[string]any{requested: model}
			}
			original := fmt.Sprintf(`{"model":%q,"reasoning":{"effort":"disabled"},"input":"hello","stream":%t}`, requested, tc.stream)
			body := []byte(original)
			capture := &httpUpstreamRecorder{err: errors.New("capture only")}
			if tc.stream {
				capture.err = nil
				capture.resp = &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": []string{"text/event-stream"}}, Body: io.NopCloser(strings.NewReader(`data: {"type":"response.completed","response":{"id":"resp_compat","status":"completed","model":"gpt-6.3-astra","usage":{"input_tokens":1,"output_tokens":1}}}` + "\n\n"))}
			}
			gateway := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: capture}
			req := adaptiveProtocolTestContext("/v1/responses", body)
			ctx := WithOpenAIReasoningEffortPolicy(context.Background(), tc.ceiling, nil, tc.overLimit)
			_, err := gateway.Forward(ctx, req, account, body)
			require.Equal(t, original, string(body))
			if tc.want == "" {
				require.True(t, IsReasoningEffortPolicyDenied(err))
				require.Empty(t, capture.requests)
				return
			}
			if tc.stream {
				require.NoError(t, err)
			}
			require.NotNil(t, capture.lastReq)
			require.Equal(t, model, gjson.GetBytes(capture.lastBody, "model").Str)
			require.Equal(t, tc.want, gjson.GetBytes(capture.lastBody, "reasoning.effort").Str)
		})
	}
}
