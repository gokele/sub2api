// SEERCAT-CUSTOM(model-quality) — the logged-in reader has only a group projection.
package admin

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type qualityGroupAuthorizer interface {
	GetAvailableGroups(context.Context, int64) ([]service.Group, error)
}

func (h *ModelQualityHandler) DisplayRows(c *gin.Context) {
	rows, err := h.svc.DisplayRows(c.Request.Context())
	qualityReply(c, rows, err)
}
func (h *ModelQualityHandler) SaveDisplayRow(c *gin.Context) {
	var row service.QualityDisplayRow
	if err := c.ShouldBindJSON(&row); err != nil {
		response.BadRequest(c, "Invalid display row")
		return
	}
	// Only the route may choose the row being edited.
	row.ID = 0
	if c.Request.Method == http.MethodPut {
		id, ok := qualityID(c)
		if !ok {
			return
		}
		row.ID = id
	}
	out, err := h.svc.SaveDisplayRow(c.Request.Context(), row)
	qualityReply(c, out, err)
}
func (h *ModelQualityHandler) DeleteDisplayRow(c *gin.Context) {
	id, ok := qualityID(c)
	if !ok {
		return
	}
	qualityReply(c, gin.H{}, h.svc.DeleteDisplayRow(c.Request.Context(), id))
}
func (h *ModelQualityHandler) HideArtwork(c *gin.Context) {
	id, ok := qualityID(c)
	if !ok {
		return
	}
	qualityReply(c, gin.H{}, h.svc.HideArtwork(c.Request.Context(), id))
}
func (h *ModelQualityHandler) Enabled(c *gin.Context) {
	enabled, err := h.svc.TimelineEnabled(c.Request.Context())
	qualityReply(c, gin.H{"enabled": enabled}, err)
}
func (h *ModelQualityHandler) SetEnabled(c *gin.Context) {
	var input struct {
		Enabled *bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || input.Enabled == nil {
		response.BadRequest(c, "Expected enabled")
		return
	}
	qualityReply(c, gin.H{"enabled": *input.Enabled}, h.svc.SetTimelineEnabled(c.Request.Context(), *input.Enabled))
}

func (h *ModelQualityHandler) ReaderGuard(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	if subject, ok := middleware.GetAuthSubjectFromContext(c); !ok || subject.UserID < 1 {
		response.Forbidden(c, "Sign in required")
		c.Abort()
		return
	}
	c.Next()
}

// Pick the audience from the registered handler, never from request data.
// Recheck both the switch and current subscription rights on each preview.
func (h *ModelQualityHandler) scope(c *gin.Context, user bool) (service.QualityTimelineScope, bool) {
	var scope service.QualityTimelineScope
	if !user {
		scope.Kind = c.DefaultQuery("kind", "group")
		if scope.Kind != "account" && scope.Kind != "group" {
			response.BadRequest(c, "Invalid timeline")
			return scope, false
		}
		return scope, true
	}
	scope.Kind, scope.User = "group", true
	ctx := c.Request.Context()
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID < 1 || c.DefaultQuery("kind", "group") != "group" || h.groups == nil {
		response.Forbidden(c, "Group timeline unavailable")
		return scope, false
	}
	enabled, err := h.svc.TimelineEnabled(ctx)
	if err != nil || !enabled {
		response.Forbidden(c, "Group timeline unavailable")
		return scope, false
	}
	groups, err := h.groups.GetAvailableGroups(ctx, subject.UserID)
	if err != nil {
		response.Forbidden(c, "Group timeline unavailable")
		return scope, false
	}
	for _, g := range groups {
		scope.AllowedGroupIDs = append(scope.AllowedGroupIDs, g.ID)
	}
	return scope, true
}

// SEERCAT-CUSTOM(model-quality) Legacy clients send timezone for every GET.
// Only period=day opts into calendar boundaries.
func qualityTime(c *gin.Context, name string, scope *service.QualityTimelineScope) (int64, bool) {
	ts, err := strconv.ParseInt(c.Query(name), 10, 64)
	now := time.Now()
	period := c.DefaultQuery("period", "hour")
	switch period {
	case "hour", "active_hour":
		if period == "active_hour" {
			if name != "before" {
				break
			}
			scope.ActiveHours = true
		}
		if err == nil && ts%900 == 0 && ts >= now.Unix()-172*3600 && ts <= now.Unix()+2*3600 {
			return ts, true
		}
	case "day":
		zone := c.Query("timezone")
		if err != nil || zone == "" || zone == "Local" || len(zone) > 100 {
			break
		}
		location, loadErr := time.LoadLocation(zone)
		if loadErr != nil {
			break
		}
		scope.DayLocation = location
		if ts >= scope.DayStart(now, -6).Unix() && ts <= scope.DayStart(now, 0).Unix() &&
			ts == scope.DayStart(time.Unix(ts, 0), 0).Unix() {
			return ts, true
		}
	}
	response.BadRequest(c, "Invalid timeline period, timezone or boundary")
	return 0, false
}
func (h *ModelQualityHandler) Timeline(c *gin.Context)     { h.readTimeline(c, false) }
func (h *ModelQualityHandler) UserTimeline(c *gin.Context) { h.readTimeline(c, true) }
func (h *ModelQualityHandler) readTimeline(c *gin.Context, user bool) {
	scope, ok := h.scope(c, user)
	if !ok {
		return
	}
	before, ok := qualityTime(c, "before", &scope)
	if !ok {
		return
	}
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 || page > 1000000 {
		response.BadRequest(c, "Invalid timeline page")
		return
	}
	rows, total, err := h.svc.Timeline(c.Request.Context(), scope, before, page)
	qualityReply(c, gin.H{"items": rows, "total": total}, err)
}
func (h *ModelQualityHandler) Preview(c *gin.Context)     { h.readPreview(c, false) }
func (h *ModelQualityHandler) UserPreview(c *gin.Context) { h.readPreview(c, true) }
func (h *ModelQualityHandler) readPreview(c *gin.Context, user bool) {
	scope, ok := h.scope(c, user)
	if !ok {
		return
	}
	hour, ok := qualityTime(c, "hour", &scope)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(c.Query("row_id"), 10, 64)
	index, idxErr := strconv.Atoi(c.DefaultQuery("index", "0"))
	if err != nil || id < 1 || idxErr != nil || index < 0 || index > 1000000 {
		response.BadRequest(c, "Invalid sample")
		return
	}
	// SEERCAT-CUSTOM(model-quality) Only the format varies. The same scoped
	// query authorizes access and the transport remains private JSON.
	scope.OriginalHTML = c.Query("format") == "html"
	v, err := h.svc.TimelinePreview(c.Request.Context(), scope, id, hour, index)
	qualityReply(c, v, err)
}
