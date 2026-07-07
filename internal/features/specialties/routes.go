package specialties

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.RouterGroup, h *Handler) {
	r.GET("/specialties", h.List)
}

func RegisterAdminRoutes(admin *gin.RouterGroup, h *Handler) {
	admin.GET("/specialties", h.List)
	admin.POST("/specialties", h.Create)
	admin.PUT("/specialties/:id", h.Update)
	admin.DELETE("/specialties/:id", h.Delete)
}
