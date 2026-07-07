package clinics

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sba/rendez-vous-api/internal/shared/response"
	"gorm.io/gorm"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) AdminList(c *gin.Context) {
	page := 1
	limit := 20
	if v, err := strconv.Atoi(c.DefaultQuery("page", "1")); err == nil && v > 0 {
		page = v
	}
	if v, err := strconv.Atoi(c.DefaultQuery("limit", "20")); err == nil && v > 0 {
		limit = v
	}

	list, total, err := h.svc.AdminList(c.Query("search"), page, limit)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Paginated(c, list, total, page, limit)
}

func (h *Handler) AdminGet(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.BadRequest(c, "invalid clinic id")
		return
	}
	detail, err := h.svc.AdminGetByID(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, "clinic not found")
		} else {
			response.InternalError(c)
		}
		return
	}
	response.OK(c, detail)
}
