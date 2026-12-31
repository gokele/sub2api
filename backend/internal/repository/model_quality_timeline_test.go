//go:build unit

// SEERCAT-CUSTOM(model-quality) — day and hour boundaries are local to the browser.
package repository

import (
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestModelQualityTimelineCalendarBounds(t *testing.T) {
	for _, tc := range []struct {
		zone, start string
		length      time.Duration
	}{
		{"America/New_York", "2025-03-09T00:00:00-05:00", 23 * time.Hour},
		{"America/New_York", "2025-11-02T00:00:00-04:00", 25 * time.Hour},
		{"Australia/Lord_Howe", "2025-10-05T00:00:00+10:30", 23*time.Hour + 30*time.Minute},
		{"America/Santiago", "2024-09-08T01:00:00-03:00", 23 * time.Hour},
		{"America/Havana", "2024-11-03T00:00:00-04:00", 25 * time.Hour},
		{"Asia/Kathmandu", "2025-01-01T00:00:00+05:45", 24 * time.Hour},
	} {
		t.Run(tc.zone+"/"+tc.start[:10], func(t *testing.T) {
			loc, err := time.LoadLocation(tc.zone)
			require.NoError(t, err)
			start, err := time.Parse(time.RFC3339, tc.start)
			require.NoError(t, err)
			scope := service.QualityTimelineScope{DayLocation: loc}
			bounds := qualityTimelineBounds(scope, start.Unix())
			require.Len(t, bounds, 8)
			require.True(t, start.Equal(bounds[6]))
			require.Equal(t, tc.length, bounds[7].Sub(bounds[6]))
			// The same local date must have the same boundaries when it
			// appears in the middle of the seven-day range.
			later := qualityTimelineBounds(scope, bounds[7].Unix())
			require.Equal(t, bounds[1:], later[:7])
			require.Equal(t, bounds[7].Unix(), scope.DayStart(start, 1).Unix())
		})
	}
}
