// SEERCAT-CUSTOM(model-quality) — manually curated, private by default.
package service

import (
	"context"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// SEERCAT-CUSTOM(model-quality) Local calendar dates can start at 01:00
// or have two midnights. Match the browser's first instant of the date.
func (scope QualityTimelineScope) DayStart(anchor time.Time, offset int) time.Time {
	y, m, d := anchor.In(scope.DayLocation).Date()
	date := time.Date(y, m, d+offset, 12, 0, 0, 0, scope.DayLocation)
	start := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, scope.DayLocation)
	if start.Day() != date.Day() {
		// A missing midnight may normalize to the previous evening.
		_, next := start.ZoneBounds()
		return next
	}
	if prev := start.Add(-time.Second); prev.Day() == start.Day() {
		// The clock moved backwards into a second occurrence of midnight.
		_, before := prev.Zone()
		_, after := start.Zone()
		return start.Add(time.Duration(after-before) * time.Second)
	}
	return start
}

func (s *ModelQualityService) DisplayRows(ctx context.Context) ([]QualityDisplayRow, error) {
	return s.repo.DisplayRows(ctx)
}
func (s *ModelQualityService) SaveDisplayRow(ctx context.Context, row QualityDisplayRow) (*QualityDisplayRow, error) {
	row.DisplayName = strings.TrimSpace(row.DisplayName)
	if row.ID < 0 || row.TargetID < 1 || (row.Kind != "account" && row.Kind != "group") || row.SortOrder < 0 || row.SortOrder > 999999 ||
		row.DisplayName == "" || utf8.RuneCountInString(row.DisplayName) > 80 || strings.IndexFunc(row.DisplayName, unicode.IsControl) >= 0 {
		return nil, infraerrors.BadRequest("INVALID_QUALITY_ROW", "Invalid display row")
	}
	return s.repo.SaveDisplayRow(ctx, row)
}
func (s *ModelQualityService) DeleteDisplayRow(ctx context.Context, id int64) error {
	return s.repo.DeleteDisplayRow(ctx, id)
}
func (s *ModelQualityService) HideArtwork(ctx context.Context, id int64) error {
	return s.repo.HideArtwork(ctx, id)
}
func (s *ModelQualityService) TimelineEnabled(ctx context.Context) (bool, error) {
	return s.repo.TimelineEnabled(ctx)
}
func (s *ModelQualityService) SetTimelineEnabled(ctx context.Context, enabled bool) error {
	return s.repo.SetTimelineEnabled(ctx, enabled)
}
func (s *ModelQualityService) Timeline(ctx context.Context, scope QualityTimelineScope, before int64, page int) ([]QualityTimelineRow, int, error) {
	return s.repo.Timeline(ctx, scope, before, page)
}
func (s *ModelQualityService) TimelinePreview(ctx context.Context, scope QualityTimelineScope, rowID, hour int64, index int) (*QualityTimelinePreview, error) {
	result, err := s.repo.TimelinePreview(ctx, scope, rowID, hour, index)
	if err != nil {
		return nil, err
	}
	// SEERCAT-CUSTOM(model-quality) Original playback is opt-in for the
	// sandboxed viewer. Older clients keep the script-free SVG projection.
	out := &QualityTimelinePreview{Time: result.Time}
	if scope.OriginalHTML {
		out.HTML = result.HTML
	} else {
		out.HTML = sanitizeQualityAnimation(result.HTML)
	}
	if !scope.User {
		out.ResultID = result.ResultID
	}
	return out, nil
}
