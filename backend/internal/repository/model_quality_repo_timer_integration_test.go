//go:build integration

// SEERCAT-CUSTOM(model-quality) — persisted live sample clocks.
package repository

import (
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/Wei-Shaw/sub2api/migrations"
	"github.com/stretchr/testify/require"
)

func startQualityTimerTest(t *testing.T, repo service.ModelQualityRepository) (int64, []service.ModelQualityResult) {
	t.Helper()
	ctx := t.Context()
	j := createQualityTestJob(t, repo)
	id, err := repo.Claim(ctx)
	require.NoError(t, err)
	require.Equal(t, j.ID, id)
	items, err := repo.Results(ctx, id)
	require.NoError(t, err)
	for _, item := range items {
		require.Nil(t, item.ElapsedMS)
	}
	ok, err := repo.Start(ctx, items[0].ID)
	require.NoError(t, err)
	require.True(t, ok)
	v, err := repo.Detail(ctx, items[0].ID)
	require.NoError(t, err)
	require.NotNil(t, v.ElapsedMS)
	require.GreaterOrEqual(t, *v.ElapsedMS, int64(0))
	return id, items
}

func TestModelQualityElapsedResumeAndLegacy(t *testing.T) {
	ctx := t.Context()
	repo := NewModelQualityRepository(integrationDB)
	id, items := startQualityTimerTest(t, repo)
	first, second := items[0], items[1]
	// A backward clock adjustment must produce a known zero, not an absent timer.
	_, err := integrationDB.Exec("UPDATE seercat_quality_results SET started_at=statement_timestamp()+INTERVAL '1 hour' WHERE id=$1", first.ID)
	require.NoError(t, err)
	v, err := repo.Detail(ctx, first.ID)
	require.NoError(t, err)
	require.NotNil(t, v.ElapsedMS)
	require.Zero(t, *v.ElapsedMS)
	payload, err := json.Marshal(v)
	require.NoError(t, err)
	require.Contains(t, string(payload), `"elapsed_ms":0`)

	_, err = integrationDB.Exec("UPDATE seercat_quality_results SET started_at=statement_timestamp()-INTERVAL '8 seconds' WHERE id=$1", first.ID)
	require.NoError(t, err)
	ok, err := repo.Start(ctx, first.ID)
	require.NoError(t, err)
	require.False(t, ok)
	ok, err = repo.Start(ctx, second.ID)
	require.NoError(t, err)
	require.True(t, ok)
	// Simulate a v256 in-flight row. Never use the enqueue time as its start.
	_, err = integrationDB.Exec("UPDATE seercat_quality_results SET started_at=NULL,duration_ms=27 WHERE id=$1", second.ID)
	require.NoError(t, err)
	migration, err := migrations.FS.ReadFile("257_seercat_quality_started_at.sql")
	require.NoError(t, err)
	_, err = integrationDB.Exec(string(migration))
	require.NoError(t, err)
	resumed := NewModelQualityRepository(integrationDB)
	list, err := resumed.Results(ctx, id)
	require.NoError(t, err)
	require.NotNil(t, list[0].ElapsedMS)
	require.GreaterOrEqual(t, *list[0].ElapsedMS, int64(8000))
	require.Nil(t, list[1].ElapsedMS)
	require.Nil(t, list[2].ElapsedMS)
	current, err := resumed.Get(ctx, id)
	require.NoError(t, err)
	require.Equal(t, 2, current.Running)
	page, _, err := resumed.List(ctx, 1, 1)
	require.NoError(t, err)
	require.Len(t, page, 1)
	require.Equal(t, 2, page[0].Running)

	first.Status, first.DurationMS = "completed", 311
	require.NoError(t, resumed.Save(ctx, &first))
	current, err = resumed.Get(ctx, id)
	require.NoError(t, err)
	require.Equal(t, 1, current.Running)
	require.NoError(t, resumed.Cancel(ctx, id))
	list, err = resumed.Results(ctx, id)
	require.NoError(t, err)
	require.Equal(t, int64(311), list[0].DurationMS)
	require.Equal(t, int64(27), list[1].DurationMS)
	for _, item := range list {
		require.Nil(t, item.ElapsedMS)
	}
	payload, err = json.Marshal(list)
	require.NoError(t, err)
	require.NotContains(t, string(payload), "elapsed_ms")
}

func TestModelQualityElapsedFreeze(t *testing.T) {
	for _, transition := range []string{"cancel", "finish", "stale", "failed"} {
		t.Run(transition, func(t *testing.T) {
			ctx := t.Context()
			repo := NewModelQualityRepository(integrationDB)
			id, items := startQualityTimerTest(t, repo)
			item := items[0]
			_, err := integrationDB.Exec("UPDATE seercat_quality_results SET started_at=statement_timestamp()-INTERVAL '9 seconds' WHERE id=$1", item.ID)
			require.NoError(t, err)
			switch transition {
			case "cancel":
				require.NoError(t, repo.Cancel(ctx, id))
			case "finish":
				require.NoError(t, repo.Finish(ctx, id, "failed"))
			case "stale":
				_, err = integrationDB.Exec("UPDATE seercat_quality_jobs SET heartbeat_at=NOW()-INTERVAL '3 minutes' WHERE id=$1", id)
				require.NoError(t, err)
				got, err := repo.Claim(ctx)
				require.NoError(t, err)
				require.Zero(t, got)
			case "failed":
				item.Status, item.Error = "failed", "probe_unavailable"
				require.NoError(t, repo.Save(ctx, &item))
				require.NoError(t, repo.Finish(ctx, id, "completed"))
			}
			job, err := repo.Get(ctx, id)
			require.NoError(t, err)
			require.Zero(t, job.Running)
			list, err := repo.Results(ctx, id)
			require.NoError(t, err)
			require.Nil(t, list[0].ElapsedMS)
			require.GreaterOrEqual(t, list[0].DurationMS, int64(9000))
			require.Zero(t, list[1].DurationMS)
			require.Zero(t, list[2].DurationMS)
			item.Status, item.DurationMS = "completed", 1
			require.ErrorIs(t, repo.Save(ctx, &item), sql.ErrNoRows)
			v, err := repo.Detail(ctx, item.ID)
			require.NoError(t, err)
			require.Equal(t, list[0].DurationMS, v.DurationMS)
		})
	}
}
