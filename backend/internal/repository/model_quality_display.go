// SEERCAT-CUSTOM(model-quality) — admin curation, separate from test history.
package repository

import (
	"context"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

const qualityDisplayColumns = "id, kind, target_id, display_name, sort_order, visible"

func scanQualityDisplayRow(src rowScanner) (service.QualityDisplayRow, error) {
	var row service.QualityDisplayRow
	err := src.Scan(&row.ID, &row.Kind, &row.TargetID, &row.DisplayName, &row.SortOrder, &row.Visible)
	return row, err
}

// Return all configured rows so administrators can remove hidden or orphaned
// entries. Public timeline queries independently check visibility and deletion.
func (r *modelQualityRepository) DisplayRows(ctx context.Context) ([]service.QualityDisplayRow, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT "+qualityDisplayColumns+" FROM seercat_quality_rows ORDER BY sort_order, id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]service.QualityDisplayRow, 0)
	for rows.Next() {
		row, err := scanQualityDisplayRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// Validate and lock the target in the write statement so a concurrent soft
// delete cannot slip between the existence check and the save.
const qualityDisplayTargetExists = `
	(($1::text = 'group' AND EXISTS (
		SELECT 1 FROM groups WHERE id=$2 AND deleted_at IS NULL FOR SHARE
	)) OR ($1::text = 'account' AND EXISTS (
		SELECT 1 FROM accounts WHERE id=$2 AND deleted_at IS NULL FOR SHARE
	)))`

func (r *modelQualityRepository) SaveDisplayRow(ctx context.Context, row service.QualityDisplayRow) (*service.QualityDisplayRow, error) {
	args := []any{row.Kind, row.TargetID, row.DisplayName, row.SortOrder, row.Visible}
	query := `INSERT INTO seercat_quality_rows (kind, target_id, display_name, sort_order, visible)
		SELECT $1, $2, $3, $4, $5 WHERE ` + qualityDisplayTargetExists
	if row.ID != 0 {
		query = `UPDATE seercat_quality_rows
			SET kind=$1, target_id=$2, display_name=$3, sort_order=$4, visible=$5
			WHERE id=$6 AND ` + qualityDisplayTargetExists
		args = append(args, row.ID)
	}
	saved, err := scanQualityDisplayRow(r.db.QueryRowContext(ctx, query+" RETURNING "+qualityDisplayColumns, args...))
	if isUniqueConstraintViolation(err) {
		return nil, infraerrors.Conflict("QUALITY_ROW_EXISTS", "This group or account already has a display row")
	}
	if err != nil {
		return nil, err
	}
	return &saved, nil
}

func (r *modelQualityRepository) DeleteDisplayRow(ctx context.Context, id int64) error {
	return r.db.QueryRowContext(ctx, "DELETE FROM seercat_quality_rows WHERE id=$1 RETURNING id", id).Scan(&id)
}

func (r *modelQualityRepository) HideArtwork(ctx context.Context, id int64) error {
	return r.db.QueryRowContext(ctx, `
		UPDATE seercat_quality_results r SET timeline_hidden=TRUE
		WHERE id=$1 AND status='completed' AND `+qualityVisibleResult+` RETURNING id`, id).Scan(&id)
}

func (r *modelQualityRepository) TimelineEnabled(ctx context.Context) (bool, error) {
	var enabled bool
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE((SELECT enabled FROM seercat_quality_settings WHERE id=1), FALSE)`).Scan(&enabled)
	return enabled, err
}

func (r *modelQualityRepository) SetTimelineEnabled(ctx context.Context, enabled bool) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO seercat_quality_settings (id, enabled) VALUES (1,$1)
		ON CONFLICT (id) DO UPDATE SET enabled=EXCLUDED.enabled`, enabled)
	return err
}
