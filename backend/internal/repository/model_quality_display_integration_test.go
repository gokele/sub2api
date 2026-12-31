//go:build integration

// SEERCAT-CUSTOM(model-quality) — isolated PostgreSQL tests for display management.
package repository

import (
	"context"
	"database/sql"
	"net/http"
	"testing"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestModelQualityDisplayRows(t *testing.T) {
	ctx := t.Context()
	repo := &modelQualityRepository{db: integrationDB}
	group := mustCreateGroup(t, testEntClient(t), &service.Group{Name: "quality-private-group"})
	t.Cleanup(func() {
		_, err := integrationDB.Exec("DELETE FROM groups WHERE id=$1", group.ID)
		require.NoError(t, err)
	})
	account := mustCreateAccount(t, testEntClient(t), &service.Account{Name: "quality-private-account"})
	t.Cleanup(func() {
		_, err := integrationDB.Exec("DELETE FROM accounts WHERE id=$1", account.ID)
		require.NoError(t, err)
	})
	t.Cleanup(func() {
		_, err := integrationDB.Exec(`DELETE FROM seercat_quality_rows
			WHERE (kind='group' AND target_id=$1) OR (kind='account' AND target_id=$2)`, group.ID, account.ID)
		require.NoError(t, err)
	})

	g := service.QualityDisplayRow{Kind: "group", TargetID: group.ID, DisplayName: "Public group", SortOrder: 2}
	a := service.QualityDisplayRow{Kind: "account", TargetID: account.ID, DisplayName: "O'Brien's sample", SortOrder: 1, Visible: true}
	saved, err := repo.SaveDisplayRow(ctx, g)
	require.NoError(t, err)
	require.Positive(t, saved.ID)
	require.False(t, saved.Visible)
	_, err = repo.SaveDisplayRow(ctx, g)
	require.Equal(t, http.StatusConflict, infraerrors.Code(err))
	g.ID = saved.ID
	saved, err = repo.SaveDisplayRow(ctx, a)
	require.NoError(t, err)
	a.ID = saved.ID
	require.Greater(t, a.ID, g.ID)
	conflict := g
	conflict.ID = a.ID
	_, err = repo.SaveDisplayRow(ctx, conflict)
	require.Equal(t, http.StatusConflict, infraerrors.Code(err))

	// Include hidden rows in admin configuration, sort by order and break ties by row ID.
	check := func(want ...service.QualityDisplayRow) {
		t.Helper()
		rows, err := repo.DisplayRows(ctx)
		require.NoError(t, err)
		var got []service.QualityDisplayRow
		for _, row := range rows {
			if row.ID == a.ID || row.ID == g.ID {
				got = append(got, row)
			}
		}
		require.Equal(t, want, got)
	}
	check(a, g)
	g.SortOrder, g.DisplayName, g.Visible = 1, "Renamed", true
	saved, err = repo.SaveDisplayRow(ctx, g)
	require.NoError(t, err)
	require.Equal(t, g, *saved)
	check(g, a)

	_, err = integrationDB.Exec("UPDATE groups SET deleted_at=NOW() WHERE id=$1", group.ID)
	require.NoError(t, err)
	_, err = integrationDB.Exec("UPDATE accounts SET deleted_at=NOW() WHERE id=$1", account.ID)
	require.NoError(t, err)
	for _, row := range []service.QualityDisplayRow{g, a} {
		_, err := repo.SaveDisplayRow(ctx, row)
		require.ErrorIs(t, err, sql.ErrNoRows)
		require.NoError(t, repo.DeleteDisplayRow(ctx, row.ID))
		require.ErrorIs(t, repo.DeleteDisplayRow(ctx, row.ID), sql.ErrNoRows)
		row.ID = 0
		_, err = repo.SaveDisplayRow(ctx, row)
		require.ErrorIs(t, err, sql.ErrNoRows)
	}
	check()
}

func TestModelQualityDisplaySetting(t *testing.T) {
	ctx := t.Context()
	repo := &modelQualityRepository{db: integrationDB}
	var original bool
	err := integrationDB.QueryRow("DELETE FROM seercat_quality_settings WHERE id=1 RETURNING enabled").Scan(&original)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, repo.SetTimelineEnabled(context.Background(), original)) })
	enabled, err := repo.TimelineEnabled(ctx)
	require.NoError(t, err)
	require.False(t, enabled)
	for _, want := range []bool{true, true, false} {
		require.NoError(t, repo.SetTimelineEnabled(ctx, want))
		enabled, err = repo.TimelineEnabled(ctx)
		require.NoError(t, err)
		require.Equal(t, want, enabled)
	}
}

func TestModelQualityDisplayHideArtwork(t *testing.T) {
	ctx := t.Context()
	repo := &modelQualityRepository{db: integrationDB}
	job := createQualityTestJob(t, repo)
	items, err := repo.Results(ctx, job.ID)
	require.NoError(t, err)
	require.Len(t, items, 3)
	id := items[0].ID
	require.ErrorIs(t, repo.HideArtwork(ctx, id), sql.ErrNoRows)
	require.ErrorIs(t, repo.HideArtwork(ctx, items[2].ID), sql.ErrNoRows)
	_, err = integrationDB.Exec(`UPDATE seercat_quality_results
		SET status='completed',rating='normal',html='<svg/>',finished_at=NOW() WHERE id=$1`, id)
	require.NoError(t, err)
	before, err := repo.Detail(ctx, id)
	require.NoError(t, err)
	require.NoError(t, repo.HideArtwork(ctx, id))
	require.NoError(t, repo.HideArtwork(ctx, id))
	var hidden int
	require.NoError(t, integrationDB.QueryRow("SELECT COUNT(*) FROM seercat_quality_results WHERE job_id=$1 AND timeline_hidden", job.ID).Scan(&hidden))
	require.Equal(t, 1, hidden)
	after, err := repo.Detail(ctx, id)
	require.NoError(t, err)
	require.Equal(t, before.HTML, after.HTML)
	require.Equal(t, before.Rating, after.Rating)
	require.Equal(t, before.Status, after.Status)
	_, err = integrationDB.Exec("UPDATE seercat_quality_jobs SET created_at=NOW()-INTERVAL '8 days' WHERE id=$1", job.ID)
	require.NoError(t, err)
	require.ErrorIs(t, repo.HideArtwork(ctx, id), sql.ErrNoRows)
}
