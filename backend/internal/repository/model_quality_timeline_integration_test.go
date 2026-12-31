//go:build integration

// SEERCAT-CUSTOM(model-quality) — timeline access, display order and time boundaries.
package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func qualityTestRow(t *testing.T, kind, alias string, order int, visible bool) *service.QualityDisplayRow {
	t.Helper()
	repo := NewModelQualityRepository(integrationDB)
	d := service.QualityDisplayRow{Kind: kind, DisplayName: alias, SortOrder: order, Visible: visible}
	if kind == "group" {
		d.TargetID = mustCreateGroup(t, testEntClient(t), &service.Group{Name: "internal-" + alias}).ID
		t.Cleanup(func() {
			_, err := integrationDB.Exec("DELETE FROM groups WHERE id=$1", d.TargetID)
			require.NoError(t, err)
		})
	} else {
		d.TargetID = mustCreateAccount(t, testEntClient(t), &service.Account{Name: "private-" + alias}).ID
		t.Cleanup(func() {
			_, err := integrationDB.Exec("DELETE FROM accounts WHERE id=$1", d.TargetID)
			require.NoError(t, err)
		})
	}
	row, err := repo.SaveDisplayRow(t.Context(), d)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, repo.DeleteDisplayRow(context.Background(), row.ID)) })
	return row
}

func qualityTestSample(t *testing.T, group, account int64, status, html string, finish time.Time) int64 {
	t.Helper()
	var resultID, jobID int64
	err := integrationDB.QueryRow(`WITH j AS (
		INSERT INTO seercat_quality_jobs(group_id,creator_id,model,prompt,status,created_at)
		VALUES ($1,1,'private-model','prompt','completed',NOW()-INTERVAL '1 day') RETURNING id
	)
	INSERT INTO seercat_quality_results(job_id,account_id,account_name,model,status,html,finished_at,created_at)
	SELECT j.id,$2,'private-account','private-model',$3,$4,$5,NOW()-INTERVAL '1 day' FROM j
	RETURNING id,job_id`, group, account, status, html, sql.NullTime{Time: finish, Valid: !finish.IsZero()}).Scan(&resultID, &jobID)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := integrationDB.Exec("DELETE FROM seercat_quality_jobs WHERE id=$1", jobID)
		require.NoError(t, err)
	})
	return resultID
}

func TestModelQualityTimelineBuckets(t *testing.T) {
	ctx := t.Context()
	repo := NewModelQualityRepository(integrationDB)
	group := qualityTestRow(t, "group", "group-alias", 1, true)
	account := qualityTestRow(t, "account", "account-alias", 0, true)
	g, a := group.TargetID, account.TargetID
	gs, as := service.QualityTimelineScope{Kind: "group"}, service.QualityTimelineScope{Kind: "account"}
	// Deliberately offset the local hour boundary from UTC by 45 minutes.
	end := time.Now().UTC().Truncate(time.Hour).Add(-15 * time.Minute)
	start := end.Add(-4 * time.Hour)
	add := func(name string, stamp time.Time) int64 {
		return qualityTestSample(t, g, a, "completed", name, stamp)
	}
	last := add("last", start.Add(time.Hour-time.Microsecond))
	first := add("first", start)
	tie := add("tie", start)
	add("next", start.Add(time.Hour))
	add("final", end.Add(-time.Microsecond))
	add("outside-left", start.Add(-time.Microsecond))
	add("outside-right", end)
	add("missing", time.Time{})
	add("", start)
	qualityTestSample(t, g, a, "failed", "failed", start)
	single := qualityTestSample(t, 0, a, "completed", "single", start.Add(2*time.Hour))
	old := add("expired", start)
	_, err := integrationDB.Exec(`UPDATE seercat_quality_jobs SET created_at=NOW()-INTERVAL '168 hours'
		WHERE id=(SELECT job_id FROM seercat_quality_results WHERE id=$1)`, old)
	require.NoError(t, err)
	list, n, err := repo.Timeline(ctx, gs, end.Unix(), 1)
	require.NoError(t, err)
	require.Equal(t, 1, n)
	require.Equal(t, []service.QualityTimelineRow{{RowID: group.ID, DisplayName: group.DisplayName, Slots: []service.QualityTimelineSlot{
		{Hour: start.Unix(), Count: 3}, {Hour: start.Unix() + 3600, Count: 1}, {Hour: start.Unix() + 10800, Count: 1},
	}}}, list)
	for i, id := range []int64{first, tie, last} {
		v, err := repo.TimelinePreview(ctx, gs, group.ID, start.Unix(), i)
		require.NoError(t, err)
		require.Equal(t, id, v.ResultID)
	}
	_, err = repo.TimelinePreview(ctx, gs, group.ID, start.Unix(), 3)
	require.ErrorIs(t, err, sql.ErrNoRows)
	_, err = repo.TimelinePreview(ctx, gs, group.ID, start.Unix()+7200, 0)
	require.ErrorIs(t, err, sql.ErrNoRows)
	list, n, err = repo.Timeline(ctx, as, end.Unix(), 1)
	require.NoError(t, err)
	require.Equal(t, 1, n)
	require.Equal(t, account.DisplayName, list[0].DisplayName)
	require.Len(t, list[0].Slots, 4)
	v, err := repo.TimelinePreview(ctx, as, account.ID, start.Unix()+7200, 0)
	require.NoError(t, err)
	require.Equal(t, single, v.ResultID)
	require.Equal(t, "single", v.HTML)
	require.NoError(t, repo.HideArtwork(ctx, first))
	for _, row := range []*service.QualityDisplayRow{group, account} {
		scope := service.QualityTimelineScope{Kind: row.Kind}
		list, _, err = repo.Timeline(ctx, scope, end.Unix(), 1)
		require.NoError(t, err)
		require.Equal(t, 2, list[0].Slots[0].Count)
		v, err = repo.TimelinePreview(ctx, scope, row.ID, start.Unix(), 0)
		require.NoError(t, err)
		require.Equal(t, tie, v.ResultID)
	}
	detail, err := repo.Detail(ctx, first)
	require.NoError(t, err)
	require.Equal(t, "first", detail.HTML)
}

func TestModelQualityTimelineAccessAndPages(t *testing.T) {
	ctx := t.Context()
	repo := NewModelQualityRepository(integrationDB)
	enabled, err := repo.TimelineEnabled(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, repo.SetTimelineEnabled(context.Background(), enabled)) })
	require.NoError(t, repo.SetTimelineEnabled(ctx, false))
	group := qualityTestRow(t, "group", "alpha", 3, true)
	second := qualityTestRow(t, "group", "beta", 1, true)
	qualityTestRow(t, "group", "gamma", 3, true)
	qualityTestRow(t, "group", "delta", 4, true)
	fifth := qualityTestRow(t, "group", "epsilon", 5, true)
	hidden := qualityTestRow(t, "group", "hidden", 0, false)
	removed := qualityTestRow(t, "group", "gone", 0, true)
	account := qualityTestRow(t, "account", "private", 1, true)
	_, err = integrationDB.Exec("UPDATE groups SET deleted_at=NOW() WHERE id=$1", removed.TargetID)
	require.NoError(t, err)
	start := time.Now().UTC().Truncate(time.Hour).Add(-4 * time.Hour)
	hour, before := start.Unix(), start.Unix()+14400
	for _, row := range []*service.QualityDisplayRow{group, fifth, hidden, removed} {
		qualityTestSample(t, row.TargetID, account.TargetID, "completed", row.DisplayName, start)
	}
	admin := service.QualityTimelineScope{Kind: "group"}
	user := service.QualityTimelineScope{Kind: "group", User: true, AllowedGroupIDs: []int64{group.TargetID, hidden.TargetID, removed.TargetID}}
	list, n, err := repo.Timeline(ctx, admin, before, 1)
	require.NoError(t, err)
	require.Equal(t, 5, n)
	require.Len(t, list, 4)
	require.Equal(t, second.ID, list[0].RowID)
	require.Equal(t, []service.QualityTimelineSlot{}, list[0].Slots)
	require.Equal(t, group.ID, list[1].RowID)
	list, n, err = repo.Timeline(ctx, admin, before, 2)
	require.NoError(t, err)
	require.Equal(t, 5, n)
	require.Len(t, list, 1)
	require.Equal(t, fifth.ID, list[0].RowID)
	list, n, err = repo.Timeline(ctx, admin, before, 3)
	require.NoError(t, err)
	require.Equal(t, 5, n)
	require.Empty(t, list)
	deny := func(s service.QualityTimelineScope, id int64) {
		t.Helper()
		_, err := repo.TimelinePreview(ctx, s, id, hour, 0)
		require.ErrorIs(t, err, sql.ErrNoRows)
	}
	list, n, err = repo.Timeline(ctx, user, before, 1)
	require.NoError(t, err)
	require.Zero(t, n)
	require.Empty(t, list)
	deny(user, group.ID)
	require.NoError(t, repo.SetTimelineEnabled(ctx, true))
	list, n, err = repo.Timeline(ctx, user, before, 1)
	require.NoError(t, err)
	require.Equal(t, 1, n)
	require.Len(t, list, 1)
	require.Equal(t, group.DisplayName, list[0].DisplayName)
	v, err := repo.TimelinePreview(ctx, user, group.ID, hour, 0)
	require.NoError(t, err)
	require.Equal(t, group.DisplayName, v.HTML)
	require.True(t, start.Equal(v.Time))
	require.Zero(t, v.ResultID)
	for _, id := range []int64{hidden.ID, removed.ID, account.ID, fifth.ID} {
		deny(user, id)
	}
	for _, s := range []service.QualityTimelineScope{
		{Kind: "account", User: true, AllowedGroupIDs: []int64{account.TargetID}},
		{Kind: "group", User: true},
		{Kind: "bogus"},
	} {
		list, n, err = repo.Timeline(ctx, s, before, 1)
		require.NoError(t, err)
		require.Empty(t, list)
		require.Zero(t, n)
		deny(s, account.ID)
		deny(s, group.ID)
	}
	_, err = integrationDB.Exec("UPDATE accounts SET deleted_at=NOW() WHERE id=$1", account.TargetID)
	require.NoError(t, err)
	deny(service.QualityTimelineScope{Kind: "account"}, account.ID)
}

func TestModelQualityTimelineUsesSaveTime(t *testing.T) {
	ctx := t.Context()
	repo := NewModelQualityRepository(integrationDB)
	row := qualityTestRow(t, "group", "saved", 1, true)
	job := createQualityTestJob(t, repo)
	_, err := integrationDB.Exec(`UPDATE seercat_quality_jobs SET group_id=$1,created_at=NOW()-INTERVAL '1 day' WHERE id=$2`, row.TargetID, job.ID)
	require.NoError(t, err)
	_, err = integrationDB.Exec("UPDATE seercat_quality_results SET created_at=NOW()-INTERVAL '1 day' WHERE job_id=$1", job.ID)
	require.NoError(t, err)
	id, err := repo.Claim(ctx)
	require.NoError(t, err)
	require.Equal(t, job.ID, id)
	results, err := repo.Results(ctx, id)
	require.NoError(t, err)
	item := results[0]
	ok, err := repo.Start(ctx, item.ID)
	require.NoError(t, err)
	require.True(t, ok)
	item.Status, item.HTML = "completed", "<html><svg></svg></html>"
	earliest := time.Now().Add(-time.Second)
	require.NoError(t, repo.Save(ctx, &item))
	require.NoError(t, repo.Cancel(ctx, id))
	scope := service.QualityTimelineScope{Kind: "group"}
	// A job can span multiple hours. The completed attempt remains visible
	// when the remaining work is cancelled.
	hour := time.Now().UTC().Truncate(15 * time.Minute).Add(-15 * time.Minute).Unix()
	v, err := repo.TimelinePreview(ctx, scope, row.ID, hour, 0)
	require.NoError(t, err)
	require.Equal(t, item.ID, v.ResultID)
	require.True(t, v.Time.After(earliest))
	require.Equal(t, item.HTML, v.HTML)
}

// SEERCAT-CUSTOM(model-quality) Day windows include the entire anchor date,
// use the browser's time zone and play the last completed artwork first.
func TestModelQualityTimelineDays(t *testing.T) {
	ctx := t.Context()
	repo := NewModelQualityRepository(integrationDB)
	group := qualityTestRow(t, "group", "daily", 1, true)
	account := qualityTestRow(t, "account", "daily-account", 1, true)
	loc, err := time.LoadLocation("Asia/Kathmandu")
	require.NoError(t, err)
	y, m, d := time.Now().In(loc).Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, loc)
	start, yesterday := today.AddDate(0, 0, -6), today.AddDate(0, 0, -1)
	add := func(name string, stamp time.Time) int64 {
		return qualityTestSample(t, group.TargetID, account.TargetID, "completed", name, stamp)
	}
	add("outside-left", start.Add(-time.Microsecond))
	add("first", start)
	early := add("early", yesterday)
	late := add("late", today.Add(-time.Microsecond))
	tie := add("tie", today.Add(-time.Microsecond))
	add("today", today)
	add("outside-right", today.AddDate(0, 0, 1))
	require.NoError(t, repo.HideArtwork(ctx, add("hidden", today)))
	qualityTestSample(t, 0, account.TargetID, "completed", "single", today)
	expired := add("expired", today)
	_, err = integrationDB.Exec(`UPDATE seercat_quality_jobs SET created_at=NOW()-INTERVAL '168 hours'
		WHERE id=(SELECT job_id FROM seercat_quality_results WHERE id=$1)`, expired)
	require.NoError(t, err)
	scope := service.QualityTimelineScope{Kind: "group", DayLocation: loc}
	list, n, err := repo.Timeline(ctx, scope, today.Unix(), 1)
	require.NoError(t, err)
	require.Equal(t, 1, n)
	require.Equal(t, []service.QualityTimelineRow{{RowID: group.ID, DisplayName: group.DisplayName, Slots: []service.QualityTimelineSlot{
		{Hour: start.Unix(), Count: 1}, {Hour: yesterday.Unix(), Count: 3}, {Hour: today.Unix(), Count: 1},
	}}}, list)
	for i, id := range []int64{tie, late, early} {
		v, err := repo.TimelinePreview(ctx, scope, group.ID, yesterday.Unix(), i)
		require.NoError(t, err)
		require.Equal(t, id, v.ResultID)
	}
	_, err = repo.TimelinePreview(ctx, scope, group.ID, yesterday.Unix(), 3)
	require.ErrorIs(t, err, sql.ErrNoRows)
	accounts, _, err := repo.Timeline(ctx, service.QualityTimelineScope{Kind: "account", DayLocation: loc}, today.Unix(), 1)
	require.NoError(t, err)
	require.Len(t, accounts, 1)
	require.Len(t, accounts[0].Slots, 3)
	require.Equal(t, 2, accounts[0].Slots[2].Count)
	enabled, err := repo.TimelineEnabled(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, repo.SetTimelineEnabled(context.Background(), enabled)) })
	require.NoError(t, repo.SetTimelineEnabled(ctx, true))
	user := service.QualityTimelineScope{Kind: "group", User: true, AllowedGroupIDs: []int64{group.TargetID}, DayLocation: loc}
	userRows, _, err := repo.Timeline(ctx, user, today.Unix(), 1)
	require.NoError(t, err)
	require.Equal(t, list, userRows)
	v, err := repo.TimelinePreview(ctx, user, group.ID, yesterday.Unix(), 0)
	require.NoError(t, err)
	require.Equal(t, "tie", v.HTML)
	require.Zero(t, v.ResultID)
	_, err = repo.TimelinePreview(ctx, user, account.ID, today.Unix(), 0)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

// SEERCAT-CUSTOM(model-quality) Include only populated hours in the rolling
// 168-hour retention period, including both partial hours at the edges.
func TestModelQualityTimelineActiveHours(t *testing.T) {
	ctx := t.Context()
	repo := NewModelQualityRepository(integrationDB)
	group := qualityTestRow(t, "group", "active", 1, true)
	empty := qualityTestRow(t, "group", "empty", 2, true)
	account := qualityTestRow(t, "account", "active-account", 1, true)
	before := time.Now().UTC().Truncate(15 * time.Minute).Add(30 * time.Minute)
	first := before.Add(-169 * time.Hour)
	last := before.Add(-time.Hour)
	add := func(stamp time.Time) int64 {
		return qualityTestSample(t, group.TargetID, account.TargetID, "completed", "sample", stamp)
	}
	add(first) // In the oldest bucket, but already expired.
	add(first.Add(55 * time.Minute))
	middle := first.Add(23 * time.Hour)
	add(middle)
	add(middle.Add(time.Minute))
	require.NoError(t, repo.HideArtwork(ctx, add(middle.Add(time.Hour))))
	add(last)
	add(before)
	rows, n, err := repo.Timeline(ctx, service.QualityTimelineScope{Kind: "group", ActiveHours: true}, before.Unix(), 1)
	require.NoError(t, err)
	require.Equal(t, 2, n)
	require.Len(t, rows, 2)
	require.Equal(t, []service.QualityTimelineSlot{{Hour: first.Unix(), Count: 1}, {Hour: middle.Unix(), Count: 2}, {Hour: last.Unix(), Count: 1}}, rows[0].Slots)
	require.Equal(t, empty.ID, rows[1].RowID)
	require.Empty(t, rows[1].Slots)
	legacy := service.QualityTimelineScope{Kind: "group"}
	rows, _, err = repo.Timeline(ctx, legacy, before.Unix(), 1)
	require.NoError(t, err)
	require.Equal(t, []service.QualityTimelineSlot{{Hour: last.Unix(), Count: 1}}, rows[0].Slots)
	p, err := repo.TimelinePreview(ctx, legacy, group.ID, first.Unix(), 0)
	require.NoError(t, err)
	require.True(t, first.Add(55*time.Minute).Equal(p.Time))
}
