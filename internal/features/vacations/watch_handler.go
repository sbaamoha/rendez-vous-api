package vacations

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sba/rendez-vous-api/internal/shared/response"
)

func parseDoctorIDParam(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.BadRequest(c, "invalid doctor id")
		return 0, false
	}
	return uint(id), true
}

func mapWatchErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		response.NotFound(c, err.Error())
	case errors.Is(err, ErrNotOnVacation):
		response.BadRequest(c, err.Error())
	case errors.Is(err, ErrAlreadyWatching):
		response.Conflict(c, err.Error())
	case errors.Is(err, ErrNotWatching):
		response.NotFound(c, err.Error())
	default:
		response.InternalError(c)
	}
}

// RegisterPatientRoutes mounts patient vacation-watch endpoints.
func RegisterPatientRoutes(patient *gin.RouterGroup, h *Handler) {
	patient.GET("/doctors/:id/vacation-watch", h.GetVacationWatch)
	patient.POST("/doctors/:id/vacation-watch", h.SubscribeVacationWatch)
	patient.DELETE("/doctors/:id/vacation-watch", h.UnsubscribeVacationWatch)
}

func (h *Handler) GetVacationWatch(c *gin.Context) {
	doctorID, ok := parseDoctorIDParam(c)
	if !ok {
		return
	}
	patientID := c.MustGet("user_id").(uint)
	watching, err := h.svc.WatchStatus(patientID, doctorID)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, gin.H{"watching": watching})
}

func (h *Handler) SubscribeVacationWatch(c *gin.Context) {
	doctorID, ok := parseDoctorIDParam(c)
	if !ok {
		return
	}
	patientID := c.MustGet("user_id").(uint)
	if err := h.svc.SubscribeWatch(patientID, doctorID); err != nil {
		mapWatchErr(c, err)
		return
	}
	response.Created(c, gin.H{"watching": true})
}

func (h *Handler) UnsubscribeVacationWatch(c *gin.Context) {
	doctorID, ok := parseDoctorIDParam(c)
	if !ok {
		return
	}
	patientID := c.MustGet("user_id").(uint)
	if err := h.svc.UnsubscribeWatch(patientID, doctorID); err != nil {
		mapWatchErr(c, err)
		return
	}
	response.OK(c, gin.H{"watching": false})
}
