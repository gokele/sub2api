//go:build integration

// SEERCAT-CUSTOM(model-quality) — run against an isolated migrated PostgreSQL.
package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/Wei-Shaw/sub2api/migrations"
	"github.com/stretchr/testify/require"
)

func createQualityTestJob(t *testing.T, repo service.ModelQualityRepository) service.ModelQualityJob {
	t.Helper()
	j := service.ModelQualityJob{GroupID: 7, CreatorID: 42, Model: "test-model", Effort: "high", Prompt: service.ModelQualityPrompt, Repeats: 2, Concurrency: 3}
	err := repo.Create(context.Background(), &j, []service.ModelQualityResult{
		{AccountID: 11, AccountName: "account, 'A'", Attempt: 1, Status: "queued"},
		{AccountID: 11, AccountName: "account, 'A'", Attempt: 2, Status: "queued"},
		{AccountID: 12, AccountName: "paused", Attempt: 1, Status: "skipped", Error: "paused"},
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := integrationDB.Exec("DELETE FROM seercat_quality_jobs WHERE id=$1", j.ID)
		require.NoError(t, err)
	})
	return j
}

func TestModelQualityProgressAndReview(t *testing.T) {
	ctx := context.Background()
	repo := NewModelQualityRepository(integrationDB)
	j := createQualityTestJob(t, repo)
	require.Equal(t, 3, j.Total)
	require.Equal(t, 1, j.Finished)
	require.Equal(t, 1, j.Skipped)
	results, err := repo.Results(ctx, j.ID)
	require.NoError(t, err)
	require.Len(t, results, 3)
	item := results[0]
	require.Equal(t, "account, 'A'", item.AccountName)
	require.Equal(t, "paused", results[2].Error)
	ok, err := repo.Start(ctx, item.ID)
	require.NoError(t, err)
	require.False(t, ok)
	jobID, err := repo.Claim(ctx)
	require.NoError(t, err)
	require.Equal(t, j.ID, jobID)
	ok, err = repo.Start(ctx, item.ID)
	require.NoError(t, err)
	require.True(t, ok)
	ok, err = repo.Start(ctx, item.ID)
	require.NoError(t, err)
	require.False(t, ok)
	require.ErrorIs(t, repo.Rate(ctx, item.ID, "excellent"), sql.ErrNoRows)
	item.Status, item.HTML, item.HTMLComplete = "completed", "<html><svg><animate/></svg></html>", true
	item.SVGCount, item.AnimationCount = 2, 1
	item.UpstreamModel, item.ResponseModel = "mapped", "actual"
	item.DurationMS, item.TTFTMS = 3000, 200
	item.InputTokens, item.OutputTokens, item.ReasoningTokens = 12, 37, 14
	require.NoError(t, repo.Save(ctx, &item))
	require.ErrorIs(t, repo.Save(ctx, &item), sql.ErrNoRows)
	require.NoError(t, repo.Rate(ctx, item.ID, "excellent"))
	item.Rating = "excellent"
	actual, err := repo.Detail(ctx, item.ID)
	require.NoError(t, err)
	require.Equal(t, item, *actual)
	results, err = repo.Results(ctx, j.ID)
	require.NoError(t, err)
	require.Empty(t, results[0].HTML)
	require.Equal(t, "excellent", results[0].Rating)
	ok, err = repo.Start(ctx, results[1].ID)
	require.NoError(t, err)
	require.True(t, ok)
	results[1].Status, results[1].Error = "failed", "timeout"
	require.NoError(t, repo.Save(ctx, &results[1]))
	require.NoError(t, repo.Finish(ctx, j.ID, "completed"))

	j.Status, j.Finished, j.Failed = "completed", 3, 1
	current, err := repo.Get(ctx, j.ID)
	require.NoError(t, err)
	require.Equal(t, j, *current)
	page, total, err := repo.List(ctx, 1, 1)
	require.NoError(t, err)
	require.Positive(t, total)
	require.Equal(t, []service.ModelQualityJob{j}, page)
	require.ErrorIs(t, repo.Cancel(ctx, j.ID), sql.ErrNoRows)
}

func TestModelQualitySingleWorkerLeaseAndCancellation(t *testing.T) {
	ctx := context.Background()
	repo := NewModelQualityRepository(integrationDB)
	first, second := createQualityTestJob(t, repo), createQualityTestJob(t, repo)
	type claim struct {
		id  int64
		err error
	}
	done := make(chan claim, 8)
	for i := 0; i < cap(done); i++ {
		go func() {
			id, err := repo.Claim(ctx)
			done <- claim{id, err}
		}()
	}
	winners := 0
	for i := 0; i < cap(done); i++ {
		c := <-done
		require.NoError(t, c.err)
		if c.id != 0 {
			winners++
			require.Equal(t, first.ID, c.id)
		}
	}
	require.Equal(t, 1, winners)
	ok, err := repo.Heartbeat(ctx, first.ID)
	require.NoError(t, err)
	require.True(t, ok)
	_, err = integrationDB.Exec("UPDATE seercat_quality_jobs SET heartbeat_at=NOW()-INTERVAL '3 minutes' WHERE id=$1", first.ID)
	require.NoError(t, err)
	ok, err = repo.Heartbeat(ctx, first.ID)
	require.NoError(t, err)
	require.False(t, ok)
	id, err := repo.Claim(ctx)
	require.NoError(t, err)
	require.Equal(t, second.ID, id)
	stale, err := repo.Get(ctx, first.ID)
	require.NoError(t, err)
	require.Equal(t, "failed", stale.Status)
	require.Equal(t, 2, stale.Failed)
	require.Equal(t, stale.Total, stale.Finished)
	interrupted, err := repo.Results(ctx, first.ID)
	require.NoError(t, err)
	require.Equal(t, "interrupted", interrupted[0].Error)
	older, _, err := repo.List(ctx, 2, 1)
	require.NoError(t, err)
	require.Equal(t, []service.ModelQualityJob{*stale}, older)
	items, err := repo.Results(ctx, second.ID)
	require.NoError(t, err)
	ok, err = repo.Start(ctx, items[0].ID)
	require.NoError(t, err)
	require.True(t, ok)
	require.NoError(t, repo.Cancel(ctx, second.ID))
	items[0].Status = "completed"
	require.ErrorIs(t, repo.Save(ctx, &items[0]), sql.ErrNoRows)
	require.ErrorIs(t, repo.Finish(ctx, id, "completed"), sql.ErrNoRows)
	items, err = repo.Results(ctx, second.ID)
	require.NoError(t, err)
	require.Equal(t, "cancelled", items[0].Status)
	require.Equal(t, "cancelled", items[1].Status)
	require.Equal(t, "skipped", items[2].Status)
}

func TestModelQualityRetentionAndMigration(t *testing.T) {
	ctx := context.Background()
	repo := NewModelQualityRepository(integrationDB)
	old, cancelled := createQualityTestJob(t, repo), createQualityTestJob(t, repo)
	running, queued := createQualityTestJob(t, repo), createQualityTestJob(t, repo)
	fresh := createQualityTestJob(t, repo)
	items, err := repo.Results(ctx, old.ID)
	require.NoError(t, err)
	id, err := repo.Claim(ctx)
	require.NoError(t, err)
	require.Equal(t, old.ID, id)
	ok, err := repo.Start(ctx, items[0].ID)
	require.NoError(t, err)
	require.True(t, ok)
	items[0].Status, items[0].HTML = "completed", "<html><svg/></html>"
	require.NoError(t, repo.Save(ctx, &items[0]))
	require.NoError(t, repo.Rate(ctx, items[0].ID, "normal"))
	require.NoError(t, repo.Finish(ctx, old.ID, "completed"))
	require.NoError(t, repo.Cancel(ctx, cancelled.ID))
	id, err = repo.Claim(ctx)
	require.NoError(t, err)
	require.Equal(t, running.ID, id)
	inFlight, err := repo.Results(ctx, running.ID)
	require.NoError(t, err)
	ok, err = repo.Start(ctx, inFlight[0].ID)
	require.NoError(t, err)
	require.True(t, ok)
	// Reapplying the SeerCat migration must preserve history.
	migration, err := migrations.FS.ReadFile("256_seercat_model_quality.sql")
	require.NoError(t, err)
	_, err = integrationDB.Exec(string(migration))
	require.NoError(t, err)
	_, err = integrationDB.Exec(`UPDATE seercat_quality_jobs
		SET created_at=statement_timestamp()-INTERVAL '168 hours' WHERE id IN ($1,$2,$3,$4)`,
		old.ID, cancelled.ID, running.ID, queued.ID)
	require.NoError(t, err)
	_, err = integrationDB.Exec("UPDATE seercat_quality_jobs SET created_at=statement_timestamp()-INTERVAL '167 hours' WHERE id=$1", fresh.ID)
	require.NoError(t, err)
	// Expiry is enforced on access, before the scheduled deletion.
	for _, j := range []service.ModelQualityJob{old, cancelled, running, queued} {
		_, err = repo.Get(ctx, j.ID)
		require.ErrorIs(t, err, sql.ErrNoRows)
		_, err = repo.Results(ctx, j.ID)
		require.ErrorIs(t, err, sql.ErrNoRows)
	}
	list, total, err := repo.List(ctx, 1, 5)
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Len(t, list, 1)
	require.Equal(t, fresh.ID, list[0].ID)
	_, err = repo.Detail(ctx, items[0].ID)
	require.ErrorIs(t, err, sql.ErrNoRows)
	require.ErrorIs(t, repo.Rate(ctx, items[0].ID, "suspect"), sql.ErrNoRows)
	require.ErrorIs(t, repo.Cancel(ctx, queued.ID), sql.ErrNoRows)
	ok, err = repo.Heartbeat(ctx, running.ID)
	require.NoError(t, err)
	require.False(t, ok)
	ok, err = repo.Start(ctx, inFlight[1].ID)
	require.NoError(t, err)
	require.False(t, ok)
	inFlight[0].Status = "completed"
	require.ErrorIs(t, repo.Save(ctx, &inFlight[0]), sql.ErrNoRows)
	require.ErrorIs(t, repo.Finish(ctx, running.ID, "completed"), sql.ErrNoRows)
	id, err = repo.Claim(ctx)
	require.NoError(t, err)
	require.Equal(t, fresh.ID, id)

	// Check the physical cascade independently of the visibility predicates.
	require.NoError(t, repo.Cleanup(ctx, time.Now().Add(-7*24*time.Hour)))
	var rows int
	require.NoError(t, integrationDB.QueryRow(`SELECT count(*) FROM seercat_quality_results WHERE job_id IN ($1,$2,$3,$4)`,
		old.ID, cancelled.ID, running.ID, queued.ID).Scan(&rows))
	require.Zero(t, rows)
	_, err = repo.Get(ctx, fresh.ID)
	require.NoError(t, err)
}

func TestModelQualityReopenActiveBeforeHistory(t *testing.T) {
	ctx := t.Context()
	repo := NewModelQualityRepository(integrationDB)
	first, second := createQualityTestJob(t, repo), createQualityTestJob(t, repo)
	third, last := createQualityTestJob(t, repo), createQualityTestJob(t, repo)
	require.NoError(t, repo.Cancel(ctx, last.ID))
	id, err := repo.Claim(ctx)
	require.NoError(t, err)
	require.Equal(t, first.ID, id)
	current, _, err := repo.List(ctx, 1, 1)
	require.NoError(t, err)
	require.Len(t, current, 1)
	require.Equal(t, first.ID, current[0].ID)
	require.Equal(t, "running", current[0].Status)
	runs, _, err := repo.List(ctx, 1, 4)
	require.NoError(t, err)
	require.Len(t, runs, 4)
	require.Equal(t, second.ID, runs[1].ID)
	require.Equal(t, third.ID, runs[2].ID)
	require.Equal(t, last.ID, runs[3].ID)
	require.NoError(t, repo.Cancel(ctx, first.ID))
	current, _, err = repo.List(ctx, 1, 1)
	require.NoError(t, err)
	require.Len(t, current, 1)
	require.Equal(t, second.ID, current[0].ID)
	require.Equal(t, "queued", current[0].Status)
}
