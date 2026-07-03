package vacations

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts vacation endpoints.
// r must have auth + RequireRole(doctor, secretary) middleware.
func RegisterRoutes(r *gin.RouterGroup, h *Handler) {
	r.GET("/vacations", h.List)
	r.POST("/vacations/preview", h.Preview)
	r.POST("/vacations", h.Create)
	r.POST("/vacations/:id/cancel", h.Cancel)
}
