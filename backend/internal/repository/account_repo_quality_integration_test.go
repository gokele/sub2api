//go:build integration

// SEERCAT-CUSTOM(model-quality)
package repository

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestModelQualityAccountList(t *testing.T) {
	tx := testEntTx(t)
	repo := newAccountRepositoryWithSQL(tx.Client(), tx, nil)
	ctx := context.Background()
	const prefix = "quality-list-test-"
	accountID := func(name string) int64 {
		return mustCreateAccount(t, tx.Client(), &service.Account{Name: prefix + name}).ID
	}
	a, b, c, d, e := accountID("a"), accountID("b"), accountID("c"), accountID("d"), accountID("e")
	add := func(accountID int64, model, status, rating string) {
		t.Helper()
		// Identical creation times exercise the result id tie-breaker.
		_, err := tx.ExecContext(ctx, `WITH j AS (
			INSERT INTO seercat_quality_jobs(model,prompt,status,creator_id)
			VALUES ($1,'test','completed',1) RETURNING id
		) INSERT INTO seercat_quality_results(job_id,account_id,account_name,model,status,rating)
			SELECT id,$2,'test',$1,$3,$4 FROM j`, model, accountID, status, rating)
		require.NoError(t, err)
	}
	add(a, "model-a", "completed", "excellent")
	add(a, "model-a", "completed", "normal")
	add(a, "model-b", "completed", "suspect")
	add(a, "model-b", "cancelled", "unrated")
	add(a, "model-a", "skipped", "unrated")
	add(b, "model-a", "failed", "unrated")
	add(c, "model-a", "completed", "unrated")
	add(e, "model-a", "completed", "normal")
	list := func(model, rating string, page, pageSize int, total int64) []service.Account {
		t.Helper()
		queryCtx, err := service.WithAdminAccountQuality(ctx, model, rating, true)
		require.NoError(t, err)
		items, meta, err := repo.ListWithFilters(queryCtx, pagination.PaginationParams{
			Page: page, PageSize: pageSize, SortBy: "name", SortOrder: "asc",
		}, "", "", "", prefix, 0, "")
		require.NoError(t, err)
		require.Equal(t, total, meta.Total)
		return items
	}
	items := list("model-a", "", 1, 10, 5)
	require.Len(t, items, 5)
	require.NotNil(t, items[0].QualityLatest)
	require.Equal(t, a, items[0].QualityLatest.AccountID)
	require.Positive(t, items[0].QualityLatest.JobID)
	require.Equal(t, "normal", items[0].QualityLatest.Rating)
	require.Equal(t, "failed", items[1].QualityLatest.Status)
	require.Nil(t, items[3].QualityLatest)
	require.Empty(t, list("model-a", "excellent", 1, 10, 0))
	require.Equal(t, a, list("model-a", "normal", 1, 1, 2)[0].ID)
	require.Equal(t, e, list("model-a", "normal", 2, 1, 2)[0].ID)
	require.Equal(t, b, list("", "failed", 1, 10, 1)[0].ID)
	require.Equal(t, c, list("", "unrated", 1, 10, 1)[0].ID)
	require.Equal(t, d, list("", "untested", 1, 10, 1)[0].ID)
	require.Equal(t, "model-b", list("", "suspect", 1, 10, 1)[0].QualityLatest.Model)
	require.Len(t, list("model-b", "untested", 1, 10, 4), 4)
	require.Len(t, list("model-a' OR TRUE --", "untested", 1, 10, 5), 5)
	filtered, err := service.WithAdminAccountQuality(ctx, "model-a", "normal", false)
	require.NoError(t, err)
	all, err := repo.ListAllWithFilters(filtered, "", "", "", prefix, 0, "")
	require.NoError(t, err)
	require.Len(t, all, 2)
	require.ElementsMatch(t, []int64{a, e}, []int64{all[0].ID, all[1].ID})
	require.Nil(t, all[0].QualityLatest)

	// The periodic cleanup has not run yet. Both the filter and the visible
	// summary must drop an expired rating, including its per-model variant.
	_, err = tx.ExecContext(ctx, `UPDATE seercat_quality_jobs
		SET created_at = statement_timestamp() - INTERVAL '168 hours' WHERE model='model-b'
		AND id IN (SELECT job_id FROM seercat_quality_results WHERE account_id=$1)`, a)
	require.NoError(t, err)
	require.Empty(t, list("", "suspect", 1, 10, 0))
	require.Equal(t, "model-a", list("", "normal", 1, 10, 2)[0].QualityLatest.Model)
	for _, item := range list("model-b", "untested", 1, 10, 5) {
		require.Nil(t, item.QualityLatest)
	}

	// Removing the current artwork also removes it from the latest-rating
	// filter, allowing the previous retained test for that model to surface.
	_, err = tx.ExecContext(ctx, `UPDATE seercat_quality_results
		SET artwork_deleted=TRUE, timeline_hidden=TRUE, rating='unrated'
		WHERE account_id=$1 AND model='model-a' AND rating='normal'`, a)
	require.NoError(t, err)
	require.Equal(t, e, list("model-a", "normal", 1, 10, 1)[0].ID)
	latest := list("model-a", "excellent", 1, 10, 1)
	require.Equal(t, a, latest[0].ID)
	require.Equal(t, "excellent", latest[0].QualityLatest.Rating)
}
