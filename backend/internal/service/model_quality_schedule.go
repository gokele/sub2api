// SEERCAT-CUSTOM(model-quality) — schedules create ordinary reviewed jobs, never client-side timers.
package service

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

type QualitySchedulePlan struct {
	*ModelQualityPlan
	NextRunAt time.Time `json:"next_run_at"`
}

// Accept the three recurrence patterns shown in the editor. No ambiguous
// sub-minute, wildcard-minute, cron timezone override or catch-up loops.
var qualityRecurrence = regexp.MustCompile(`^[0-9]{1,2} (?:\* \* \* \*|[0-9]{1,2} \* \* (?:\*|[0-6]))$`)

func nextQualityRun(plan QualitySchedule, now time.Time) (time.Time, error) {
	invalid := infraerrors.BadRequest("INVALID_QUALITY_TIME", "Select a valid timezone and a future run time")
	if plan.Timezone == "" || plan.Timezone == "Local" || len(plan.Timezone) > 100 {
		return time.Time{}, invalid
	}
	location, err := time.LoadLocation(plan.Timezone)
	if err != nil {
		return time.Time{}, invalid
	}
	if plan.RunAt != nil {
		if plan.Cron != "" || !plan.RunAt.After(now) {
			return time.Time{}, invalid
		}
		return plan.RunAt.UTC(), nil
	}
	if !qualityRecurrence.MatchString(plan.Cron) {
		return time.Time{}, invalid
	}
	next, err := computeNextRun(plan.Cron, now.In(location))
	if err != nil || !next.After(now) {
		return time.Time{}, invalid
	}
	return next.UTC(), nil
}

func (s *ModelQualityService) planSchedule(ctx context.Context, p *QualitySchedule, now time.Time) (*QualitySchedulePlan, error) {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" || utf8.RuneCountInString(p.Name) > 80 || strings.IndexFunc(p.Name, unicode.IsControl) >= 0 || p.ID < 0 || p.ID > 0 && p.Revision < 1 {
		return nil, infraerrors.BadRequest("INVALID_QUALITY_SCHEDULE", "Invalid schedule name or revision")
	}
	next, err := nextQualityRun(*p, now)
	if err != nil {
		return nil, err
	}
	plan, _, err := s.prepare(ctx, &p.Input)
	if err != nil {
		return nil, err
	}
	// A different cadence, time, target or change to the set of accounts
	// between review and save requires reconfirmation.
	fingerprint := fmt.Sprintf("%s/%d/%d/%q/%t/%q/%q/%s", plan.PlanToken, p.ID, p.Revision, p.Name, p.Enabled, p.Timezone, p.Cron, next.Format(time.RFC3339Nano))
	plan.PlanToken = fmt.Sprintf("%x", sha256.Sum256([]byte(fingerprint)))
	return &QualitySchedulePlan{ModelQualityPlan: plan, NextRunAt: next}, nil
}

func (s *ModelQualityService) PlanSchedule(ctx context.Context, p QualitySchedule) (*QualitySchedulePlan, error) {
	return s.planSchedule(ctx, &p, time.Now())
}
func (s *ModelQualityService) SaveSchedule(ctx context.Context, creator int64, p QualitySchedule) (*QualitySchedule, error) {
	review, err := s.planSchedule(ctx, &p, time.Now())
	if err != nil {
		return nil, err
	}
	if p.Input.PlanToken != review.PlanToken {
		return nil, infraerrors.Conflict("QUALITY_PLAN_CHANGED", "Refresh the schedule estimate before saving")
	}
	if p.Enabled && review.Requests == 0 && p.Input.GroupID == 0 {
		return nil, infraerrors.BadRequest("QUALITY_NO_ACCOUNTS", "No eligible accounts")
	}
	p.CreatorID = creator
	p.LastRunAt, p.NextRunAt, p.LastJobID, p.LastStatus = nil, nil, 0, ""
	p.Input.PlanToken = ""
	if p.Enabled {
		p.NextRunAt = &review.NextRunAt
	}
	return s.repo.SaveSchedule(ctx, p)
}
func (s *ModelQualityService) Schedules(ctx context.Context) ([]QualitySchedule, error) {
	plans, err := s.repo.Schedules(ctx)
	if err != nil {
		return nil, err
	}
	for i := range plans {
		plans[i].Input.limitGroupSample()
	}
	return plans, nil
}
func (s *ModelQualityService) DisableSchedule(ctx context.Context, id, revision int64) error {
	return s.repo.DisableSchedule(ctx, id, revision)
}
func (s *ModelQualityService) DeleteSchedule(ctx context.Context, id, revision int64) error {
	return s.repo.DeleteSchedule(ctx, id, revision)
}

func (s *ModelQualityService) scheduleLoop(ctx context.Context) {
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	for ctx.Err() == nil {
		scan, stop := context.WithTimeout(ctx, 30*time.Second)
		err := s.runDueSchedules(scan, time.Now())
		stop()
		if err != nil && ctx.Err() == nil {
			slog.Warn("model quality schedule scan failed")
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (s *ModelQualityService) runDueSchedules(ctx context.Context, now time.Time) error {
	plans, err := s.repo.DueSchedules(ctx, now)
	if err != nil {
		return err
	}
	for _, plan := range plans {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !plan.Enabled || plan.NextRunAt == nil || plan.NextRunAt.After(now) {
			continue
		}
		if err := s.fireSchedule(ctx, plan, now); err != nil && ctx.Err() == nil {
			slog.Warn("model quality schedule handoff failed", "schedule_id", plan.ID)
		}
	}
	return ctx.Err()
}

func (s *ModelQualityService) fireSchedule(ctx context.Context, p QualitySchedule, now time.Time) error {
	// Advance from now, not the previous occurrence: do not replay missed
	// intervals after downtime. A one-off is consumed atomically with its job.
	p.LastRunAt = &now
	p.NextRunAt = nil
	valid := true
	if p.RunAt != nil {
		p.Enabled = false
	} else if next, err := nextQualityRun(p, now); err != nil {
		p.Enabled, valid = false, false
	} else {
		p.NextRunAt = &next
	}
	var job *ModelQualityJob
	var items []ModelQualityResult
	switch {
	case !valid:
		p.LastStatus = "failed"
	case p.LastJobID > 0 && (p.LastStatus == "running" || p.LastStatus == "queued"):
		p.LastStatus = "skipped"
	default:
		plan, rows, err := s.prepare(ctx, &p.Input)
		switch {
		case err != nil:
			p.LastStatus = "failed"
		case plan.Requests == 0:
			p.LastStatus = "skipped"
		default:
			p.LastStatus = "queued"
			items = rows
			job = newQualityJob(p.CreatorID, p.Input, plan, len(items))
		}
	}
	ok, err := s.repo.FireSchedule(ctx, p, job, items)
	if ok && err == nil && job != nil {
		s.notifyWorker()
	}
	return err
}
