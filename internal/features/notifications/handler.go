package notifications

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sba/rendez-vous-api/internal/shared/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterToken(c *gin.Context) {
	var req RegisterTokenReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	userID := c.MustGet("user_id").(uint)
	if err := h.svc.RegisterToken(userID, req); err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, gin.H{"message": "token registered"})
}

func (h *Handler) List(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	items, total, err := h.svc.List(userID, page, limit)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Paginated(c, items, total, page, limit)
}

func (h *Handler) MarkRead(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	userID := c.MustGet("user_id").(uint)
	if err := h.svc.MarkRead(uint(id), userID); err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, gin.H{"message": "marked as read"})
}

func (h *Handler) MarkAllRead(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	if err := h.svc.MarkAllRead(userID); err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, gin.H{"message": "all notifications marked as read"})
}
