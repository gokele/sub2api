//go:build integration

// SEERCAT-CUSTOM(model-quality) — run only against an isolated migrated PostgreSQL.
package repository

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func newQualityScheduleTest(t *testing.T, at time.Time, once bool) (*modelQualityRepository, service.QualitySchedule) {
	t.Helper()
	repo := &modelQualityRepository{db: integrationDB}
	model := fmt.Sprintf("schedule-test-%d", time.Now().UnixNano())
	plan := service.QualitySchedule{
		Name: "Sample schedule", CreatorID: 42, Timezone: "Asia/Shanghai",
		NextRunAt: &at, Enabled: true,
		Input: service.ModelQualityInput{AccountIDs: []int64{17}, Model: model, Repeats: 1, Concurrency: 1, PlanToken: "do-not-store"},
	}
	if once {
		plan.RunAt = &at
	} else {
		plan.Cron = "0 * * * *"
	}
	saved, err := repo.SaveSchedule(t.Context(), plan)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := integrationDB.Exec("DELETE FROM seercat_quality_schedules WHERE id=$1", saved.ID)
		require.NoError(t, err)
		_, err = integrationDB.Exec("DELETE FROM seercat_quality_jobs WHERE model=$1", model)
		require.NoError(t, err)
	})
	require.Equal(t, int64(1), saved.Revision)
	require.Empty(t, saved.Input.PlanToken)
	require.Equal(t, []int64{17}, saved.Input.AccountIDs)
	return repo, *saved
}

func readQualityScheduleTest(t *testing.T, repo *modelQualityRepository, id int64) service.QualitySchedule {
	t.Helper()
	plans, err := repo.Schedules(t.Context())
	require.NoError(t, err)
	for _, plan := range plans {
		if plan.ID == id {
			return plan
		}
	}
	t.Fatalf("missing schedule %d", id)
	return service.QualitySchedule{}
}

func TestModelQualityScheduleAtomicFire(t *testing.T) {
	ctx := t.Context()
	now := time.Now().UTC().Truncate(time.Second)
	repo, plan := newQualityScheduleTest(t, now, false)
	var hasToken bool
	require.NoError(t, integrationDB.QueryRow("SELECT input ? 'plan_token' FROM seercat_quality_schedules WHERE id=$1", plan.ID).Scan(&hasToken))
	require.False(t, hasToken)
	early, next := now.Add(-time.Second), now.Add(time.Hour)
	plan.LastRunAt, plan.NextRunAt = &early, &next
	ok, err := repo.FireSchedule(ctx, plan, nil, nil)
	require.NoError(t, err)
	require.False(t, ok)
	plan.LastRunAt, plan.LastStatus = &now, "queued"
	type outcome struct {
		ok  bool
		err error
		job service.ModelQualityJob
	}
	done := make(chan outcome, 8)
	start := make(chan struct{})
	for i := 0; i < cap(done); i++ {
		go func() {
			<-start
			job := service.ModelQualityJob{CreatorID: 42, Model: plan.Input.Model, Prompt: service.ModelQualityPrompt, Repeats: 1, Concurrency: 1}
			fired, err := repo.FireSchedule(ctx, plan, &job, []service.ModelQualityResult{{AccountID: 17, Attempt: 1}})
			done <- outcome{fired, err, job}
		}()
	}
	close(start)
	var jobID int64
	for i := 0; i < cap(done); i++ {
		result := <-done
		require.NoError(t, result.err)
		if result.ok {
			require.Zero(t, jobID)
			jobID = result.job.ID
			require.Equal(t, "queued", result.job.Status)
		} else {
			require.Zero(t, result.job.ID)
		}
	}
	require.Positive(t, jobID)
	var count int
	require.NoError(t, integrationDB.QueryRow("SELECT COUNT(*) FROM seercat_quality_jobs WHERE model=$1", plan.Input.Model).Scan(&count))
	require.Equal(t, 1, count)
	rows, err := repo.Results(ctx, jobID)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, int64(17), rows[0].AccountID)
	_, err = repo.SaveSchedule(ctx, plan)
	require.Equal(t, http.StatusConflict, infraerrors.Code(err))
	require.Equal(t, http.StatusConflict, infraerrors.Code(repo.DisableSchedule(ctx, plan.ID, plan.Revision)))
	require.Equal(t, http.StatusConflict, infraerrors.Code(repo.DeleteSchedule(ctx, plan.ID, plan.Revision)))

	// A skipped tick retains the active job and its live status.
	current := readQualityScheduleTest(t, repo, plan.ID)
	require.Equal(t, jobID, current.LastJobID)
	require.Equal(t, int64(2), current.Revision)
	require.True(t, current.LastRunAt.Equal(now))
	require.True(t, current.NextRunAt.Equal(next))
	later := next.Add(time.Hour)
	current.NextRunAt, current.LastRunAt, current.LastStatus = &later, &next, "busy"
	ok, err = repo.FireSchedule(ctx, current, nil, nil)
	require.NoError(t, err)
	require.True(t, ok)
	current = readQualityScheduleTest(t, repo, plan.ID)
	require.Equal(t, jobID, current.LastJobID)
	require.Equal(t, "queued", current.LastStatus)
	require.True(t, current.LastRunAt.Equal(next))

	// Manual edits and disabling must not alter the job or server-owned history.
	current.Name, current.CreatorID, current.LastJobID, current.LastRunAt, current.LastStatus = "Renamed", 3, 0, nil, "fake"
	updated, err := repo.SaveSchedule(ctx, current)
	require.NoError(t, err)
	require.Equal(t, int64(42), updated.CreatorID)
	require.Equal(t, jobID, updated.LastJobID)
	require.Equal(t, "queued", updated.LastStatus)
	require.True(t, updated.LastRunAt.Equal(next))
	require.Equal(t, int64(4), updated.Revision)
	require.NoError(t, repo.DisableSchedule(ctx, plan.ID, updated.Revision))
	disabled := readQualityScheduleTest(t, repo, plan.ID)
	require.False(t, disabled.Enabled)
	require.Nil(t, disabled.NextRunAt)
	require.Equal(t, int64(5), disabled.Revision)
	require.NoError(t, repo.DeleteSchedule(ctx, plan.ID, disabled.Revision))
	job, err := repo.Get(ctx, jobID)
	require.NoError(t, err)
	require.Equal(t, "queued", job.Status)
}

func TestModelQualityScheduleRollbackAndExpiry(t *testing.T) {
	ctx := t.Context()
	now := time.Now().UTC().Truncate(time.Second)
	repo, plan := newQualityScheduleTest(t, now, true)
	require.True(t, plan.RunAt.Equal(now))
	plan.LastRunAt, plan.NextRunAt, plan.Enabled, plan.LastStatus = &now, nil, false, "queued"
	job := service.ModelQualityJob{CreatorID: 42, Model: plan.Input.Model, Prompt: service.ModelQualityPrompt, Repeats: 1, Concurrency: 1}
	item := service.ModelQualityResult{AccountID: 17, Attempt: 1}
	// The job insert succeeds, then duplicate attempts fail. Roll back both
	// the new job and the schedule so the same occurrence remains due.
	ok, err := repo.FireSchedule(ctx, plan, &job, []service.ModelQualityResult{item, item})
	require.Error(t, err)
	require.False(t, ok)
	require.Zero(t, job.ID)
	var count int
	require.NoError(t, integrationDB.QueryRow("SELECT COUNT(*) FROM seercat_quality_jobs WHERE model=$1", plan.Input.Model).Scan(&count))
	require.Zero(t, count)
	due, err := repo.DueSchedules(ctx, now)
	require.NoError(t, err)
	require.Len(t, due, 1)
	require.Equal(t, plan.Revision, due[0].Revision)
	require.Nil(t, due[0].LastRunAt)
	ok, err = repo.FireSchedule(ctx, plan, &job, []service.ModelQualityResult{item})
	require.NoError(t, err)
	require.True(t, ok)
	require.Positive(t, job.ID)
	after := readQualityScheduleTest(t, repo, plan.ID)
	require.False(t, after.Enabled)
	require.Nil(t, after.NextRunAt)
	require.Equal(t, job.ID, after.LastJobID)
	require.NoError(t, repo.Cancel(ctx, job.ID))
	require.Equal(t, "cancelled", readQualityScheduleTest(t, repo, plan.ID).LastStatus)
	_, err = integrationDB.Exec("UPDATE seercat_quality_jobs SET created_at=NOW()-INTERVAL '8 days' WHERE id=$1", job.ID)
	require.NoError(t, err)
	expired := readQualityScheduleTest(t, repo, plan.ID)
	require.Zero(t, expired.LastJobID)
	require.NotEqual(t, "queued", expired.LastStatus)
	_, err = integrationDB.Exec("DELETE FROM seercat_quality_jobs WHERE id=$1", job.ID)
	require.NoError(t, err)
	require.Zero(t, readQualityScheduleTest(t, repo, plan.ID).LastJobID)
}

func TestModelQualityScheduleSkippedAfterJobFinished(t *testing.T) {
	ctx := t.Context()
	now := time.Now().UTC().Truncate(time.Second)
	repo, plan := newQualityScheduleTest(t, now, false)
	next, later := now.Add(time.Hour), now.Add(2*time.Hour)
	plan.LastRunAt, plan.NextRunAt, plan.LastStatus = &now, &next, "queued"
	job := service.ModelQualityJob{CreatorID: 42, Model: plan.Input.Model, Prompt: service.ModelQualityPrompt, Repeats: 1, Concurrency: 1}
	ok, err := repo.FireSchedule(ctx, plan, &job, []service.ModelQualityResult{{AccountID: 17, Attempt: 1}})
	require.NoError(t, err)
	require.True(t, ok)
	require.NoError(t, repo.Cancel(ctx, job.ID))
	plan = readQualityScheduleTest(t, repo, plan.ID)
	plan.LastRunAt, plan.NextRunAt, plan.LastStatus = &next, &later, "skipped"
	ok, err = repo.FireSchedule(ctx, plan, nil, nil)
	require.NoError(t, err)
	require.True(t, ok)
	current := readQualityScheduleTest(t, repo, plan.ID)
	require.Zero(t, current.LastJobID)
	require.Equal(t, "skipped", current.LastStatus)
}

func TestModelQualityScheduleDueLimit(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	repo, disabled := newQualityScheduleTest(t, now.Add(-time.Hour), true)
	require.NoError(t, repo.DisableSchedule(t.Context(), disabled.ID, disabled.Revision))
	newQualityScheduleTest(t, now.Add(time.Second), true)
	var first int64
	for i := 0; i < 33; i++ {
		_, plan := newQualityScheduleTest(t, now.Add(-time.Duration(i)*time.Minute), true)
		first = plan.ID
	}
	due, err := repo.DueSchedules(t.Context(), now)
	require.NoError(t, err)
	require.Len(t, due, 32)
	require.Equal(t, first, due[0].ID)
	for i, plan := range due {
		require.True(t, plan.Enabled)
		require.True(t, plan.NextRunAt.Equal(now.Add(-time.Duration(32-i)*time.Minute)))
	}
}
