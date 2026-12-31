-- SEERCAT-CUSTOM(model-quality) 2026-12-31. Independent admin probes, never usage or customer billing.
CREATE TABLE IF NOT EXISTS seercat_quality_jobs (
    id BIGSERIAL PRIMARY KEY,
    group_id BIGINT NOT NULL DEFAULT 0,
    creator_id BIGINT NOT NULL,
    model TEXT NOT NULL,
    effort TEXT NOT NULL DEFAULT '',
    prompt TEXT NOT NULL,
    repeats INTEGER NOT NULL DEFAULT 1 CHECK (repeats BETWEEN 1 AND 3),
    concurrency INTEGER NOT NULL DEFAULT 3 CHECK (concurrency BETWEEN 1 AND 5),
    status TEXT NOT NULL DEFAULT 'queued' CHECK (status IN ('queued','running','completed','failed','cancelled')),
    heartbeat_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- A restart or rolling upgrade may briefly leave more than one worker alive.
CREATE UNIQUE INDEX IF NOT EXISTS seercat_quality_single_running
    ON seercat_quality_jobs (status) WHERE status = 'running';
CREATE INDEX IF NOT EXISTS seercat_quality_queue
    ON seercat_quality_jobs (id) WHERE status = 'queued';
CREATE INDEX IF NOT EXISTS seercat_quality_expiry
    ON seercat_quality_jobs (created_at);

-- Keep account and model snapshots even if the account is later renamed or deleted.
CREATE TABLE IF NOT EXISTS seercat_quality_results (
    id BIGSERIAL PRIMARY KEY,
    job_id BIGINT NOT NULL REFERENCES seercat_quality_jobs(id) ON DELETE CASCADE,
    account_id BIGINT NOT NULL,
    account_name TEXT NOT NULL,
    model TEXT NOT NULL,
    attempt INTEGER NOT NULL DEFAULT 1 CHECK (attempt BETWEEN 1 AND 3),
    status TEXT NOT NULL DEFAULT 'queued' CHECK (status IN ('queued','running','completed','failed','cancelled','skipped')),
    rating TEXT NOT NULL DEFAULT 'unrated' CHECK (rating IN ('unrated','excellent','normal','suspect')),
    error_message TEXT NOT NULL DEFAULT '',
    html TEXT NOT NULL DEFAULT '',
    html_complete BOOLEAN NOT NULL DEFAULT FALSE,
    svg_count INTEGER NOT NULL DEFAULT 0,
    animation_count INTEGER NOT NULL DEFAULT 0,
    upstream_model TEXT NOT NULL DEFAULT '',
    response_model TEXT NOT NULL DEFAULT '',
    duration_ms BIGINT NOT NULL DEFAULT 0,
    ttft_ms BIGINT NOT NULL DEFAULT 0,
    input_tokens BIGINT NOT NULL DEFAULT 0,
    output_tokens BIGINT NOT NULL DEFAULT 0,
    reasoning_tokens BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMPTZ,
    timeline_hidden BOOLEAN NOT NULL DEFAULT FALSE,
    UNIQUE (job_id, account_id, attempt)
);

CREATE INDEX IF NOT EXISTS seercat_quality_latest_by_model
    ON seercat_quality_results (account_id, model, created_at DESC, id DESC)
    WHERE status IN ('completed','failed');
CREATE INDEX IF NOT EXISTS seercat_quality_latest_by_account
    ON seercat_quality_results (account_id, created_at DESC, id DESC)
    WHERE status IN ('completed','failed');
CREATE INDEX IF NOT EXISTS seercat_quality_timeline
    ON seercat_quality_results (finished_at, id) INCLUDE (job_id, created_at)
    WHERE status = 'completed' AND html <> '' AND finished_at IS NOT NULL AND NOT timeline_hidden;

-- Display names are explicit. Do not publish group or account names by default.
CREATE TABLE IF NOT EXISTS seercat_quality_rows (
    id BIGSERIAL PRIMARY KEY,
    kind TEXT NOT NULL CHECK (kind IN ('group', 'account')),
    target_id BIGINT NOT NULL CHECK (target_id > 0),
    display_name TEXT NOT NULL,
    sort_order INTEGER NOT NULL DEFAULT 0,
    visible BOOLEAN NOT NULL DEFAULT FALSE,
    UNIQUE (kind, target_id)
);
CREATE INDEX IF NOT EXISTS seercat_quality_rows_visible
    ON seercat_quality_rows (kind, sort_order, id) WHERE visible;

CREATE TABLE IF NOT EXISTS seercat_quality_settings (
    id SMALLINT PRIMARY KEY CHECK (id = 1),
    enabled BOOLEAN NOT NULL DEFAULT FALSE
);
INSERT INTO seercat_quality_settings (id) VALUES (1) ON CONFLICT (id) DO NOTHING;

-- SEERCAT-CUSTOM(model-quality) — scheduled runs share the regular queue.
-- Removing or disabling a schedule must not cancel an existing job.
CREATE TABLE IF NOT EXISTS seercat_quality_schedules (
    id BIGSERIAL PRIMARY KEY,
    creator_id BIGINT NOT NULL,
    name TEXT NOT NULL,
    timezone TEXT NOT NULL,
    cron TEXT NOT NULL DEFAULT '',
    run_at TIMESTAMPTZ,
    next_run_at TIMESTAMPTZ,
    last_run_at TIMESTAMPTZ,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    last_job_id BIGINT REFERENCES seercat_quality_jobs(id) ON DELETE SET NULL,
    last_status TEXT NOT NULL DEFAULT '',
    revision BIGINT NOT NULL DEFAULT 1 CHECK (revision > 0),
    input JSONB NOT NULL CHECK (jsonb_typeof(input) = 'object' AND NOT (input ? 'plan_token')),
    CHECK (NOT enabled OR next_run_at IS NOT NULL)
);
CREATE INDEX IF NOT EXISTS seercat_quality_schedules_due
    ON seercat_quality_schedules (next_run_at, id) WHERE enabled;
CREATE INDEX IF NOT EXISTS seercat_quality_schedules_last_job
    ON seercat_quality_schedules (last_job_id) WHERE last_job_id IS NOT NULL;
