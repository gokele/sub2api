// SEERCAT-CUSTOM(model-quality) — persisted schedules and atomic queue handoff.
package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

// The job history expires independently of the schedule. Never keep pointing
// at a removed job, or treat its stale "queued" snapshot as a running task.
const qualityScheduleSelect = `
	SELECT s.id, s.creator_id, s.name, s.timezone, s.cron, s.run_at, s.next_run_at, s.last_run_at,
	       s.enabled, COALESCE(j.id,0),
	       COALESCE(j.status, CASE WHEN s.last_status IN ('queued','running') THEN '' ELSE s.last_status END),
	       s.revision, s.input FROM `
const qualityScheduleJoin = ` s LEFT JOIN seercat_quality_jobs j
	ON j.id=s.last_job_id AND j.created_at > ` + qualityHistoryCutoff

func scanQualitySchedule(row rowScanner) (service.QualitySchedule, error) {
	var plan service.QualitySchedule
	var input []byte
	err := row.Scan(&plan.ID, &plan.CreatorID, &plan.Name, &plan.Timezone, &plan.Cron,
		&plan.RunAt, &plan.NextRunAt, &plan.LastRunAt, &plan.Enabled, &plan.LastJobID,
		&plan.LastStatus, &plan.Revision, &input)
	if err == nil {
		err = json.Unmarshal(input, &plan.Input)
	}
	return plan, err
}

func (r *modelQualityRepository) schedules(ctx context.Context, suffix string, args ...any) ([]service.QualitySchedule, error) {
	rows, err := r.db.QueryContext(ctx, qualityScheduleSelect+"seercat_quality_schedules"+qualityScheduleJoin+suffix, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]service.QualitySchedule, 0)
	for rows.Next() {
		plan, err := scanQualitySchedule(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, plan)
	}
	return out, rows.Err()
}

func (r *modelQualityRepository) Schedules(ctx context.Context) ([]service.QualitySchedule, error) {
	return r.schedules(ctx, " ORDER BY s.id DESC")
}

func (r *modelQualityRepository) DueSchedules(ctx context.Context, now time.Time) ([]service.QualitySchedule, error) {
	return r.schedules(ctx, " WHERE s.enabled AND s.next_run_at <= $1 ORDER BY s.next_run_at, s.id LIMIT 32", now)
}

func qualityScheduleWriteError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return infraerrors.Conflict("QUALITY_SCHEDULE_CHANGED", "Schedule changed or was removed. Refresh before editing.")
	}
	return err
}

func (r *modelQualityRepository) SaveSchedule(ctx context.Context, plan service.QualitySchedule) (*service.QualitySchedule, error) {
	plan.Input.PlanToken = ""
	input, err := json.Marshal(plan.Input)
	if err != nil {
		return nil, err
	}
	args := []any{plan.Name, plan.Timezone, plan.Cron, plan.RunAt, plan.NextRunAt, plan.Enabled, string(input)}
	var write string
	if plan.ID == 0 {
		write = `INSERT INTO seercat_quality_schedules
			(name, timezone, cron, run_at, next_run_at, enabled, input, creator_id)
			VALUES ($1,$2,$3,$4,$5,$6,$7::jsonb - 'plan_token',$8)`
		args = append(args, plan.CreatorID)
	} else {
		// Keep creator and run history server-owned on manual edits.
		write = `UPDATE seercat_quality_schedules SET name=$1, timezone=$2, cron=$3, run_at=$4,
			next_run_at=$5, enabled=$6, input=$7::jsonb - 'plan_token', revision=revision+1
			WHERE id=$8 AND revision=$9`
		args = append(args, plan.ID, plan.Revision)
	}
	query := "WITH saved AS (" + write + " RETURNING *)" + qualityScheduleSelect + "saved" + qualityScheduleJoin
	saved, err := scanQualitySchedule(r.db.QueryRowContext(ctx, query, args...))
	if err != nil {
		return nil, qualityScheduleWriteError(err)
	}
	return &saved, nil
}

func (r *modelQualityRepository) DisableSchedule(ctx context.Context, id, revision int64) error {
	err := r.db.QueryRowContext(ctx, `
		UPDATE seercat_quality_schedules SET enabled=FALSE, next_run_at=NULL, revision=revision+1
		WHERE id=$1 AND revision=$2 RETURNING id`, id, revision).Scan(&id)
	return qualityScheduleWriteError(err)
}

func (r *modelQualityRepository) DeleteSchedule(ctx context.Context, id, revision int64) error {
	err := r.db.QueryRowContext(ctx, "DELETE FROM seercat_quality_schedules WHERE id=$1 AND revision=$2 RETURNING id", id, revision).Scan(&id)
	return qualityScheduleWriteError(err)
}

// Multiple instances may see the same due occurrence. Only the transaction
// that locks the still-due revision may create its job or advance the clock.
func (r *modelQualityRepository) FireSchedule(ctx context.Context, plan service.QualitySchedule, job *service.ModelQualityJob, items []service.ModelQualityResult) (bool, error) {
	if plan.LastRunAt == nil {
		return false, errors.New("missing quality schedule run time")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()

	var id int64
	err = tx.QueryRowContext(ctx, `
		SELECT id FROM seercat_quality_schedules WHERE id=$1 AND revision=$2
		AND enabled AND next_run_at <= $3 FOR UPDATE`, plan.ID, plan.Revision, plan.LastRunAt).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var saved service.ModelQualityJob
	if job != nil {
		saved = *job
		if err := createQualityJobTx(ctx, tx, &saved, items); err != nil {
			return false, err
		}
	}
	// Retain an unfinished job across skipped ticks to avoid overlapping runs.
	// A completed job must not mask a new failure to enqueue the next run.
	_, err = tx.ExecContext(ctx, `
		UPDATE seercat_quality_schedules s SET last_run_at=$2, next_run_at=$3, enabled=$4,
			last_status=$5, last_job_id=CASE
				WHEN $6::bigint > 0 THEN $6
				WHEN EXISTS (SELECT 1 FROM seercat_quality_jobs j WHERE j.id=s.last_job_id
					AND j.status IN ('queued','running') AND j.created_at > `+qualityHistoryCutoff+`)
				THEN s.last_job_id ELSE NULL END,
			revision=revision+1 WHERE id=$1`, id, plan.LastRunAt, plan.NextRunAt, plan.Enabled, plan.LastStatus, saved.ID)
	if err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	if job != nil {
		*job = saved
	}
	return true, nil
}
