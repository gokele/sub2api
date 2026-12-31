//go:build unit

// SEERCAT-CUSTOM(model-quality) — exercise both audiences with the real service and Gin middleware.
package admin

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type qualityDisplayRepo struct {
	service.ModelQualityRepository
	row             service.QualityDisplayRow
	enabled, hidden bool
	switchErr       error
	lastScope       service.QualityTimelineScope
	reads           int
	artwork         string
}

func (*qualityDisplayRepo) Claim(context.Context) (int64, error)     { return 0, nil }
func (*qualityDisplayRepo) Cleanup(context.Context, time.Time) error { return nil }
func (*qualityDisplayRepo) DueSchedules(context.Context, time.Time) ([]service.QualitySchedule, error) {
	return nil, nil
}
func (r *qualityDisplayRepo) TimelineEnabled(context.Context) (bool, error) {
	return r.enabled, r.switchErr
}
func (r *qualityDisplayRepo) SetTimelineEnabled(_ context.Context, enabled bool) error {
	r.enabled = enabled
	return nil
}
func (r *qualityDisplayRepo) DisplayRows(context.Context) ([]service.QualityDisplayRow, error) {
	if r.row.ID == 0 {
		return []service.QualityDisplayRow{}, nil
	}
	return []service.QualityDisplayRow{r.row}, nil
}
func (r *qualityDisplayRepo) SaveDisplayRow(_ context.Context, row service.QualityDisplayRow) (*service.QualityDisplayRow, error) {
	if (row.Kind == "account" && row.TargetID != 7) || (row.ID != 0 && row.ID != r.row.ID) {
		return nil, sql.ErrNoRows
	}
	if row.ID == 0 {
		row.ID = 12
	}
	r.row = row
	return &row, nil
}
func (r *qualityDisplayRepo) DeleteDisplayRow(_ context.Context, id int64) error {
	if r.row.ID != id {
		return sql.ErrNoRows
	}
	r.row = service.QualityDisplayRow{}
	return nil
}
func (r *qualityDisplayRepo) HideArtwork(_ context.Context, id int64) error {
	if id != 85 {
		return sql.ErrNoRows
	}
	r.hidden = true
	return nil
}

// The only group sample belongs to group 42, with public row ID 12.
func (r *qualityDisplayRepo) readable(scope service.QualityTimelineScope) bool {
	r.lastScope = scope
	r.reads++
	return !scope.User || (scope.Kind == "group" && slices.Contains(scope.AllowedGroupIDs, int64(42)))
}
func (r *qualityDisplayRepo) Timeline(_ context.Context, scope service.QualityTimelineScope, before int64, page int) ([]service.QualityTimelineRow, int, error) {
	if !r.readable(scope) || page != 1 {
		return []service.QualityTimelineRow{}, 0, nil
	}
	row := service.QualityTimelineRow{RowID: 12, DisplayName: "sample"}
	if !r.hidden {
		row.Slots = []service.QualityTimelineSlot{{Hour: before - 3600, Count: 1}}
	}
	return []service.QualityTimelineRow{row}, 1, nil
}
func (r *qualityDisplayRepo) TimelinePreview(_ context.Context, scope service.QualityTimelineScope, row, hour int64, index int) (*service.QualityTimelinePreview, error) {
	if !r.readable(scope) || row != 12 || index != 0 || r.hidden {
		return nil, sql.ErrNoRows
	}
	if r.artwork != "" {
		return &service.QualityTimelinePreview{ResultID: 85, Time: time.Unix(hour, 0).UTC(), HTML: r.artwork}, nil
	}
	// Deliberately return a private ID even for readers to exercise the second
	// projection in the service, independent of SQL's CASE expression.
	return &service.QualityTimelinePreview{
		ResultID: 85, Time: time.Unix(hour, 0).UTC(),
		HTML: `<html><body>private-content<svg onload="privateEvent()"><script>privateScript()</script><circle r="4"/></svg></body></html>`,
	}, nil
}

type qualityDisplayGroups struct {
	userID  int64
	allowed []service.Group
	err     error
}

func (g *qualityDisplayGroups) GetAvailableGroups(_ context.Context, userID int64) ([]service.Group, error) {
	g.userID = userID
	return g.allowed, g.err
}

type qualityDisplayFixture struct {
	router *gin.Engine
	repo   *qualityDisplayRepo
	groups *qualityDisplayGroups
	userID int64
	role   string
}

const (
	qualityAdminPath  = "/api/v1/admin/model-quality"
	qualityReaderPath = "/api/v1/model-quality"
)

func newQualityDisplayFixture(t *testing.T) *qualityDisplayFixture {
	t.Helper()
	gin.SetMode(gin.TestMode)
	f := &qualityDisplayFixture{
		router: gin.New(), repo: &qualityDisplayRepo{}, userID: 23, role: service.RoleAdmin,
		groups: &qualityDisplayGroups{allowed: []service.Group{{ID: 42}}},
	}
	svc := service.NewModelQualityService(f.repo, nil, nil, nil)
	t.Cleanup(svc.Stop)
	h := NewModelQualityHandler(svc, nil)
	h.groups = f.groups
	f.router.Use(func(c *gin.Context) {
		if f.userID != 0 {
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: f.userID})
			c.Set(string(middleware.ContextKeyUserRole), f.role)
		}
		c.Next()
	})
	admin := f.router.Group(qualityAdminPath, h.Guard)
	admin.GET("/enabled", h.Enabled)
	admin.PUT("/enabled", h.SetEnabled)
	admin.GET("/display-rows", h.DisplayRows)
	admin.POST("/display-rows", h.SaveDisplayRow)
	admin.PUT("/display-rows/:id", h.SaveDisplayRow)
	admin.DELETE("/display-rows/:id", h.DeleteDisplayRow)
	admin.GET("/timeline", h.Timeline)
	admin.GET("/timeline/preview", h.Preview)
	admin.DELETE("/timeline/artworks/:id", h.HideArtwork)
	reader := f.router.Group(qualityReaderPath, h.ReaderGuard)
	reader.GET("/enabled", h.Enabled)
	reader.GET("/timeline", h.UserTimeline)
	reader.GET("/timeline/preview", h.UserPreview)
	return f
}

func (f *qualityDisplayFixture) send(t *testing.T, method, path, body string, status int) json.RawMessage {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	f.router.ServeHTTP(w, req)
	require.Equal(t, status, w.Code, "%s %s: %s", method, path, w.Body.String())
	require.Equal(t, "private, no-store", w.Header().Get("Cache-Control"))
	require.Equal(t, "nosniff", w.Header().Get("X-Content-Type-Options"))
	require.Contains(t, w.Header().Get("Content-Type"), "application/json")
	if strings.HasPrefix(path, qualityReaderPath) {
		for _, field := range []string{"result_id", "account_id", "target_id", "job_id", "private", "internal-error"} {
			require.NotContains(t, w.Body.String(), field)
		}
	}
	var res struct {
		Data json.RawMessage `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
	return res.Data
}

func TestModelQualityDisplayRows(t *testing.T) {
	f := newQualityDisplayFixture(t)
	const path = qualityAdminPath + "/display-rows"
	const create = `{"id":999,"target_id":42,"kind":"group","display_name":"  A  ","sort_order":5,"visible":true}`
	const update = `{"id":999,"target_id":7,"kind":"account","display_name":"B","sort_order":2,"visible":false}`
	f.send(t, "POST", path, create, http.StatusOK)
	require.Equal(t, service.QualityDisplayRow{ID: 12, Kind: "group", TargetID: 42, DisplayName: "A", SortOrder: 5, Visible: true}, f.repo.row)
	f.send(t, "PUT", path+"/12", update, http.StatusOK)
	list := f.send(t, "GET", path, "", http.StatusOK)
	require.JSONEq(t, `[{"id":12,"target_id":7,"kind":"account","display_name":"B","sort_order":2,"visible":false}]`, string(list))
	f.send(t, "PUT", path+"/999", update, http.StatusNotFound)
	f.send(t, "POST", path, `{"kind":"account","target_id":999,"display_name":"missing"}`, http.StatusNotFound)
	for _, bad := range []string{"{", `{"target_id":1,"kind":"other","display_name":"test"}`, `{"target_id":1,"kind":"group","display_name":" "}`, `{"target_id":1,"kind":"account","display_name":"test","sort_order":-1}`} {
		f.send(t, "POST", path, bad, http.StatusBadRequest)
	}
	f.send(t, "PUT", path+"/0", update, http.StatusBadRequest)
	f.send(t, "DELETE", path+"/bad", "", http.StatusBadRequest)
	f.send(t, "DELETE", path+"/12", "", http.StatusOK)
	require.JSONEq(t, "[]", string(f.send(t, "GET", path, "", http.StatusOK)))
	f.send(t, "DELETE", path+"/12", "", http.StatusNotFound)
}

func TestModelQualityDisplayReaderAuthorization(t *testing.T) {
	f := newQualityDisplayFixture(t)
	hour := time.Now().Truncate(time.Hour).Unix() - 3600
	timeline := fmt.Sprintf("%s/timeline?before=%d", qualityReaderPath, hour+3600)
	preview := fmt.Sprintf("%s/timeline/preview?hour=%d&row_id=12", qualityReaderPath, hour)
	const enabled = qualityAdminPath + "/enabled"
	const enable = `{"enabled":true}`
	for _, bad := range []string{"{}", `{"enabled":null}`, `{"enabled":"true"}`} {
		f.send(t, "PUT", enabled, bad, http.StatusBadRequest)
	}
	require.JSONEq(t, `{"enabled":false}`, string(f.send(t, "GET", enabled, "", http.StatusOK)))
	f.role = service.RoleUser
	require.JSONEq(t, `{"enabled":false}`, string(f.send(t, "GET", qualityReaderPath+"/enabled", "", http.StatusOK)))
	f.send(t, "GET", timeline, "", http.StatusForbidden)
	f.send(t, "GET", preview, "", http.StatusForbidden)
	f.send(t, "PUT", enabled, enable, http.StatusForbidden)
	f.send(t, "DELETE", qualityAdminPath+"/timeline/artworks/85", "", http.StatusForbidden)
	require.Zero(t, f.groups.userID)
	require.Zero(t, f.repo.reads)
	f.role = service.RoleAdmin
	f.send(t, "PUT", enabled, enable, http.StatusOK)
	f.role = service.RoleUser
	f.userID = 0
	f.send(t, "GET", timeline, "", http.StatusForbidden)
	f.send(t, "GET", preview, "", http.StatusForbidden)
	f.userID = 23
	f.repo.switchErr = errors.New("internal-error")
	f.send(t, "GET", timeline, "", http.StatusForbidden)
	f.repo.switchErr = nil
	f.groups.err = errors.New("internal-error")
	f.send(t, "GET", preview, "", http.StatusForbidden)
	f.groups.err = nil
	require.Zero(t, f.repo.reads)

	items := f.send(t, "GET", timeline+"&user_id=99&allowed_group_ids=99", "", http.StatusOK)
	require.Equal(t, int64(23), f.groups.userID)
	require.Equal(t, service.QualityTimelineScope{User: true, Kind: "group", AllowedGroupIDs: []int64{42}}, f.repo.lastScope)
	require.JSONEq(t, fmt.Sprintf(`{"items":[{"row_id":12,"display_name":"sample","slots":[{"hour":%d,"count":1}]}],"total":1}`, hour), string(items))
	data := f.send(t, "GET", preview+"&result_id=85&user=false", "", http.StatusOK)
	var sample service.QualityTimelinePreview
	require.NoError(t, json.Unmarshal(data, &sample))
	require.Zero(t, sample.ResultID)
	require.Equal(t, hour, sample.Time.Unix())
	require.Contains(t, sample.HTML, "<circle")
	for _, unsafe := range []string{"<html", "<body", "<script", "onload", "private"} {
		require.NotContains(t, sample.HTML, unsafe)
	}

	// Access must be recomputed on every click, including an old preview URL.
	for _, groups := range [][]service.Group{{{ID: 99}}, nil} {
		f.groups.allowed = groups
		require.JSONEq(t, `{"items":[],"total":0}`, string(f.send(t, "GET", timeline+"&group_id=42", "", http.StatusOK)))
		f.send(t, "GET", preview+"&group_id=42&allowed_group_ids=42", "", http.StatusNotFound)
	}
	f.groups.allowed = []service.Group{{ID: 42}}
	f.role = service.RoleAdmin
	f.send(t, "PUT", enabled, `{"enabled":false}`, http.StatusOK)
	f.send(t, "GET", preview, "", http.StatusForbidden)
}

func TestModelQualityDisplayScopeAndInvalidSamples(t *testing.T) {
	f := newQualityDisplayFixture(t)
	f.repo.enabled = true
	hour := time.Now().Truncate(time.Hour).Unix()
	before := fmt.Sprintf("/timeline?before=%d", hour)
	preview := fmt.Sprintf("/timeline/preview?hour=%d", hour)
	f.send(t, "GET", qualityAdminPath+before+"&kind=bogus", "", http.StatusBadRequest)
	f.role = service.RoleUser
	f.send(t, "GET", qualityReaderPath+before+"&kind=account", "", http.StatusForbidden)
	f.send(t, "GET", qualityReaderPath+preview+"&row_id=12&kind=account", "", http.StatusForbidden)
	for _, path := range []string{
		"/timeline", before + "&page=0", before + "&page=1000001",
		fmt.Sprintf("/timeline?before=%d", hour+1), fmt.Sprintf("/timeline?before=%d", hour-180*3600),
		preview, preview + "&row_id=0", preview + "&row_id=12&index=-1", preview + "&row_id=12&index=1000001",
		fmt.Sprintf("/timeline/preview?hour=%d&row_id=12", hour+4*3600),
	} {
		f.send(t, "GET", qualityReaderPath+path, "", http.StatusBadRequest)
	}
	require.Zero(t, f.repo.reads)
	f.send(t, "GET", qualityReaderPath+preview+"&row_id=99", "", http.StatusNotFound)
	f.send(t, "GET", qualityReaderPath+preview+"&row_id=12&index=1", "", http.StatusNotFound)
}

func TestModelQualityDisplayAdminRemoveArtwork(t *testing.T) {
	f := newQualityDisplayFixture(t)
	admin := qualityAdminPath + "/timeline"
	hour := time.Now().Truncate(time.Hour).Unix() - 3600
	preview := fmt.Sprintf("/timeline/preview?hour=%d&row_id=12", hour)
	f.send(t, "GET", fmt.Sprintf("%s?before=%d&kind=account", admin, hour+3600), "", http.StatusOK)
	require.Equal(t, service.QualityTimelineScope{Kind: "account"}, f.repo.lastScope)
	data := f.send(t, "GET", qualityAdminPath+preview+"&kind=account", "", http.StatusOK)
	require.Contains(t, string(data), `"result_id":85`)
	require.NotContains(t, string(data), "privateScript")
	f.send(t, "DELETE", admin+"/artworks/0", "", http.StatusBadRequest)
	f.send(t, "DELETE", admin+"/artworks/999", "", http.StatusNotFound)
	f.send(t, "DELETE", admin+"/artworks/85", "", http.StatusOK)
	require.True(t, f.repo.hidden)
	f.send(t, "GET", qualityAdminPath+preview+"&kind=account", "", http.StatusNotFound)
	f.repo.enabled = true
	f.role = service.RoleUser
	f.send(t, "GET", qualityReaderPath+preview, "", http.StatusNotFound)
}

// SEERCAT-CUSTOM(model-quality) Originals are available only through the same
// authenticated group selector. Anonymous requests can only get an empty player.
func TestModelQualityDisplayOriginalPlayback(t *testing.T) {
	f := newQualityDisplayFixture(t)
	hour := time.Now().Truncate(time.Hour).Unix() - 3600
	view := fmt.Sprintf("%s/timeline/preview?hour=%d&row_id=12&format=html", qualityReaderPath, hour)
	f.repo.artwork = `<!doctype html><svg><rect/></svg><script>requestAnimationFrame(spin)</script>`
	f.role = service.RoleUser
	f.send(t, "GET", view, "", http.StatusForbidden)
	f.repo.enabled = true
	f.userID = 0
	f.send(t, "GET", view, "", http.StatusForbidden)
	f.userID = 23
	f.send(t, "GET", view+"&kind=account", "", http.StatusForbidden)
	var got service.QualityTimelinePreview
	data := f.send(t, "GET", view, "", http.StatusOK)
	require.NoError(t, json.Unmarshal(data, &got))
	require.Equal(t, f.repo.artwork, got.HTML)
	require.Zero(t, got.ResultID)
	require.True(t, f.repo.lastScope.OriginalHTML)
	f.groups.allowed = nil
	f.send(t, "GET", view+"&allowed_group_ids=42", "", http.StatusNotFound)
	f.role = service.RoleAdmin
	data = f.send(t, "GET", strings.Replace(view, qualityReaderPath, qualityAdminPath, 1)+"&kind=account", "", http.StatusOK)
	require.NoError(t, json.Unmarshal(data, &got))
	require.Equal(t, int64(85), got.ResultID)
	require.Equal(t, f.repo.artwork, got.HTML)
	f.repo.hidden = true
	f.send(t, "GET", view, "", http.StatusNotFound)
}

func TestModelQualityPlayerIsolation(t *testing.T) {
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Header("X-Frame-Options", "DENY")
		c.Header("Content-Security-Policy", "default-src 'self'")
		c.Next()
	})
	h := &ModelQualityHandler{}
	r.GET("/model-quality/player", h.Player)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/model-quality/player?html=unexpected&result_id=123", nil))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "SAMEORIGIN", w.Header().Get("X-Frame-Options"))
	require.Equal(t, "no-referrer", w.Header().Get("Referrer-Policy"))
	require.Equal(t, "off", w.Header().Get("X-DNS-Prefetch-Control"))
	require.Equal(t, "nosniff", w.Header().Get("X-Content-Type-Options"))
	policy := w.Header().Get("Content-Security-Policy")
	for _, rule := range []string{"sandbox allow-scripts;", "default-src 'none'", "script-src 'unsafe-inline'", "connect-src 'none'", "worker-src 'none'", "frame-src 'none'", "frame-ancestors 'self'", "form-action 'none'", "base-uri 'none'"} {
		require.Contains(t, policy, rule)
	}
	page := w.Body.String()
	for _, text := range []string{"allow-same-origin", "allow-top-navigation", "allow-popups", "allow-downloads", "unexpected", "result_id", "unsafe-eval"} {
		require.NotContains(t, policy+page, text)
	}
	require.Contains(t, page, "frame.setAttribute('sandbox', 'allow-scripts')")
	require.Contains(t, page, "frame.srcdoc = html")
	require.Contains(t, page, "location.origin, [channel.port2]")
}

// SEERCAT-CUSTOM(model-quality) Day mode is explicit. Old clients append
// timezone automatically, even when they still expect the four hourly slots.
func TestModelQualityDisplayDay(t *testing.T) {
	f := newQualityDisplayFixture(t)
	loc, err := time.LoadLocation("Asia/Singapore")
	require.NoError(t, err)
	now := time.Now()
	y, m, d := now.In(loc).Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, loc).Unix()
	hour := now.Truncate(time.Hour).Unix()
	list := fmt.Sprintf("/timeline?before=%d&period=day&timezone=Asia%%2FSingapore", today)
	preview := fmt.Sprintf("/timeline/preview?row_id=12&hour=%d&period=day&timezone=Asia%%2FSingapore", today)
	f.send(t, "GET", qualityAdminPath+list+"&kind=account", "", http.StatusOK)
	require.Equal(t, "account", f.repo.lastScope.Kind)
	require.Equal(t, loc.String(), f.repo.lastScope.DayLocation.String())
	f.send(t, "GET", qualityAdminPath+preview, "", http.StatusOK)
	require.Equal(t, loc.String(), f.repo.lastScope.DayLocation.String())
	f.send(t, "GET", fmt.Sprintf("%s/timeline?before=%d&period=day&timezone=UTC", qualityAdminPath, now.UTC().Truncate(24*time.Hour).Unix()), "", http.StatusOK)
	require.Equal(t, time.UTC, f.repo.lastScope.DayLocation)
	active := fmt.Sprintf("/timeline?before=%d&period=active_hour&timezone=Asia%%2FSingapore", hour+3600)
	f.send(t, "GET", qualityAdminPath+active, "", http.StatusOK)
	require.True(t, f.repo.lastScope.ActiveHours)
	require.Nil(t, f.repo.lastScope.DayLocation)
	f.send(t, "GET", fmt.Sprintf("%s/timeline/preview?row_id=12&hour=%d&period=active_hour", qualityAdminPath, hour), "", http.StatusBadRequest)
	for _, params := range []string{"&timezone=Asia%2FSingapore", "&period=hour&timezone=Unknown"} {
		f.send(t, "GET", fmt.Sprintf("%s/timeline?before=%d%s", qualityAdminPath, hour, params), "", http.StatusOK)
		require.Nil(t, f.repo.lastScope.DayLocation)
		require.False(t, f.repo.lastScope.ActiveHours)
		f.send(t, "GET", fmt.Sprintf("%s/timeline/preview?row_id=12&hour=%d%s", qualityAdminPath, hour, params), "", http.StatusOK)
		require.Nil(t, f.repo.lastScope.DayLocation)
	}
	for _, params := range []string{"&period=week", "&period=day", "&period=day&timezone=Local", "&period=day&timezone=No%2FSuchZone", "&period=day&timezone=" + strings.Repeat("A", 101)} {
		f.send(t, "GET", fmt.Sprintf("%s/timeline?before=%d%s", qualityAdminPath, today, params), "", http.StatusBadRequest)
	}
	for _, ts := range []int64{today + 900, today + 86400, today - 7*86400} {
		f.send(t, "GET", fmt.Sprintf("%s/timeline/preview?row_id=12&hour=%d&period=day&timezone=Asia%%2FSingapore", qualityAdminPath, ts), "", http.StatusBadRequest)
	}
	f.role = service.RoleUser
	f.send(t, "GET", qualityReaderPath+list, "", http.StatusForbidden)
	f.repo.enabled = true
	f.send(t, "GET", qualityReaderPath+active, "", http.StatusOK)
	require.True(t, f.repo.lastScope.ActiveHours)
	require.True(t, f.repo.lastScope.User)
	f.send(t, "GET", qualityReaderPath+list, "", http.StatusOK)
	require.True(t, f.repo.lastScope.User)
	require.Equal(t, []int64{42}, f.repo.lastScope.AllowedGroupIDs)
	f.send(t, "GET", qualityReaderPath+preview, "", http.StatusOK)
	f.send(t, "GET", qualityReaderPath+preview+"&kind=account", "", http.StatusForbidden)
	f.groups.allowed = nil
	f.send(t, "GET", qualityReaderPath+preview, "", http.StatusNotFound)
}
