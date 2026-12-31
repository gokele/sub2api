//go:build integration

// SEERCAT-CUSTOM(model-quality) — deleting an artwork retains only run history.
package repository

import (
	"database/sql"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestModelQualityDeleteArtwork(t *testing.T) {
	ctx := t.Context()
	repo := NewModelQualityRepository(integrationDB)
	group := qualityTestRow(t, "group", "delete-test", 1, true)
	account := qualityTestRow(t, "account", "delete-account", 1, true)
	hour := time.Now().UTC().Truncate(time.Hour).Add(-time.Hour)
	const html = "<html><svg><circle><animate/></circle></svg></html>"
	id := qualityTestSample(t, group.TargetID, account.TargetID, "completed", html, hour)
	_, err := integrationDB.Exec(`UPDATE seercat_quality_results SET duration_ms=761,ttft_ms=83,
		input_tokens=11,output_tokens=72,reasoning_tokens=31,html_complete=TRUE,svg_count=3,animation_count=1
		WHERE id=$1`, id)
	require.NoError(t, err)
	require.NoError(t, repo.Rate(ctx, id, "excellent"))
	before, err := repo.Detail(ctx, id)
	require.NoError(t, err)
	require.False(t, before.ArtworkDeleted)
	for _, row := range []*service.QualityDisplayRow{group, account} {
		preview, err := repo.TimelinePreview(ctx, service.QualityTimelineScope{Kind: row.Kind}, row.ID, hour.Unix(), 0)
		require.NoError(t, err)
		require.Equal(t, html, preview.HTML)
	}
	require.NoError(t, repo.DeleteArtwork(ctx, id))
	require.ErrorIs(t, repo.DeleteArtwork(ctx, id), sql.ErrNoRows)
	require.ErrorIs(t, repo.Rate(ctx, id, "suspect"), sql.ErrNoRows)
	require.ErrorIs(t, repo.Save(ctx, before), sql.ErrNoRows)
	// A fresh read, including a list reload, shows a tombstone and the same metrics.
	fresh := NewModelQualityRepository(integrationDB)
	after, err := fresh.Detail(ctx, id)
	require.NoError(t, err)
	before.HTML, before.Rating, before.ArtworkDeleted = "", "unrated", true
	before.HTMLComplete, before.SVGCount, before.AnimationCount = false, 0, 0
	require.Equal(t, before, after)
	list, err := fresh.Results(ctx, after.JobID)
	require.NoError(t, err)
	require.Equal(t, []service.ModelQualityResult{*after}, list)
	var removed bool
	require.NoError(t, integrationDB.QueryRow(`SELECT timeline_hidden AND html='' AND rating='unrated'
		FROM seercat_quality_results WHERE id=$1`, id).Scan(&removed))
	require.True(t, removed)
	for _, row := range []*service.QualityDisplayRow{group, account} {
		_, err := fresh.TimelinePreview(ctx, service.QualityTimelineScope{Kind: row.Kind}, row.ID, hour.Unix(), 0)
		require.ErrorIs(t, err, sql.ErrNoRows)
	}

	// Timeline-only hiding preserves the artwork until explicit deletion.
	hidden := qualityTestSample(t, group.TargetID, account.TargetID, "completed", html, hour)
	require.NoError(t, repo.HideArtwork(ctx, hidden))
	v, err := repo.Detail(ctx, hidden)
	require.NoError(t, err)
	require.False(t, v.ArtworkDeleted)
	require.Equal(t, html, v.HTML)
	require.NoError(t, repo.DeleteArtwork(ctx, hidden))
}

func TestModelQualityDeleteArtworkGuards(t *testing.T) {
	ctx := t.Context()
	repo := NewModelQualityRepository(integrationDB)
	_, items := startQualityTimerTest(t, repo)
	for _, item := range items {
		require.ErrorIs(t, repo.DeleteArtwork(ctx, item.ID), sql.ErrNoRows)
	}
	for _, sample := range []struct{ status, html string }{
		{"completed", ""}, {"completed", "  \n\t"}, {"failed", "<svg/>"},
		{"cancelled", "<svg/>"}, {"running", "<svg/>"},
	} {
		id := qualityTestSample(t, 0, 1, sample.status, sample.html, time.Now())
		require.ErrorIs(t, repo.DeleteArtwork(ctx, id), sql.ErrNoRows)
		item, err := repo.Detail(ctx, id)
		require.NoError(t, err)
		require.False(t, item.ArtworkDeleted)
		require.Equal(t, sample.html, item.HTML)
	}
	expired := qualityTestSample(t, 0, 1, "completed", "<svg/>", time.Now())
	_, err := integrationDB.Exec(`UPDATE seercat_quality_jobs SET created_at=NOW()-INTERVAL '168 hours'
		WHERE id=(SELECT job_id FROM seercat_quality_results WHERE id=$1)`, expired)
	require.NoError(t, err)
	require.ErrorIs(t, repo.DeleteArtwork(ctx, expired), sql.ErrNoRows)
}
