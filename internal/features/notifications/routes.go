package notifications

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts notification endpoints.
// r must have auth middleware applied.
func RegisterRoutes(r *gin.RouterGroup, h *Handler) {
	r.POST("/notifications/device-token", h.RegisterToken)
	r.GET("/notifications", h.List)
	r.POST("/notifications/:id/read", h.MarkRead)
	r.POST("/notifications/read-all", h.MarkAllRead)
}
