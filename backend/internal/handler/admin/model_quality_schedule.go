// SEERCAT-CUSTOM(model-quality) — schedules are managed only behind the full admin guard.
package admin

import (
	"net/http"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func (h *ModelQualityHandler) Schedules(c *gin.Context) {
	rows, err := h.svc.Schedules(c.Request.Context())
	qualityReply(c, rows, err)
}
func (h *ModelQualityHandler) PlanSchedule(c *gin.Context) {
	var p service.QualitySchedule
	if err := c.ShouldBindJSON(&p); err != nil {
		response.BadRequest(c, "Invalid schedule")
		return
	}
	plan, err := h.svc.PlanSchedule(c.Request.Context(), p)
	qualityReply(c, plan, err)
}
func (h *ModelQualityHandler) SaveSchedule(c *gin.Context) {
	var p service.QualitySchedule
	if err := c.ShouldBindJSON(&p); err != nil {
		response.BadRequest(c, "Invalid schedule")
		return
	}
	p.ID = 0
	if c.Request.Method == http.MethodPut {
		id, ok := qualityID(c)
		if !ok {
			return
		}
		p.ID = id
	}
	subject, _ := middleware.GetAuthSubjectFromContext(c)
	saved, err := h.svc.SaveSchedule(c.Request.Context(), subject.UserID, p)
	qualityReply(c, saved, err)
}
func (h *ModelQualityHandler) DisableSchedule(c *gin.Context) {
	id, ok := qualityID(c)
	if !ok {
		return
	}
	var input struct {
		Revision int64 `json:"revision"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || input.Revision <= 0 {
		response.BadRequest(c, "Invalid revision")
		return
	}
	qualityReply(c, gin.H{}, h.svc.DisableSchedule(c.Request.Context(), id, input.Revision))
}
func (h *ModelQualityHandler) DeleteSchedule(c *gin.Context) {
	id, ok := qualityID(c)
	if !ok {
		return
	}
	revision, err := strconv.ParseInt(c.Query("revision"), 10, 64)
	if err != nil || revision <= 0 {
		response.BadRequest(c, "Invalid revision")
		return
	}
	qualityReply(c, gin.H{}, h.svc.DeleteSchedule(c.Request.Context(), id, revision))
}
