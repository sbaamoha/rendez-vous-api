package familymembers

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sba/rendez-vous-api/internal/shared/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) List(c *gin.Context) {
	patientID := c.MustGet("user_id").(uint)
	members, err := h.svc.List(patientID)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, members)
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	patientID := c.MustGet("user_id").(uint)
	member, err := h.svc.Create(patientID, req)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Created(c, member)
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.BadRequest(c, "invalid family member id")
		return
	}
	patientID := c.MustGet("user_id").(uint)
	if err := h.svc.Delete(uint(id), patientID); err != nil {
		if errors.Is(err, ErrNotFound) {
			response.NotFound(c, "family member not found")
			return
		}
		response.InternalError(c)
		return
	}
	response.OK(c, gin.H{"message": "deleted"})
}
