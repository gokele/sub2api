//go:build integration

// SEERCAT-CUSTOM(model-quality) — streaming counters and progress isolation.
package repository

import (
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestModelQualityProgressCounters(t *testing.T) {
	ctx := t.Context()
	repo := NewModelQualityRepository(integrationDB)
	jobID, items := startQualityTimerTest(t, repo)
	first, second := items[0], items[1]
	require.ErrorIs(t, repo.Progress(ctx, &second), sql.ErrNoRows)
	first.HTML, first.UpstreamModel, first.ResponseModel, first.Error = "partial", "private", "secret", "pending"
	first.EstimatedOutputTokens, first.TTFTMS = 89, 240
	require.NoError(t, repo.Progress(ctx, &first))
	current, err := repo.Get(ctx, jobID)
	require.NoError(t, err)
	require.Equal(t, []service.ModelQualityProgress{{ID: first.ID, TTFTMS: 240, EstimatedOutputTokens: 89}}, current.Progress)
	detail, err := repo.Detail(ctx, first.ID)
	require.NoError(t, err)
	require.Equal(t, "running", detail.Status)
	require.Empty(t, detail.HTML)
	require.Empty(t, detail.Error)
	require.Empty(t, detail.UpstreamModel)
	require.Empty(t, detail.ResponseModel)
	require.Equal(t, int64(89), detail.EstimatedOutputTokens)
	require.Zero(t, detail.OutputTokens)

	first.EstimatedOutputTokens = 92
	first.InputTokens, first.OutputTokens, first.ReasoningTokens = 110, 80, 50
	require.NoError(t, repo.Progress(ctx, &first))
	// An older in-flight update may finish late and must not reset counters.
	require.NoError(t, repo.Progress(ctx, &items[0]))
	page, _, err := repo.List(ctx, 1, 1)
	require.NoError(t, err)
	require.Len(t, page, 1)
	require.Equal(t, []service.ModelQualityProgress{{ID: first.ID, TTFTMS: 240, EstimatedOutputTokens: 92, InputTokens: 110, OutputTokens: 80, ReasoningTokens: 50}}, page[0].Progress)
	payload, err := json.Marshal(page[0].Progress)
	require.NoError(t, err)
	for _, s := range []string{"partial", "secret", "private", "pending", "account_name", "model", "html", "error"} {
		require.NotContains(t, string(payload), s)
	}
	ok, err := repo.Start(ctx, second.ID)
	require.NoError(t, err)
	require.True(t, ok)
	second.EstimatedOutputTokens = 57
	require.NoError(t, repo.Progress(ctx, &second))
	first.Status, first.HTML, first.Error = "completed", "<html><svg/></html>", ""
	first.EstimatedOutputTokens, first.OutputTokens = 95, 78
	require.NoError(t, repo.Save(ctx, &first))
	first.EstimatedOutputTokens, first.OutputTokens = 9999, 9999
	require.ErrorIs(t, repo.Progress(ctx, &first), sql.ErrNoRows)
	current, err = repo.Get(ctx, jobID)
	require.NoError(t, err)
	require.Equal(t, []service.ModelQualityProgress{{ID: second.ID, EstimatedOutputTokens: 57}}, current.Progress)
	require.NoError(t, repo.Cancel(ctx, jobID))
	second.EstimatedOutputTokens = 9999
	require.ErrorIs(t, repo.Progress(ctx, &second), sql.ErrNoRows)
	current, err = repo.Get(ctx, jobID)
	require.NoError(t, err)
	require.Nil(t, current.Progress)
	list, err := repo.Results(ctx, jobID)
	require.NoError(t, err)
	require.Zero(t, list[0].EstimatedOutputTokens)
	require.Equal(t, int64(78), list[0].OutputTokens)
	require.Equal(t, "cancelled", list[1].Status)
	require.Equal(t, int64(57), list[1].EstimatedOutputTokens)
	require.Zero(t, list[1].OutputTokens)
}

func TestModelQualityProgressTerminalEstimate(t *testing.T) {
	ctx := t.Context()
	repo := NewModelQualityRepository(integrationDB)
	jobID, items := startQualityTimerTest(t, repo)
	ok, err := repo.Start(ctx, items[1].ID)
	require.NoError(t, err)
	require.True(t, ok)
	for i, item := range items[:2] {
		item.EstimatedOutputTokens = 40
		require.NoError(t, repo.Progress(ctx, &item))
		item.Status = "completed"
		item.EstimatedOutputTokens = []int64{61, 0}[i]
		require.NoError(t, repo.Save(ctx, &item))
	}
	require.NoError(t, repo.Finish(ctx, jobID, "completed"))
	list, err := repo.Results(ctx, jobID)
	require.NoError(t, err)
	require.Equal(t, int64(61), list[0].EstimatedOutputTokens)
	require.Equal(t, int64(40), list[1].EstimatedOutputTokens)
	require.Zero(t, list[0].OutputTokens)
	require.Zero(t, list[1].OutputTokens)
}

func TestModelQualityProgressLimitAndLease(t *testing.T) {
	ctx := t.Context()
	repo := NewModelQualityRepository(integrationDB)
	job := service.ModelQualityJob{CreatorID: 1, Model: "test", Prompt: service.ModelQualityPrompt, Repeats: 1, Concurrency: 5}
	var items []service.ModelQualityResult
	for i := 1; i <= 6; i++ {
		items = append(items, service.ModelQualityResult{AccountID: int64(i), Attempt: 1})
	}
	require.NoError(t, repo.Create(ctx, &job, items))
	t.Cleanup(func() {
		_, err := integrationDB.Exec("DELETE FROM seercat_quality_jobs WHERE id=$1", job.ID)
		require.NoError(t, err)
	})
	id, err := repo.Claim(ctx)
	require.NoError(t, err)
	require.Equal(t, job.ID, id)
	items, err = repo.Results(ctx, id)
	require.NoError(t, err)
	// Exercise the projection limit independently of the worker's own cap.
	for i := len(items) - 1; i >= 0; i-- {
		ok, err := repo.Start(ctx, items[i].ID)
		require.NoError(t, err)
		require.True(t, ok)
	}
	current, err := repo.Get(ctx, id)
	require.NoError(t, err)
	require.Equal(t, 6, current.Running)
	require.Len(t, current.Progress, 5)
	for i, sample := range current.Progress {
		require.Equal(t, items[i].ID, sample.ID)
	}
	items[0].EstimatedOutputTokens, items[0].OutputTokens = 16, 13
	require.NoError(t, repo.Progress(ctx, &items[0]))
	_, err = integrationDB.Exec("UPDATE seercat_quality_jobs SET heartbeat_at=NOW()-INTERVAL '3 minutes' WHERE id=$1", id)
	require.NoError(t, err)
	items[0].EstimatedOutputTokens = 999
	require.ErrorIs(t, repo.Progress(ctx, &items[0]), sql.ErrNoRows)
	_, err = repo.Claim(ctx)
	require.NoError(t, err)
	v, err := repo.Detail(ctx, items[0].ID)
	require.NoError(t, err)
	require.Equal(t, "failed", v.Status)
	require.Zero(t, v.EstimatedOutputTokens)
	require.Equal(t, int64(13), v.OutputTokens)
}
