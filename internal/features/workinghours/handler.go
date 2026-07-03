package workinghours

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/sba/rendez-vous-api/internal/features/doctors"
	"github.com/sba/rendez-vous-api/internal/shared/response"
)

type Handler struct {
	svc        *Service
	doctorRepo *doctors.Repository
}

func NewHandler(svc *Service, doctorRepo *doctors.Repository) *Handler {
	return &Handler{svc: svc, doctorRepo: doctorRepo}
}

func (h *Handler) Get(c *gin.Context) {
	doc, err := h.resolveDoctor(c)
	if err != nil {
		response.InternalError(c)
		return
	}
	list, err := h.svc.Get(doc.ID)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, list)
}

func (h *Handler) Replace(c *gin.Context) {
	doc, err := h.resolveDoctor(c)
	if err != nil {
		response.InternalError(c)
		return
	}

	var req ReplaceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	list, err := h.svc.Replace(doc.ID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidDayOfWeek),
			errors.Is(err, ErrInvalidTimeFormat),
			errors.Is(err, ErrEndBeforeStart),
			errors.Is(err, ErrOverlappingShifts):
			response.BadRequest(c, err.Error())
		default:
			response.InternalError(c)
		}
		return
	}
	response.OK(c, list)
}

func (h *Handler) resolveDoctor(c *gin.Context) (*doctors.Doctor, error) {
	userID := c.MustGet("user_id").(uint)
	return h.doctorRepo.FindByUserID(userID)
}
