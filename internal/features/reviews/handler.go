package reviews

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sba/rendez-vous-api/internal/shared/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// POST /appointments/:id/review
func (h *Handler) CreateReview(c *gin.Context) {
	apptID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid appointment id")
		return
	}
	var req CreateReviewReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	patientID := c.MustGet("user_id").(uint)
	rev, err := h.svc.Create(patientID, uint(apptID), req)
	if err != nil {
		switch {
		case errors.Is(err, ErrNotYourAppt):
			response.Forbidden(c, err.Error())
		case errors.Is(err, ErrNotCompleted), errors.Is(err, ErrAlreadyReviewed):
			response.BadRequest(c, err.Error())
		default:
			response.BadRequest(c, err.Error())
		}
		return
	}
	response.Created(c, rev)
}

// GET /doctors/:id/reviews
func (h *Handler) ListDoctorReviews(c *gin.Context) {
	doctorID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid doctor id")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	items, total, err := h.svc.ListByDoctor(uint(doctorID), page, limit)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Paginated(c, items, total, page, limit)
}
