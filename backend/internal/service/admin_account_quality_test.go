//go:build unit

// SEERCAT-CUSTOM(model-quality)
package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/stretchr/testify/require"
)

type qualityFilterAccountRepo struct {
	AccountRepository
	pages []AdminAccountQualityFilter
}

func (r *qualityFilterAccountRepo) ListWithFilters(ctx context.Context, p pagination.PaginationParams, _, _, _, _ string, _ int64, _ string) ([]Account, *pagination.PaginationResult, error) {
	r.pages = append(r.pages, AdminAccountQualityFromContext(ctx))
	return []Account{{ID: int64(p.Page)}}, &pagination.PaginationResult{Total: 2}, nil
}

func TestModelQualityBulkAccountFilter(t *testing.T) {
	repo := &qualityFilterAccountRepo{}
	svc := &adminServiceImpl{accountRepo: repo}
	filters := &BulkUpdateAccountFilters{QualityModel: " model-a ", QualityRating: "suspect"}
	ids, err := svc.resolveBulkUpdateTargetIDs(context.Background(), filters)
	require.NoError(t, err)
	require.Equal(t, []int64{1, 2}, ids)
	want := AdminAccountQualityFilter{Model: "model-a", Rating: "suspect"}
	require.Equal(t, []AdminAccountQualityFilter{want, want}, repo.pages)
	filters.QualityRating = "typo"
	_, err = svc.resolveBulkUpdateTargetIDs(context.Background(), filters)
	require.Error(t, err)
	require.Len(t, repo.pages, 2)
}

func TestModelQualityAccountSummaryNotInGenericJSON(t *testing.T) {
	data, err := json.Marshal(Account{QualityLatest: &AccountQualitySummary{Model: "admin-test-model"}})
	require.NoError(t, err)
	require.NotContains(t, string(data), "admin-test-model")
}
