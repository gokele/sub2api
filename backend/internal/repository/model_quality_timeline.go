// SEERCAT-CUSTOM(model-quality) — scoped timeline by actual completion time.
package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

// Pick only fixed SQL fragments. A group row represents explicit group jobs,
// never inferred account memberships. A user can never request account rows.
func qualityTimelineSource(scope service.QualityTimelineScope) (visible, match string, ok bool) {
	const base = `WITH allowed AS (
		SELECT d.id,d.target_id,d.display_name,d.sort_order FROM seercat_quality_rows d `
	const guard = `
		  AND d.visible AND e.deleted_at IS NULL
		  AND (NOT $3::boolean OR (
		      d.kind='group' AND d.target_id=ANY($4::bigint[])
		      AND EXISTS (SELECT 1 FROM seercat_quality_settings WHERE id=1 AND enabled)
		  ))
	)`
	if scope.User && (scope.Kind != "group" || len(scope.AllowedGroupIDs) == 0) {
		return "", "", false
	}
	switch scope.Kind {
	case "group":
		return base + "JOIN groups e ON e.id=d.target_id WHERE d.kind='group'" + guard, "p.target_id=j.group_id", true
	case "account":
		return base + "JOIN accounts e ON e.id=d.target_id WHERE d.kind='account'" + guard, "p.target_id=r.account_id", true
	default:
		return "", "", false
	}
}

// Counts and previews share eligibility. Expiration still starts at job
// creation, even though the hour on the timeline is the completion time.
const qualityTimelineFilter = `
	WHERE r.status='completed' AND r.html<>'' AND r.finished_at IS NOT NULL AND NOT r.timeline_hidden
	  AND r.finished_at >= $1::timestamptz AND r.finished_at < $2::timestamptz
	  AND r.finished_at > ` + qualityHistoryCutoff + `
	  AND r.created_at > ` + qualityHistoryCutoff + `
	  AND j.created_at > ` + qualityHistoryCutoff

// SEERCAT-CUSTOM(model-quality) Return each slot start and an exclusive end.
// Daily windows include the anchor day. Hourly windows end at the anchor.
func qualityTimelineBounds(scope service.QualityTimelineScope, before int64) []time.Time {
	anchor := time.Unix(before, 0).UTC()
	if scope.DayLocation != nil {
		bounds := make([]time.Time, 8)
		for i := range bounds {
			bounds[i] = scope.DayStart(anchor, i-6).UTC()
		}
		return bounds
	}
	hours := 4
	if scope.ActiveHours {
		// A rolling seven-day window can intersect two partial hours.
		hours = 7*24 + 1
	}
	bounds := make([]time.Time, hours+1)
	for i := range bounds {
		bounds[i] = anchor.Add(time.Duration(i-hours) * time.Hour)
	}
	return bounds
}

func (r *modelQualityRepository) Timeline(ctx context.Context, scope service.QualityTimelineScope, before int64, page int) ([]service.QualityTimelineRow, int, error) {
	out := make([]service.QualityTimelineRow, 0, 4)
	visible, match, ok := qualityTimelineSource(scope)
	if !ok {
		return out, 0, nil
	}
	// Page visible rows first so rows with no samples remain in place.
	// Explicit boundaries avoid assuming that every local day is 24 hours.
	query := visible + `, page AS (
		SELECT * FROM allowed ORDER BY sort_order,id LIMIT 4 OFFSET $5
	), slots AS (
		SELECT p.id,
		       width_bucket(r.finished_at, $6::timestamptz[])-1 AS bucket,
		       COUNT(*) AS samples
		FROM seercat_quality_results r
		JOIN seercat_quality_jobs j ON j.id=r.job_id
		JOIN page p ON ` + match + qualityTimelineFilter + `
		GROUP BY p.id, bucket
	)
	SELECT totals.n, COALESCE(p.id,0), COALESCE(p.display_name,''), COALESCE(s.bucket,0), COALESCE(s.samples,0)
	FROM (SELECT COUNT(*) AS n FROM allowed) totals
	LEFT JOIN page p ON TRUE
	LEFT JOIN slots s ON s.id=p.id
	ORDER BY p.sort_order,p.id,s.bucket`
	bounds := qualityTimelineBounds(scope, before)
	rows, err := r.db.QueryContext(ctx, query, bounds[0], bounds[len(bounds)-1], scope.User,
		pq.Array(scope.AllowedGroupIDs), 4*(max(1, page)-1), pq.Array(bounds))
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()
	var total int
	for rows.Next() {
		var id, bucket int64
		var name string
		var count int
		if err := rows.Scan(&total, &id, &name, &bucket, &count); err != nil {
			return nil, 0, err
		}
		if id == 0 {
			continue
		}
		if len(out) == 0 || out[len(out)-1].RowID != id {
			out = append(out, service.QualityTimelineRow{RowID: id, DisplayName: name, Slots: make([]service.QualityTimelineSlot, 0, len(bounds)-1)})
		}
		if count > 0 {
			row := &out[len(out)-1]
			row.Slots = append(row.Slots, service.QualityTimelineSlot{Hour: bounds[bucket].Unix(), Count: count})
		}
	}
	return out, total, rows.Err()
}

func (r *modelQualityRepository) TimelinePreview(ctx context.Context, scope service.QualityTimelineScope, rowID, hour int64, index int) (*service.QualityTimelinePreview, error) {
	visible, match, ok := qualityTimelineSource(scope)
	if !ok || rowID <= 0 || index < 0 {
		return nil, sql.ErrNoRows
	}
	start := time.Unix(hour, 0).UTC()
	end := start.Add(time.Hour)
	order := "r.finished_at,r.id"
	if scope.DayLocation != nil {
		end = scope.DayStart(start, 1).UTC()
		order = "r.finished_at DESC,r.id DESC"
	}
	query := visible + `
		SELECT CASE WHEN $3 THEN 0 ELSE r.id END,r.html,r.finished_at
		FROM seercat_quality_results r
		JOIN seercat_quality_jobs j ON j.id=r.job_id
		JOIN allowed p ON ` + match + qualityTimelineFilter + `
		  AND p.id=$5 ORDER BY ` + order + ` LIMIT 1 OFFSET $6`
	var result service.QualityTimelinePreview
	err := r.db.QueryRowContext(ctx, query, start, end, scope.User, pq.Array(scope.AllowedGroupIDs), rowID, index).
		Scan(&result.ResultID, &result.HTML, &result.Time)
	if err != nil {
		return nil, err
	}
	return &result, nil
}
