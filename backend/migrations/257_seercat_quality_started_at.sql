-- SEERCAT-CUSTOM(model-quality) 2026-12-31. The queue timestamp cannot tell
-- when an existing sample started. Only future Start transitions set this.
ALTER TABLE seercat_quality_results
    ADD COLUMN IF NOT EXISTS started_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS estimated_output_tokens BIGINT NOT NULL DEFAULT 0,
    -- Distinguish explicitly deleted artwork from an empty or hidden result.
    ADD COLUMN IF NOT EXISTS artwork_deleted BOOLEAN NOT NULL DEFAULT FALSE;
