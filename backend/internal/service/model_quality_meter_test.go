//go:build unit

// SEERCAT-CUSTOM(model-quality) — no provider calls or real sleeps.
package service

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai_compat"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

type qualityProgressStore struct {
	*qualityFixture
	updates []ModelQualityResult
}

func (s *qualityProgressStore) Progress(_ context.Context, r *ModelQualityResult) error {
	s.updates = append(s.updates, *r)
	if len(s.updates) == 2 {
		return errors.New("missed write") // Retry the snapshot, never the provider request.
	}
	return nil
}

func TestModelQualityResponsesLiveProgress(t *testing.T) {
	for _, terminal := range []string{"response.completed", "response.done", "timeout"} {
		t.Run(terminal, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f, s := newQualityFixture()
				store := &qualityProgressStore{qualityFixture: f}
				s.repo = store
				body, writer := io.Pipe()
				defer writer.Close()
				defer body.Close()
				upstream := &modelQualityTransport{}
				upstream.responses = []*http.Response{{StatusCode: 200, Body: body}}
				s.probe = &AccountTestService{httpUpstream: upstream, cfg: &config.Config{}}
				f.accounts[0].Credentials = map[string]any{"api_key": "test-key"}
				f.accounts[0].Extra = map[string]any{openai_compat.ExtraKeyResponsesSupported: true}
				job := &ModelQualityJob{ID: 10, GroupID: 7, Model: "gpt-6.3-astra"}
				row := &ModelQualityResult{ID: 35, JobID: 10, AccountID: f.accounts[0].ID}
				done := make(chan struct{})
				go func() { defer close(done); s.execute(t.Context(), job, row) }()
				synctest.Wait()
				require.Len(t, upstream.requests, 1)
				req := upstream.requests[0]
				require.Equal(t, "/v1/responses", req.URL.Path)
				payload, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				require.True(t, gjson.GetBytes(payload, "stream").Bool())
				require.Equal(t, ModelQualityPrompt, gjson.GetBytes(payload, "input.0.content.0.text").Str)
				context.AfterFunc(req.Context(), func() { _ = body.CloseWithError(req.Context().Err()) })
				send := func(data string) {
					t.Helper()
					_, err := io.WriteString(writer, "data: "+data+"\n\n")
					require.NoError(t, err)
					synctest.Wait()
				}
				time.Sleep(7800 * time.Millisecond)
				send(`{"type":"response.output_text.delta","delta":"<html><svg>"}`)
				time.Sleep(time.Second)
				synctest.Wait()
				require.Len(t, store.updates, 1)
				first := store.updates[0]
				require.Equal(t, int64(7800), first.TTFTMS)
				require.Equal(t, row.ID, first.ID)
				require.Positive(t, first.EstimatedOutputTokens)
				require.Zero(t, first.OutputTokens)
				require.Empty(t, first.HTML)
				for _, part := range []string{"<path/>", "<circle/>", "</svg></html>"} {
					send(`{"type":"response.output_text.delta","delta":"` + part + `"}`)
				}
				time.Sleep(2 * time.Second)
				synctest.Wait()
				require.Len(t, store.updates, 3)
				require.Equal(t, store.updates[1], store.updates[2])
				require.Greater(t, store.updates[1].EstimatedOutputTokens, first.EstimatedOutputTokens)
				if terminal == "timeout" {
					// Text has arrived but the Responses stream never confirms completion.
					time.Sleep(290 * time.Second)
				} else {
					send(`{"type":"` + terminal + `","response":{"status":"completed","usage":{"output_tokens":111,"output_tokens_details":{"reasoning_tokens":55}}}}`)
				}
				synctest.Wait()
				select {
				case <-done: // The pipe is deliberately still open on success.
				default:
					t.Fatal("probe did not stop at its deadline or terminal event")
				}
				require.Len(t, upstream.requests, 1)
				require.Equal(t, int64(7800), row.TTFTMS)
				if terminal == "timeout" {
					require.Equal(t, "timeout", row.Error)
					require.Equal(t, int64(300000), row.DurationMS)
					require.Equal(t, store.updates[1].EstimatedOutputTokens, row.EstimatedOutputTokens)
					require.Zero(t, row.OutputTokens)
					require.Empty(t, row.HTML)
					return
				}
				require.Equal(t, "completed", row.Status)
				require.Equal(t, int64(111), row.OutputTokens)
				require.Equal(t, int64(55), row.ReasoningTokens)
				require.Zero(t, row.EstimatedOutputTokens)
				require.Contains(t, row.HTML, "<circle/>")
			})
		})
	}
}

func TestModelQualityEstimateBoundaries(t *testing.T) {
	var c qualityTokenCounter
	require.Zero(t, c.estimate(""))
	// Grouping the same text in different SSE frames must not change the estimate.
	prefix := strings.Repeat("骑", 341) + "鹈鹕"
	text := prefix + strings.Repeat("<path/>", 400)
	require.Positive(t, c.estimate(prefix))
	require.Positive(t, c.estimate(text))
	var fresh qualityTokenCounter
	require.Equal(t, fresh.estimate(text), c.estimate(text))
	require.Equal(t, int64(1), c.estimate("hi"), "final response may replace earlier streamed output")
}

func TestModelQualityAnthropicOpeningUsage(t *testing.T) {
	const start = "event: message_start\n" + `data: {"message":{"model":"claude","usage":{"input_tokens":21,"output_tokens":1}}}` + "\n\n" +
		`data: {"type":"content_block_delta","delta":{"type":"text_delta","text":"<html><svg><circle/></svg></html>"}}` + "\n\n"
	var partial, completed ModelQualityOutput
	report := func(ModelQualityProgress) error { return nil }
	err := readModelQualityResponse(t.Context(), strings.NewReader(start), time.Now(), &partial, report)
	require.EqualError(t, err, "incomplete_response")
	require.Equal(t, int64(21), partial.InputTokens)
	require.Zero(t, partial.OutputTokens)
	require.Greater(t, partial.EstimatedOutputTokens, int64(1))
	require.Empty(t, partial.Text)
	const stop = `data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":18}}` + "\n\n" +
		`data: {"type":"message_stop"}` + "\n\n"
	require.NoError(t, readModelQualityResponse(t.Context(), strings.NewReader(start+stop), time.Now(), &completed, report))
	require.Equal(t, int64(18), completed.OutputTokens)
	require.Zero(t, completed.EstimatedOutputTokens)
}
