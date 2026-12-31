//go:build unit

// SEERCAT-CUSTOM(model-quality) — verify the confirmation and revision contract at the HTTP boundary.
package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type qualityScheduleHandlerRepo struct {
	qualityHandlerRepo
	saved service.QualitySchedule
}

func (*qualityScheduleHandlerRepo) DueSchedules(context.Context, time.Time) ([]service.QualitySchedule, error) {
	return nil, nil
}

func (r *qualityScheduleHandlerRepo) Schedules(context.Context) ([]service.QualitySchedule, error) {
	if r.saved.ID == 0 {
		return []service.QualitySchedule{}, nil
	}
	return []service.QualitySchedule{r.saved}, nil
}

func (r *qualityScheduleHandlerRepo) checkRevision(id, revision int64) error {
	if id != r.saved.ID || revision != r.saved.Revision {
		return infraerrors.Conflict("QUALITY_SCHEDULE_CHANGED", "Schedule changed")
	}
	return nil
}
func (r *qualityScheduleHandlerRepo) SaveSchedule(_ context.Context, plan service.QualitySchedule) (*service.QualitySchedule, error) {
	if plan.ID == 0 {
		plan.ID, plan.Revision = 47, 1
	} else {
		if err := r.checkRevision(plan.ID, plan.Revision); err != nil {
			return nil, err
		}
		plan.Revision++
	}
	r.saved = plan
	return &plan, nil
}
func (r *qualityScheduleHandlerRepo) DisableSchedule(_ context.Context, id, revision int64) error {
	if err := r.checkRevision(id, revision); err != nil {
		return err
	}
	r.saved.Revision++
	r.saved.Enabled = false
	r.saved.NextRunAt = nil
	return nil
}
func (r *qualityScheduleHandlerRepo) DeleteSchedule(_ context.Context, id, revision int64) error {
	if err := r.checkRevision(id, revision); err != nil {
		return err
	}
	r.saved = service.QualitySchedule{}
	return nil
}

func setupQualitySchedules(t *testing.T) (*qualityHandlerFixture, *qualityScheduleHandlerRepo) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	repo := &qualityScheduleHandlerRepo{}
	svc := service.NewModelQualityService(repo, qualityHandlerAccounts{}, nil, nil)
	t.Cleanup(svc.Stop)
	f := &qualityHandlerFixture{router: gin.New(), role: service.RoleAdmin, subject: &middleware.AuthSubject{UserID: 71}}
	h := NewModelQualityHandler(svc, nil)
	g := f.router.Group(qualityAdminPath+"/schedules", func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), *f.subject)
		c.Set(string(middleware.ContextKeyUserRole), f.role)
		c.Next()
	}, h.Guard)
	g.GET("", h.Schedules)
	g.POST("/plan", h.PlanSchedule)
	g.POST("", h.SaveSchedule)
	g.PUT("/:id", h.SaveSchedule)
	g.POST("/:id/disable", h.DisableSchedule)
	g.DELETE("/:id", h.DeleteSchedule)
	return f, repo
}

func TestModelQualityScheduleConfirmationAndRevision(t *testing.T) {
	f, repo := setupQualitySchedules(t)
	const path = "/schedules"
	// Keep the next occurrence stable even if the test straddles a minute boundary.
	cron := fmt.Sprintf("15 8 * * %d", int(time.Now().UTC().Add(24*time.Hour).Weekday()))
	input := service.QualitySchedule{
		Name: "weekly", Enabled: true, Timezone: "UTC", Cron: cron,
		Input: service.ModelQualityInput{Model: "gpt-5", AccountIDs: []int64{7}, Repeats: 2, Concurrency: 1},
	}
	body := func() string {
		raw, err := json.Marshal(input)
		require.NoError(t, err)
		return string(raw)
	}
	confirm := func() {
		t.Helper()
		input.Input.PlanToken = ""
		rec := f.send(t, "POST", path+"/plan", body(), http.StatusOK)
		var plan struct {
			Data service.QualitySchedulePlan `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &plan))
		require.NotNil(t, plan.Data.ModelQualityPlan)
		require.True(t, plan.Data.NextRunAt.After(time.Now()))
		require.Equal(t, 2, plan.Data.Requests)
		require.NotEmpty(t, plan.Data.PlanToken)
		input.Input.PlanToken = plan.Data.PlanToken
	}
	confirm()
	f.send(t, "POST", path, strings.Replace(body(), input.Input.PlanToken, "stale", 1), http.StatusConflict)
	f.send(t, "POST", path, strings.Replace(body(), "gpt-5", "gpt-5-mini", 1), http.StatusConflict)
	f.send(t, "POST", path, strings.Replace(body(), cron, "30 7 * * *", 1), http.StatusConflict)
	require.Zero(t, repo.saved.ID)
	input.ID = 999 // Body IDs must not turn a create request into an edit.
	created := f.send(t, "POST", path, body(), http.StatusOK)
	require.NotContains(t, created.Body.String(), input.Input.PlanToken)
	require.Equal(t, int64(71), repo.saved.CreatorID)
	require.Equal(t, int64(47), repo.saved.ID)
	require.Equal(t, int64(1), repo.saved.Revision)
	require.True(t, repo.saved.Enabled)
	require.NotNil(t, repo.saved.NextRunAt)
	require.Empty(t, repo.saved.Input.PlanToken)

	input.ID, input.Revision, input.Name = repo.saved.ID, repo.saved.Revision, "revised"
	confirm()
	f.send(t, "PUT", path+"/48", body(), http.StatusConflict)
	input.ID = 999 // Only the route may choose the target of the confirmed edit.
	f.send(t, "PUT", path+"/47", body(), http.StatusOK)
	require.Equal(t, "revised", repo.saved.Name)
	require.Equal(t, int64(2), repo.saved.Revision)
	f.send(t, "PUT", path+"/47", body(), http.StatusConflict)
	f.send(t, "POST", path+"/47/disable", `{"revision":1}`, http.StatusConflict)
	require.True(t, repo.saved.Enabled)
	f.send(t, "POST", path+"/47/disable", `{"revision":2}`, http.StatusOK)
	require.False(t, repo.saved.Enabled)
	f.send(t, "DELETE", path+"/47?revision=2", "", http.StatusConflict)
	list := f.send(t, "GET", path, "", http.StatusOK)
	var schedules struct {
		Data []service.QualitySchedule `json:"data"`
	}
	require.NoError(t, json.Unmarshal(list.Body.Bytes(), &schedules))
	require.Len(t, schedules.Data, 1)
	require.Equal(t, int64(3), schedules.Data[0].Revision)
	require.False(t, schedules.Data[0].Enabled)
	require.NotContains(t, list.Body.String(), input.Input.PlanToken)
	f.send(t, "DELETE", path+"/47?revision=3", "", http.StatusOK)
	require.Zero(t, repo.saved.ID)
}

func TestModelQualityScheduleGuardAndBadInput(t *testing.T) {
	f, repo := setupQualitySchedules(t)
	for _, tc := range []struct{ method, path, body string }{
		{"POST", "/schedules/plan", "{"},
		{"POST", "/schedules", "{"},
		{"PUT", "/schedules/0", "{}"},
		{"POST", "/schedules/47/disable", "{}"},
		{"POST", "/schedules/47/disable", `{"revision":-1}`},
		{"DELETE", "/schedules/47", ""},
		{"DELETE", "/schedules/47?revision=bad", ""},
		{"DELETE", "/schedules/47?revision=0", ""},
	} {
		f.role = service.RoleUser
		f.send(t, tc.method, tc.path, tc.body, http.StatusForbidden)
		f.role = service.RoleAdmin
		f.send(t, tc.method, tc.path, tc.body, http.StatusBadRequest)
	}
	f.role = service.RoleUser
	f.send(t, "GET", "/schedules", "", http.StatusForbidden)
	require.Zero(t, repo.saved.ID)
}
