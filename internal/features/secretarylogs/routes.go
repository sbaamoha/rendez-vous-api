package secretarylogs

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts the secretary audit log under the doctor-console group.
// r must already have auth + RequireRole(doctor) applied.
func RegisterRoutes(r *gin.RouterGroup, h *Handler) {
	r.GET("/secretary-logs", h.List)
}
