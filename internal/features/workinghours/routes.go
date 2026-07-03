package workinghours

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts working-hours endpoints onto the provided group.
// The group must already have auth + role middleware applied.
func RegisterRoutes(r *gin.RouterGroup, h *Handler) {
	r.GET("/working-hours", h.Get)
	r.PUT("/working-hours", h.Replace)
}
