//go:build unit

// SEERCAT-CUSTOM(model-quality) — named time zones, reviewed cadence and independent jobs.
package service

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type qualityScheduleStore struct {
	*qualityFixture
	due    []QualitySchedule
	fired  []QualitySchedule
	queued []ModelQualityJob
}

func (r *qualityScheduleStore) DueSchedules(context.Context, time.Time) ([]QualitySchedule, error) {
	return r.due, nil
}
func (r *qualityScheduleStore) Schedules(context.Context) ([]QualitySchedule, error) {
	return slices.Clone(r.due), nil
}
func (r *qualityScheduleStore) SaveSchedule(_ context.Context, p QualitySchedule) (*QualitySchedule, error) {
	return &p, nil
}
func (r *qualityScheduleStore) FireSchedule(_ context.Context, p QualitySchedule, j *ModelQualityJob, items []ModelQualityResult) (bool, error) {
	r.fired = append(r.fired, p)
	if j != nil {
		r.queued = append(r.queued, *j)
		r.rows = items
	}
	return true, nil
}

func TestModelQualityScheduleZones(t *testing.T) {
	now := time.Date(2026, 12, 31, 0, 45, 0, 0, time.UTC)
	p := QualitySchedule{Timezone: "Asia/Singapore"}
	for expression, delay := range map[string]time.Duration{
		"50 * * * *": 5 * time.Minute,
		"45 8 * * *": 24 * time.Hour,
		"15 8 * * 5": 23*time.Hour + 30*time.Minute,
	} {
		p.Cron = expression
		next, err := nextQualityRun(p, now)
		require.NoError(t, err)
		require.Equal(t, now.Add(delay), next)
	}
	for _, expression := range []string{"* * * * *", "95 * * * *", "10 25 * * *", "10 9 * * 9", "@hourly", "TZ=UTC 30 8 * * *", ""} {
		p.Cron = expression
		_, err := nextQualityRun(p, now)
		require.Error(t, err)
	}
	p.RunAt = &now
	_, err := nextQualityRun(p, now)
	require.Error(t, err)
	p.RunAt = nil
	p.Timezone = "invalid/zone"
	p.Cron = "30 8 * * *"
	_, err = nextQualityRun(p, now)
	require.Error(t, err)
}
func TestModelQualityScheduleConfirmation(t *testing.T) {
	f, s := newQualityFixture()
	s.repo = &qualityScheduleStore{qualityFixture: f}
	when := time.Now().Add(time.Hour)
	p := QualitySchedule{Name: "Pelican", Timezone: "UTC", RunAt: &when, Input: qualityFixtureInput()}
	review, err := s.PlanSchedule(t.Context(), p)
	require.NoError(t, err)
	require.True(t, review.NextRunAt.Equal(when))
	require.Equal(t, 1, review.Requests)
	require.Equal(t, int64(2), review.FirstAccountID)
	p.Input.PlanToken = review.PlanToken
	saved, err := s.SaveSchedule(t.Context(), 18, p)
	require.NoError(t, err)
	require.Nil(t, saved.NextRunAt)
	require.False(t, saved.Enabled)
	require.Empty(t, saved.Input.PlanToken)
	require.Equal(t, 1, saved.Input.Repeats)
	require.Equal(t, 1, saved.Input.Concurrency)
	require.Equal(t, int64(18), saved.CreatorID)
	p.Enabled = true
	_, err = s.SaveSchedule(t.Context(), 18, p)
	require.Error(t, err, "enabling needs confirmation")
	review, err = s.PlanSchedule(t.Context(), p)
	require.NoError(t, err)
	p.Input.PlanToken = review.PlanToken
	saved, err = s.SaveSchedule(t.Context(), 18, p)
	require.NoError(t, err)
	require.True(t, saved.NextRunAt.Equal(when))
	require.Empty(t, f.rows)
}
func TestModelQualityScheduleNoReplay(t *testing.T) {
	f, s := newQualityFixture()
	now := time.Date(2026, 12, 31, 0, 45, 0, 0, time.UTC)
	due := now.Add(-30 * time.Hour)
	future := now.Add(time.Hour)
	plan := QualitySchedule{ID: 3, CreatorID: 18, Enabled: true, NextRunAt: &due, Timezone: "Asia/Singapore", Cron: "00 * * * *", Input: qualityFixtureInput()}
	repo := &qualityScheduleStore{qualityFixture: f}
	s.repo = repo
	once := plan
	once.ID = 4
	once.RunAt = &due
	once.Cron = ""
	busy := plan
	busy.ID = 5
	busy.LastJobID = 23
	busy.LastStatus = "running"
	waiting := plan
	waiting.ID = 6
	waiting.NextRunAt = &future
	disabled := plan
	disabled.ID = 7
	disabled.Enabled = false
	repo.due = []QualitySchedule{plan, once, busy, waiting, disabled}
	listed, err := s.Schedules(t.Context())
	require.NoError(t, err)
	require.Equal(t, 1, listed[0].Input.Repeats)
	require.Equal(t, 1, listed[0].Input.Concurrency)
	require.Equal(t, 2, repo.due[0].Input.Repeats, "dispatch still reads the legacy schedule")
	require.NoError(t, s.runDueSchedules(t.Context(), now))
	require.Len(t, repo.fired, 3)
	require.Len(t, repo.queued, 2)
	require.Equal(t, now.Add(15*time.Minute), *repo.fired[0].NextRunAt)
	require.True(t, repo.fired[0].Enabled)
	require.False(t, repo.fired[1].Enabled)
	require.Nil(t, repo.fired[1].NextRunAt)
	require.Equal(t, "skipped", repo.fired[2].LastStatus)
	require.Equal(t, ModelQualityPrompt, repo.queued[0].Prompt)
	require.Equal(t, int64(18), repo.queued[0].CreatorID)
	require.Equal(t, int64(7), repo.queued[0].GroupID)
	require.Equal(t, 1, repo.queued[0].Repeats)
	require.Equal(t, 1, repo.queued[0].Concurrency)
	require.Len(t, f.rows, 1)
	require.Equal(t, int64(2), f.rows[0].AccountID)
	// Re-evaluate group membership and schedulability at dispatch.
	repo.due = []QualitySchedule{plan}
	f.accounts[0].Schedulable = false
	require.NoError(t, s.runDueSchedules(t.Context(), now))
	require.Len(t, repo.queued, 2)
	require.Equal(t, "skipped", repo.fired[3].LastStatus)
	f.accounts = f.accounts[1:]
	require.NoError(t, s.runDueSchedules(t.Context(), now))
	require.Len(t, repo.queued, 3)
	require.Len(t, f.rows, 1)
	require.Equal(t, int64(1), f.rows[0].AccountID)
}
