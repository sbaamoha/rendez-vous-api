package locations

import (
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

func (h *Handler) ListWilayas(c *gin.Context) {
	list, err := h.svc.ListWilayas()
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, list)
}

func (h *Handler) ListCommunes(c *gin.Context) {
	wilayaIDStr := c.Query("wilaya_id")
	if wilayaIDStr == "" {
		response.BadRequest(c, "wilaya_id query parameter is required")
		return
	}

	wilayaID, err := strconv.ParseUint(wilayaIDStr, 10, 64)
	if err != nil || wilayaID == 0 {
		response.BadRequest(c, "invalid wilaya_id")
		return
	}

	list, err := h.svc.ListCommunes(uint(wilayaID))
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, list)
}
