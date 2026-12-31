// SEERCAT-CUSTOM(model-quality) — isolated admin benchmark queue and history.
package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

type modelQualityRepository struct{ db *sql.DB }

// Expire exactly 7×24 hours after creation, independently of the cleanup
// ticker, transaction start time and local daylight-saving transitions.
const qualityHistoryCutoff = "(statement_timestamp() - INTERVAL '168 hours')"

// Job and result snapshots are created together. Check the indexed result
// timestamp first and enforce the parent job deadline even on imported rows.
const qualityVisibleResult = `r.created_at > ` + qualityHistoryCutoff + `
	AND EXISTS (SELECT 1 FROM seercat_quality_jobs j WHERE j.id = r.job_id AND j.created_at > ` + qualityHistoryCutoff + `)`

func NewModelQualityRepository(db *sql.DB) service.ModelQualityRepository {
	return &modelQualityRepository{db: db}
}

func (r *modelQualityRepository) Create(ctx context.Context, job *service.ModelQualityJob, items []service.ModelQualityResult) error {
	if job == nil || len(items) == 0 {
		return errors.New("empty quality job")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	saved := *job
	if err := createQualityJobTx(ctx, tx, &saved, items); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	*job = saved
	return nil
}

// SEERCAT-CUSTOM(model-quality) The schedule and its new job commit together.
// Callers publish the local job copy only once the transaction succeeds.
func createQualityJobTx(ctx context.Context, tx *sql.Tx, job *service.ModelQualityJob, items []service.ModelQualityResult) error {
	if len(items) == 0 {
		return errors.New("empty quality job")
	}
	ids := make([]int64, len(items))
	names := make([]string, len(items))
	attempts := make([]int64, len(items))
	statuses := make([]string, len(items))
	reasons := make([]string, len(items))
	skipped := 0
	for i, v := range items {
		ids[i], names[i], attempts[i], reasons[i] = v.AccountID, v.AccountName, int64(v.Attempt), v.Error
		switch v.Status {
		case "", "queued":
			statuses[i] = "queued"
		case "skipped":
			statuses[i] = "skipped"
			skipped++
		default:
			return errors.New("invalid initial quality result status")
		}
	}
	status := "queued"
	if skipped == len(items) {
		status = "completed"
	}
	var id int64
	var created time.Time
	err := tx.QueryRowContext(ctx, `
		INSERT INTO seercat_quality_jobs (group_id,creator_id,model,effort,prompt,repeats,concurrency,status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id,created_at`,
		job.GroupID, job.CreatorID, job.Model, job.Effort, job.Prompt, job.Repeats, job.Concurrency, status,
	).Scan(&id, &created)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO seercat_quality_results (job_id,model,account_id,account_name,attempt,status,error_message)
		SELECT $1,$2,account_id,account_name,attempt,status,error_message
		FROM unnest($3::bigint[], $4::text[], $5::integer[], $6::text[], $7::text[])
			AS r(account_id,account_name,attempt,status,error_message)`,
		id, job.Model, pq.Array(ids), pq.Array(names), pq.Array(attempts), pq.Array(statuses), pq.Array(reasons))
	if err != nil {
		return err
	}
	job.ID, job.CreatedAt, job.Status = id, created, status
	job.Total, job.Running, job.Skipped, job.Finished, job.Failed = len(items), 0, skipped, skipped, 0
	job.Progress = nil
	return nil
}

// Only the active job needs its sample counters. Keep this projection
// explicit so generated text and credentials cannot enter the SSE payload.
const qualityJobColumns = `
	SELECT j.id,j.group_id,j.creator_id,j.model,j.effort,j.prompt,j.repeats,j.concurrency,j.status,j.created_at,
	       counts.total,counts.running,counts.finished,counts.skipped,counts.failed,
	       CASE WHEN counts.running > 0 THEN (
		       SELECT json_agg(live ORDER BY live.id)
		       FROM (
			       SELECT id,ttft_ms,estimated_output_tokens,input_tokens,output_tokens,reasoning_tokens
			       FROM seercat_quality_results
			       WHERE job_id=j.id AND status='running' ORDER BY id LIMIT 5
		       ) live
	       ) END
	FROM `

const qualityJobCounts = ` j
	CROSS JOIN LATERAL (
		SELECT COUNT(*) AS total,
		       COUNT(*) FILTER (WHERE status='running') AS running,
		       COUNT(*) FILTER (WHERE status NOT IN ('queued','running')) AS finished,
		       COUNT(*) FILTER (WHERE status='skipped') AS skipped,
		       COUNT(*) FILTER (WHERE status='failed') AS failed
		FROM seercat_quality_results WHERE job_id = j.id
	) counts`

// Put the current job first on re-entry, followed by the FIFO queue and
// newest finished runs. Compute sample counts only for the page on screen.
const qualityJobsOrder = ` ORDER BY CASE status WHEN 'running' THEN 0 WHEN 'queued' THEN 1 ELSE 2 END,
    CASE WHEN status = 'queued' THEN id END, id DESC`
const qualityJobsPage = qualityJobColumns + `(SELECT * FROM seercat_quality_jobs
    WHERE created_at > ` + qualityHistoryCutoff + qualityJobsOrder + ` LIMIT $1 OFFSET $2)` + qualityJobCounts + qualityJobsOrder
const qualityJobSelect = qualityJobColumns + "seercat_quality_jobs" + qualityJobCounts + " WHERE j.created_at > " + qualityHistoryCutoff

func scanQualityJob(row rowScanner) (service.ModelQualityJob, error) {
	var j service.ModelQualityJob
	var progress []byte
	err := row.Scan(&j.ID, &j.GroupID, &j.CreatorID, &j.Model, &j.Effort, &j.Prompt, &j.Repeats, &j.Concurrency,
		&j.Status, &j.CreatedAt, &j.Total, &j.Running, &j.Finished, &j.Skipped, &j.Failed, &progress)
	if err == nil && len(progress) > 0 {
		err = json.Unmarshal(progress, &j.Progress)
	}
	return j, err
}

func (r *modelQualityRepository) Get(ctx context.Context, id int64) (*service.ModelQualityJob, error) {
	j, err := scanQualityJob(r.db.QueryRowContext(ctx, qualityJobSelect+" AND j.id=$1", id))
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func (r *modelQualityRepository) List(ctx context.Context, page, size int) ([]service.ModelQualityJob, int, error) {
	var total int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM seercat_quality_jobs WHERE created_at > "+qualityHistoryCutoff).Scan(&total); err != nil {
		return nil, 0, err
	}
	p := pagination.PaginationParams{Page: page, PageSize: size}
	rows, err := r.db.QueryContext(ctx, qualityJobsPage, p.Limit(), p.Offset())
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()
	out := make([]service.ModelQualityJob, 0)
	for rows.Next() {
		j, err := scanQualityJob(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, j)
	}
	return out, total, rows.Err()
}

// SEERCAT-CUSTOM(model-quality) Use the database clock across workers and
// reconnects. A legacy running sample with no known start has no live timer.
const qualityElapsedMS = `CASE WHEN r.status='running' AND r.started_at IS NOT NULL THEN
	GREATEST(0, FLOOR(EXTRACT(EPOCH FROM (statement_timestamp()-r.started_at))*1000)::bigint)
	END`

// Freeze only a running sample with no measured duration. PostgreSQL reads
// the pre-transition values of status and started_at in the same UPDATE.
const qualityFrozenMS = `COALESCE(NULLIF(r.duration_ms,0), ` + qualityElapsedMS + `, 0)`
const qualityStoppedMetrics = `duration_ms=` + qualityFrozenMS + `,
	estimated_output_tokens=CASE WHEN r.output_tokens>0 THEN 0 ELSE r.estimated_output_tokens END`

// Only Detail reads the generated document. List and progress polling never
// fetch a potentially large or untrusted HTML payload.
const qualityResultColumns = `id,job_id,account_id,account_name,model,attempt,status,rating,error_message,
	upstream_model,response_model,duration_ms,ttft_ms,input_tokens,output_tokens,reasoning_tokens,estimated_output_tokens,
	html_complete,svg_count,animation_count,created_at,artwork_deleted,` + qualityElapsedMS

func scanQualityResult(row rowScanner) (service.ModelQualityResult, error) {
	var v service.ModelQualityResult
	err := row.Scan(&v.ID, &v.JobID, &v.AccountID, &v.AccountName, &v.Model, &v.Attempt, &v.Status, &v.Rating, &v.Error,
		&v.UpstreamModel, &v.ResponseModel, &v.DurationMS, &v.TTFTMS, &v.InputTokens, &v.OutputTokens, &v.ReasoningTokens,
		&v.EstimatedOutputTokens, &v.HTMLComplete, &v.SVGCount, &v.AnimationCount, &v.CreatedAt, &v.ArtworkDeleted, &v.ElapsedMS, &v.HTML)
	return v, err
}

func (r *modelQualityRepository) Results(ctx context.Context, jobID int64) ([]service.ModelQualityResult, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT "+qualityResultColumns+", '' FROM seercat_quality_results r WHERE job_id=$1 AND "+qualityVisibleResult+" ORDER BY id", jobID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []service.ModelQualityResult
	for rows.Next() {
		v, err := scanQualityResult(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, sql.ErrNoRows
	}
	return out, nil
}

func (r *modelQualityRepository) Detail(ctx context.Context, id int64) (*service.ModelQualityResult, error) {
	v, err := scanQualityResult(r.db.QueryRowContext(ctx, "SELECT "+qualityResultColumns+", html FROM seercat_quality_results r WHERE id=$1 AND "+qualityVisibleResult, id))
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// SEERCAT-CUSTOM(model-quality) Remove the content atomically, leaving the
// execution metrics intact. Rechecking the flag on Rate prevents a late review.
func (r *modelQualityRepository) DeleteArtwork(ctx context.Context, id int64) error {
	return r.db.QueryRowContext(ctx, `
		UPDATE seercat_quality_results r
		SET artwork_deleted=TRUE, timeline_hidden=TRUE, html='', rating='unrated',
		    html_complete=FALSE, svg_count=0, animation_count=0
		WHERE id=$1 AND status='completed' AND NOT artwork_deleted AND html ~ '[^[:space:]]'
		  AND `+qualityVisibleResult+` RETURNING id`, id).Scan(&id)
}

func (r *modelQualityRepository) Rate(ctx context.Context, id int64, rating string) error {
	return r.db.QueryRowContext(ctx, `
		UPDATE seercat_quality_results r SET rating=$2
		WHERE id=$1 AND status='completed' AND NOT artwork_deleted AND `+qualityVisibleResult+` RETURNING id`, id, rating).Scan(&id)
}

// Claim serializes only the database handoff, never the actual upstream request.
// An expired worker may already have incurred cost: fail unfinished items and
// move on to a new job rather than replaying any of them.
func (r *modelQualityRepository) Claim(ctx context.Context) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	var locked bool
	if err := tx.QueryRowContext(ctx, "SELECT pg_try_advisory_xact_lock(hashtext('seercat_quality_jobs'), hashtext('claim'))").Scan(&locked); err != nil || !locked {
		return 0, err
	}
	_, err = tx.ExecContext(ctx, `
		WITH stale AS (
			UPDATE seercat_quality_jobs SET status='failed'
			WHERE status='running' AND (heartbeat_at < NOW() - INTERVAL '2 minutes'
			    OR created_at <= `+qualityHistoryCutoff+`) RETURNING id
		)
		UPDATE seercat_quality_results r SET status='failed', error_message='interrupted', `+qualityStoppedMetrics+`
		WHERE job_id IN (SELECT id FROM stale) AND status IN ('queued','running')`)
	if err != nil {
		return 0, err
	}
	var id int64
	err = tx.QueryRowContext(ctx, `
		UPDATE seercat_quality_jobs SET status='running', heartbeat_at=NOW()
		WHERE status='queued'
		  AND id=(SELECT id FROM seercat_quality_jobs WHERE status='queued'
		          AND created_at > `+qualityHistoryCutoff+` ORDER BY id LIMIT 1)
		  AND NOT EXISTS (SELECT 1 FROM seercat_quality_jobs WHERE status='running')
		RETURNING id`).Scan(&id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

func (r *modelQualityRepository) Heartbeat(ctx context.Context, jobID int64) (bool, error) {
	result, err := r.db.ExecContext(ctx, `
		UPDATE seercat_quality_jobs SET heartbeat_at=NOW()
		WHERE id=$1 AND status='running' AND heartbeat_at >= NOW() - INTERVAL '2 minutes'
		  AND created_at > `+qualityHistoryCutoff, jobID)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

func (r *modelQualityRepository) Start(ctx context.Context, id int64) (bool, error) {
	result, err := r.db.ExecContext(ctx, `
		UPDATE seercat_quality_results r SET status='running', started_at=statement_timestamp()
		FROM seercat_quality_jobs j
		WHERE r.id=$1 AND r.status='queued' AND r.job_id=j.id
		  AND j.status='running' AND j.heartbeat_at >= NOW() - INTERVAL '2 minutes'
		  AND j.created_at > `+qualityHistoryCutoff, id)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

// SEERCAT-CUSTOM(model-quality) Never store partial text. Delayed progress
// cannot regress counters, revive a stopped job or overwrite its final usage.
func (r *modelQualityRepository) Progress(ctx context.Context, item *service.ModelQualityResult) error {
	if item == nil {
		return errors.New("missing quality result")
	}
	var id int64
	return r.db.QueryRowContext(ctx, `
		UPDATE seercat_quality_results r
		SET estimated_output_tokens=GREATEST(r.estimated_output_tokens,$2),
		    ttft_ms=GREATEST(r.ttft_ms,$3),
		    input_tokens=GREATEST(r.input_tokens,$4),
		    output_tokens=GREATEST(r.output_tokens,$5),
		    reasoning_tokens=GREATEST(r.reasoning_tokens,$6)
		FROM seercat_quality_jobs j
		WHERE r.id=$1 AND r.status='running' AND r.job_id=j.id
		  AND j.status='running' AND j.heartbeat_at >= NOW() - INTERVAL '2 minutes'
		  AND j.created_at > `+qualityHistoryCutoff+`
		RETURNING r.id`, item.ID, item.EstimatedOutputTokens, item.TTFTMS, item.InputTokens, item.OutputTokens, item.ReasoningTokens).Scan(&id)
}

func (r *modelQualityRepository) Save(ctx context.Context, item *service.ModelQualityResult) error {
	if item == nil || (item.Status != "completed" && item.Status != "failed" && item.Status != "skipped") {
		return errors.New("invalid terminal quality result status")
	}
	var id int64
	return r.db.QueryRowContext(ctx, `
		UPDATE seercat_quality_results r
		SET status=$2, error_message=$3, html=$4, upstream_model=$5, response_model=$6,
			duration_ms=CASE WHEN $2='failed' AND $7::bigint=0 THEN `+qualityFrozenMS+` ELSE $7 END,
			ttft_ms=$8, input_tokens=$9, output_tokens=$10, reasoning_tokens=$11,
			html_complete=$12, svg_count=$13, animation_count=$14, finished_at=statement_timestamp(),
			estimated_output_tokens=CASE WHEN $10::bigint>0 THEN 0
			    ELSE COALESCE(NULLIF($15::bigint,0),r.estimated_output_tokens) END
		FROM seercat_quality_jobs j
		WHERE r.id=$1 AND r.status='running' AND r.job_id=j.id
		  AND j.status='running' AND j.heartbeat_at >= NOW() - INTERVAL '2 minutes'
		  AND j.created_at > `+qualityHistoryCutoff+`
		RETURNING r.id`, item.ID, item.Status, item.Error, item.HTML, item.UpstreamModel, item.ResponseModel,
		item.DurationMS, item.TTFTMS, item.InputTokens, item.OutputTokens, item.ReasoningTokens,
		item.HTMLComplete, item.SVGCount, item.AnimationCount, item.EstimatedOutputTokens).Scan(&id)
}

func (r *modelQualityRepository) Cancel(ctx context.Context, jobID int64) error {
	return r.db.QueryRowContext(ctx, `
		WITH stopped AS (
			UPDATE seercat_quality_jobs SET status='cancelled'
			WHERE id=$1 AND status IN ('queued','running') AND created_at > `+qualityHistoryCutoff+` RETURNING id
		), pending AS (
			UPDATE seercat_quality_results r SET status='cancelled', `+qualityStoppedMetrics+`
			WHERE job_id IN (SELECT id FROM stopped) AND status IN ('queued','running')
		)
		SELECT id FROM stopped`, jobID).Scan(&jobID)
}

func (r *modelQualityRepository) Finish(ctx context.Context, jobID int64, status string) error {
	if status != "completed" && status != "failed" {
		return errors.New("invalid terminal quality job status")
	}
	return r.db.QueryRowContext(ctx, `
		WITH stopped AS (
			UPDATE seercat_quality_jobs SET status=$2
			WHERE id=$1 AND status='running' AND heartbeat_at >= NOW() - INTERVAL '2 minutes'
			  AND created_at > `+qualityHistoryCutoff+` RETURNING id
		), pending AS (
			UPDATE seercat_quality_results r SET status='failed', error_message='interrupted', `+qualityStoppedMetrics+`
			WHERE job_id IN (SELECT id FROM stopped) AND status IN ('queued','running')
		)
		SELECT id FROM stopped`, jobID, status).Scan(&jobID)
}

func (r *modelQualityRepository) Cleanup(ctx context.Context, before time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		DELETE FROM seercat_quality_jobs
		WHERE created_at <= LEAST($1,`+qualityHistoryCutoff+`)`, before)
	return err
}
