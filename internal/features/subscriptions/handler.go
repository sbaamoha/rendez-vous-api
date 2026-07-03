package subscriptions

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sba/rendez-vous-api/internal/features/doctors"
	"github.com/sba/rendez-vous-api/internal/shared/response"
)

type Handler struct {
	svc     *Service
	docRepo *doctors.Repository
}

func NewHandler(svc *Service, docRepo *doctors.Repository) *Handler {
	return &Handler{svc: svc, docRepo: docRepo}
}

// GET /doctor-console/subscription
func (h *Handler) GetSubscription(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	doc, err := h.docRepo.FindByUserID(userID)
	if err != nil {
		response.NotFound(c, "doctor profile not found")
		return
	}
	sub, err := h.svc.GetCurrentSubscription(doc.ID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.NotFound(c, "no active subscription")
			return
		}
		response.InternalError(c)
		return
	}
	response.OK(c, sub)
}

// GET /admin/subscription-plans
func (h *Handler) ListPlans(c *gin.Context) {
	plans, err := h.svc.ListPlans(false)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, plans)
}

// POST /admin/subscription-plans
func (h *Handler) CreatePlan(c *gin.Context) {
	var req CreatePlanReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	plan, err := h.svc.CreatePlan(req)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Created(c, plan)
}

// PUT /admin/subscription-plans/:id
func (h *Handler) UpdatePlan(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	var req UpdatePlanReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	plan, err := h.svc.UpdatePlan(uint(id), req)
	if err != nil {
		if errors.Is(err, ErrPlanNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c)
		return
	}
	response.OK(c, plan)
}

// POST /admin/doctors/:id/subscription
func (h *Handler) AssignSubscription(c *gin.Context) {
	doctorID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid doctor id")
		return
	}
	var req AssignSubscriptionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	sub, err := h.svc.AssignSubscription(uint(doctorID), req)
	if err != nil {
		if errors.Is(err, ErrPlanNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.BadRequest(c, err.Error())
		return
	}
	response.Created(c, sub)
}
