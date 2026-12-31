//go:build unit

// SEERCAT-CUSTOM(model-quality) — exercise the Gin endpoints and the real service without outbound calls.
package admin

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type qualityHandlerAccounts struct{ service.AccountRepository }

func (qualityHandlerAccounts) GetByIDs(context.Context, []int64) ([]*service.Account, error) {
	return []*service.Account{{
		ID: 7, Name: "sample-account", Platform: service.PlatformOpenAI,
		Status: service.StatusActive, Type: service.AccountTypeAPIKey, Schedulable: true,
		Credentials: map[string]any{"api_key": "private-test-credential"},
	}}, nil
}

type qualityHandlerRepo struct {
	service.ModelQualityRepository
	job                      service.ModelQualityJob
	items                    []service.ModelQualityResult
	page, size, reads, rates int
	rating                   string
	deleted                  bool
}

// Keep the worker idle even after Create signals it.
func (*qualityHandlerRepo) Claim(context.Context) (int64, error)     { return 0, nil }
func (*qualityHandlerRepo) Cleanup(context.Context, time.Time) error { return nil }

func (r *qualityHandlerRepo) Create(_ context.Context, job *service.ModelQualityJob, items []service.ModelQualityResult) error {
	job.ID = 11
	r.job, r.items = *job, items
	return nil
}
func (r *qualityHandlerRepo) List(_ context.Context, page, size int) ([]service.ModelQualityJob, int, error) {
	r.page, r.size = page, size
	return []service.ModelQualityJob{r.job}, 1, nil
}

func (r *qualityHandlerRepo) Results(_ context.Context, jobID int64) ([]service.ModelQualityResult, error) {
	if jobID != r.job.ID {
		return nil, sql.ErrNoRows
	}
	return r.items, nil
}

func (r *qualityHandlerRepo) Get(_ context.Context, id int64) (*service.ModelQualityJob, error) {
	r.reads++
	if id != r.job.ID {
		return nil, sql.ErrNoRows
	}
	return &r.job, nil
}
func (r *qualityHandlerRepo) Cancel(_ context.Context, id int64) error {
	if id != r.job.ID || (r.job.Status != "queued" && r.job.Status != "running") {
		return sql.ErrNoRows
	}
	r.job.Status = "cancelled"
	return nil
}
func (r *qualityHandlerRepo) Rate(_ context.Context, id int64, rating string) error {
	r.rates++
	if id != 13 {
		return sql.ErrNoRows
	}
	r.rating = rating
	return nil
}

func (r *qualityHandlerRepo) DeleteArtwork(_ context.Context, id int64) error {
	if id != 13 || r.deleted {
		return sql.ErrNoRows
	}
	r.deleted = true
	return nil
}

const qualityTestHTML = `<html><svg onload="hello()"></svg></html>`

func (r *qualityHandlerRepo) Detail(_ context.Context, id int64) (*service.ModelQualityResult, error) {
	if id != 13 {
		return nil, sql.ErrNoRows
	}
	return &service.ModelQualityResult{ID: id, JobID: r.job.ID, HTML: qualityTestHTML, Rating: r.rating}, nil
}

type qualityHandlerFixture struct {
	router    *gin.Engine
	repo      *qualityHandlerRepo
	subject   *middleware.AuthSubject
	role      string
	principal *adminaccess.Principal
}

func setupQualityHandler(t *testing.T) *qualityHandlerFixture {
	t.Helper()
	gin.SetMode(gin.TestMode)
	f := &qualityHandlerFixture{
		router:  gin.New(),
		repo:    &qualityHandlerRepo{job: service.ModelQualityJob{ID: 11, CreatorID: 71, Status: "completed"}},
		subject: &middleware.AuthSubject{UserID: 71},
		role:    service.RoleAdmin,
	}
	svc := service.NewModelQualityService(f.repo, qualityHandlerAccounts{}, nil, nil)
	t.Cleanup(svc.Stop)
	h := NewModelQualityHandler(svc, nil)
	g := f.router.Group("/api/v1/admin/model-quality", func(c *gin.Context) {
		if f.subject != nil {
			c.Set(string(middleware.ContextKeyUser), *f.subject)
			c.Set(string(middleware.ContextKeyUserRole), f.role)
		}
		if f.principal != nil {
			c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), f.principal))
		}
		c.Next()
	}, h.Guard)
	g.POST("/plan", h.Plan)
	g.POST("/jobs", h.Create)
	g.GET("/jobs", h.List)
	g.GET("/jobs/:id", h.Get)
	g.GET("/jobs/:id/results", h.Results)
	g.GET("/jobs/:id/events", h.Events)
	g.POST("/jobs/:id/cancel", h.Cancel)
	g.GET("/results/:id", h.Detail)
	g.DELETE("/results/:id", h.DeleteArtwork)
	g.PUT("/results/:id/rating", h.Rate)
	return f
}

func (f *qualityHandlerFixture) send(t *testing.T, method, path, body string, code int) *httptest.ResponseRecorder {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, method, "/api/v1/admin/model-quality"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	f.router.ServeHTTP(rec, req)
	require.NoError(t, ctx.Err(), "handler should finish before the client times out")
	require.Equal(t, code, rec.Code, "%s %s: %s", method, path, rec.Body.String())
	require.Equal(t, "private, no-store", rec.Header().Get("Cache-Control"))
	require.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	require.NotContains(t, rec.Body.String(), "private-test-credential")
	require.NotContains(t, rec.Body.String(), "creator_id")
	return rec
}

func TestModelQualityHandlerGuard(t *testing.T) {
	f := setupQualityHandler(t)
	f.subject = nil
	f.send(t, "GET", "/jobs/11/events", "", http.StatusForbidden)
	f.subject = &middleware.AuthSubject{}
	f.send(t, "GET", "/jobs/11", "", http.StatusForbidden)
	f.subject.UserID = 71
	f.role = service.RoleUser
	f.send(t, "GET", "/results/13", "", http.StatusForbidden)
	f.send(t, "POST", "/jobs", "{}", http.StatusForbidden)
	f.role = service.RoleAdmin
	f.principal = &adminaccess.Principal{Policy: adminaccess.Policy{Rules: []adminaccess.Rule{{Permissions: []string{"accounts.read"}, AllGroups: true}}}}
	f.send(t, "GET", "/jobs/11", "", http.StatusForbidden)
	f.send(t, "GET", "/results/13", "", http.StatusForbidden)
	f.send(t, "PUT", "/results/13/rating", `{"rating":"excellent"}`, http.StatusForbidden)
	f.send(t, "POST", "/jobs/11/cancel", "", http.StatusForbidden)
	require.Zero(t, f.repo.reads)
	require.Zero(t, f.repo.rates)
	require.Equal(t, "completed", f.repo.job.Status)
	f.principal.Policy.FullAccess = true
	f.send(t, "GET", "/jobs/11", "", http.StatusOK)
	require.Equal(t, 1, f.repo.reads)
}

func TestModelQualityHandlerDeleteArtwork(t *testing.T) {
	f := setupQualityHandler(t)
	f.role = service.RoleUser
	f.send(t, "DELETE", "/results/13", "", http.StatusForbidden)
	f.role = service.RoleAdmin
	f.principal = &adminaccess.Principal{Policy: adminaccess.Policy{Rules: []adminaccess.Rule{{Permissions: []string{"accounts.read"}, AllGroups: true}}}}
	f.send(t, "DELETE", "/results/13", "", http.StatusForbidden)
	f.principal = nil
	f.send(t, "DELETE", "/results/0", "", http.StatusBadRequest)
	f.send(t, "DELETE", "/results/99", "", http.StatusNotFound)
	require.False(t, f.repo.deleted)
	result := f.send(t, "DELETE", "/results/13", "", http.StatusOK)
	require.True(t, f.repo.deleted)
	require.Contains(t, result.Body.String(), `"deleted":true`)
	require.NotContains(t, result.Body.String(), "html")
	f.send(t, "DELETE", "/results/13", "", http.StatusNotFound)
}

func TestModelQualityHandlerConfirmPlan(t *testing.T) {
	f := setupQualityHandler(t)
	const prompt = "建一个 HTML，内容是 SVG 绘制一个鹈鹕骑自行车的 2D 动画，你不需要任何测试"
	const input = `{"model":"gpt-5","account_ids":[7,7,9],"repeats":2,"concurrency":1,"prompt":"client override","creator_id":888`
	plan := f.send(t, "POST", "/plan", input+"}", http.StatusOK)
	var result struct {
		Data service.ModelQualityPlan `json:"data"`
	}
	require.NoError(t, json.Unmarshal(plan.Body.Bytes(), &result))
	require.Equal(t, prompt, result.Data.Prompt)
	require.Equal(t, 2, result.Data.Total)
	require.Equal(t, 2, result.Data.Requests)
	require.Equal(t, 1, result.Data.Skipped)
	require.NotEmpty(t, result.Data.PlanToken)
	create := fmt.Sprintf(`%s,"plan_token":%q}`, input, result.Data.PlanToken)
	f.send(t, "POST", "/jobs", input+"}", http.StatusConflict)
	f.send(t, "POST", "/jobs", strings.Replace(create, "gpt-5", "gpt-5-mini", 1), http.StatusConflict)
	require.Empty(t, f.repo.items)
	rec := f.send(t, "POST", "/jobs", create, http.StatusOK)
	require.Equal(t, prompt, f.repo.job.Prompt)
	require.Equal(t, int64(71), f.repo.job.CreatorID)
	require.Len(t, f.repo.items, 3)
	require.NotContains(t, rec.Body.String(), "client override")
	require.NotContains(t, rec.Body.String(), "plan_token")
	results := f.send(t, "GET", "/jobs/11/results", "", http.StatusOK)
	require.NotContains(t, results.Body.String(), `"html":`)
	require.Contains(t, results.Body.String(), `"status":"skipped"`)
	f.send(t, "GET", "/jobs/99/results", "", http.StatusNotFound)
	f.send(t, "GET", "/jobs?page=2&page_size=500", "", http.StatusOK)
	require.Equal(t, 2, f.repo.page)
	require.Equal(t, 100, f.repo.size)
}

func TestModelQualityHandlerBadInput(t *testing.T) {
	f := setupQualityHandler(t)
	for _, body := range []string{
		`{`,
		`{"model":"gpt-5","account_ids":[7],"repeats":4,"concurrency":1}`,
		`{"model":"gpt-5","group_id":1,"account_ids":[7],"repeats":1,"concurrency":1}`,
		`{"padding":"` + strings.Repeat("a", 32<<10) + `","model":"gpt-5","account_ids":[7],"repeats":1,"concurrency":1}`,
	} {
		f.send(t, "POST", "/plan", body, http.StatusBadRequest)
	}
	f.send(t, "POST", "/jobs", "{", http.StatusBadRequest)
	f.send(t, "GET", "/jobs/0", "", http.StatusBadRequest)
	f.send(t, "GET", "/jobs/9223372036854775808/events", "", http.StatusBadRequest)
	f.send(t, "POST", "/jobs/-1/cancel", "", http.StatusBadRequest)
	f.send(t, "GET", "/results/bad", "", http.StatusBadRequest)
	require.Zero(t, f.repo.reads)
	require.Empty(t, f.repo.items)
}

func TestModelQualityHandlerCancelAndRate(t *testing.T) {
	f := setupQualityHandler(t)
	f.send(t, "POST", "/jobs/99/cancel", "", http.StatusNotFound)
	f.send(t, "POST", "/jobs/11/cancel", "", http.StatusConflict)
	f.repo.job.Status = "running"
	f.send(t, "POST", "/jobs/11/cancel", "", http.StatusOK)
	require.Equal(t, "cancelled", f.repo.job.Status)
	f.send(t, "POST", "/jobs/11/cancel", "", http.StatusOK)
	for _, body := range []string{"{", `{"rating":"failed"}`, `{"rating":"untested"}`, `{}`} {
		f.send(t, "PUT", "/results/13/rating", body, http.StatusBadRequest)
	}
	require.Zero(t, f.repo.rates)
	f.send(t, "PUT", "/results/99/rating", `{"rating":"normal"}`, http.StatusNotFound)
	for _, rating := range []string{"excellent", "normal", "suspect", "unrated"} {
		f.send(t, "PUT", "/results/13/rating", fmt.Sprintf(`{"rating":%q}`, rating), http.StatusOK)
		require.Equal(t, rating, f.repo.rating)
	}
	rec := f.send(t, "GET", "/results/13", "", http.StatusOK)
	require.Contains(t, rec.Header().Get("Content-Type"), "application/json")
	var detail struct {
		Data service.ModelQualityResult `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &detail))
	require.Equal(t, qualityTestHTML, detail.Data.HTML)
}

func TestModelQualityHandlerTerminalSSE(t *testing.T) {
	f := setupQualityHandler(t)
	for _, status := range []string{"completed", "cancelled", "failed"} {
		f.repo.job.Status = status
		f.repo.reads = 0
		rec := f.send(t, "GET", "/jobs/11/events", "", http.StatusOK)
		require.True(t, rec.Flushed)
		require.Equal(t, "text/event-stream; charset=utf-8", rec.Header().Get("Content-Type"))
		require.Equal(t, "no", rec.Header().Get("X-Accel-Buffering"))
		data, err := json.Marshal(f.repo.job)
		require.NoError(t, err)
		require.Equal(t, "data: "+string(data)+"\n\n", rec.Body.String())
		require.Equal(t, 1, f.repo.reads)
	}
	rec := f.send(t, "GET", "/jobs/99/events", "", http.StatusNotFound)
	require.Contains(t, rec.Header().Get("Content-Type"), "application/json")
	require.NotContains(t, rec.Body.String(), "sql:")
}

func (*qualityHandlerRepo) DueSchedules(context.Context, time.Time) ([]service.QualitySchedule, error) {
	return nil, nil
}
