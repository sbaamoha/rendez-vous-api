package secretarylogs

import (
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

func (h *Handler) List(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	doc, err := h.docRepo.FindByUserID(userID)
	if err != nil {
		response.InternalError(c)
		return
	}

	f := ListFilters{
		Action:     c.Query("action"),
		EntityType: c.Query("entity_type"),
	}
	if sid := c.Query("secretary_user_id"); sid != "" {
		v, _ := strconv.ParseUint(sid, 10, 64)
		f.SecretaryUserID = uint(v)
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	logs, total, err := h.svc.List(doc.ID, f, page, limit)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Paginated(c, logs, total, page, limit)
}
