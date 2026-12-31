// SEERCAT-CUSTOM(model-quality) — full administrators only. Never serve generated HTML as a web page.
package admin

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type ModelQualityHandler struct {
	svc    *service.ModelQualityService
	groups qualityGroupAuthorizer
}

func NewModelQualityHandler(svc *service.ModelQualityService, groups *service.APIKeyService) *ModelQualityHandler {
	h := &ModelQualityHandler{svc: svc}
	if groups != nil {
		h.groups = groups
	}
	return h
}

func (h *ModelQualityHandler) Guard(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	role, _ := middleware.GetUserRoleFromContext(c)
	if !ok || subject.UserID <= 0 || role != service.RoleAdmin || adminaccess.RestrictedFromContext(c.Request.Context()) != nil {
		response.Error(c, http.StatusForbidden, "Full administrator access required")
		c.Abort()
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32<<10)
	c.Next()
}

func qualityID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		response.BadRequest(c, "Invalid ID")
		return 0, false
	}
	return id, true
}

func qualityReply(c *gin.Context, value any, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		response.NotFound(c, "Quality task or result unavailable")
		return
	}
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, value)
}

func (h *ModelQualityHandler) Plan(c *gin.Context) {
	var input service.ModelQualityInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "Invalid quality assessment")
		return
	}
	v, err := h.svc.Plan(c.Request.Context(), input)
	qualityReply(c, v, err)
}
func (h *ModelQualityHandler) Create(c *gin.Context) {
	subject, _ := middleware.GetAuthSubjectFromContext(c)
	var input service.ModelQualityInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "Invalid quality assessment")
		return
	}
	v, err := h.svc.Create(c.Request.Context(), subject.UserID, input)
	qualityReply(c, v, err)
}
func (h *ModelQualityHandler) List(c *gin.Context) {
	page, size := response.ParsePagination(c)
	items, total, err := h.svc.List(c.Request.Context(), page, min(size, 100))
	qualityReply(c, gin.H{"items": items, "total": total}, err)
}
func (h *ModelQualityHandler) Get(c *gin.Context) {
	id, ok := qualityID(c)
	if !ok {
		return
	}
	v, err := h.svc.Get(c.Request.Context(), id)
	qualityReply(c, v, err)
}
func (h *ModelQualityHandler) Cancel(c *gin.Context) {
	id, ok := qualityID(c)
	if !ok {
		return
	}
	qualityReply(c, gin.H{}, h.svc.Cancel(c.Request.Context(), id))
}
func (h *ModelQualityHandler) Results(c *gin.Context) {
	id, ok := qualityID(c)
	if !ok {
		return
	}
	v, err := h.svc.Results(c.Request.Context(), id)
	qualityReply(c, v, err)
}
func (h *ModelQualityHandler) Detail(c *gin.Context) {
	id, ok := qualityID(c)
	if !ok {
		return
	}
	v, err := h.svc.Detail(c.Request.Context(), id)
	qualityReply(c, v, err)
}

// SEERCAT-CUSTOM(model-quality) Delete the generated document, not the sample record.
func (h *ModelQualityHandler) DeleteArtwork(c *gin.Context) {
	id, ok := qualityID(c)
	if !ok {
		return
	}
	qualityReply(c, gin.H{"deleted": true}, h.svc.DeleteArtwork(c.Request.Context(), id))
}

func (h *ModelQualityHandler) Rate(c *gin.Context) {
	id, ok := qualityID(c)
	if !ok {
		return
	}
	var input struct {
		Rating string `json:"rating"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "Invalid rating")
		return
	}
	qualityReply(c, gin.H{}, h.svc.Rate(c.Request.Context(), id, input.Rating))
}

// Events is a read-only observer. Disconnects never trigger or repeat probes.
func (h *ModelQualityHandler) Events(c *gin.Context) {
	id, ok := qualityID(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	previous := ""
	for {
		job, err := h.svc.Get(ctx, id)
		if err != nil {
			if !c.Writer.Written() {
				qualityReply(c, nil, err)
			}
			return
		}
		if previous == "" {
			c.Header("Content-Type", "text/event-stream; charset=utf-8")
			c.Header("X-Accel-Buffering", "no")
		}
		data, err := json.Marshal(job)
		if err != nil {
			return
		}
		event := ": keepalive\n\n"
		if previous != string(data) {
			previous = string(data)
			event = "data: " + previous + "\n\n"
		}
		if _, err := c.Writer.WriteString(event); err != nil {
			return
		}
		c.Writer.Flush()
		if job.Status != "running" && job.Status != "queued" {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
