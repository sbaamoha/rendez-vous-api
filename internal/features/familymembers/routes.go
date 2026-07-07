package familymembers

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts patient family-member endpoints.
// r must already have auth + RequireRole(patient) applied.
func RegisterRoutes(r *gin.RouterGroup, h *Handler) {
	r.GET("/patient/family-members", h.List)
	r.POST("/patient/family-members", h.Create)
	r.DELETE("/patient/family-members/:id", h.Delete)
}
