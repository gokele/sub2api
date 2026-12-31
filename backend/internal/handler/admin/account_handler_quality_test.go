// SEERCAT-CUSTOM(model-quality)
package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestModelQualityAdminAccountProjection(t *testing.T) {
	router, svc := setupAccountListRouter()
	latest := &service.AccountQualitySummary{
		ID: 41, JobID: 21, AccountID: 8, Model: "model-a",
		Status: "completed", CreatedAt: time.Now().UTC(),
	}
	svc.accounts = []service.Account{{ID: 8, Name: "tested", QualityLatest: latest}}
	get := func(query, etag string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/accounts?"+query, nil)
		if etag != "" {
			req.Header.Set("If-None-Match", etag)
		}
		router.ServeHTTP(rec, req)
		return rec
	}
	for _, query := range []string{"include_quality=1&lite=1", "quality_model=model-a"} {
		latest.Rating = "unrated"
		rec := get(query, "")
		require.Equal(t, http.StatusOK, rec.Code)
		var payload struct {
			Data struct {
				Items []struct {
					Latest *service.AccountQualitySummary `json:"quality_latest"`
				} `json:"items"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &payload))
		require.Len(t, payload.Data.Items, 1)
		require.Equal(t, latest, payload.Data.Items[0].Latest)
		tag := rec.Header().Get("ETag")
		require.NotEmpty(t, tag)
		require.Equal(t, http.StatusNotModified, get(query, tag).Code)
		latest.Rating = "suspect"
		changed := get(query, tag)
		require.Equal(t, http.StatusOK, changed.Code)
		require.NotEqual(t, tag, changed.Header().Get("ETag"))
	}
	require.NotContains(t, get("lite=1", "").Body.String(), "quality_latest")
	require.NotContains(t, get("include_quality=0&quality_rating=suspect", "").Body.String(), "quality_latest")
	require.Equal(t, http.StatusBadRequest, get("quality_rating=typo", "").Code)
	require.Equal(t, http.StatusBadRequest, get("quality_model="+strings.Repeat("a", 201), "").Code)
	require.Equal(t, http.StatusBadRequest, get("quality_model=a%00b", "").Code)
}

func TestModelQualityBulkFilterMapping(t *testing.T) {
	var filters BulkUpdateAccountFilters
	require.NoError(t, json.Unmarshal([]byte(`{"quality_model":"model-a","quality_rating":"failed"}`), &filters))
	got := toServiceBulkUpdateAccountFilters(&filters)
	require.Equal(t, "model-a", got.QualityModel)
	require.Equal(t, "failed", got.QualityRating)
}
