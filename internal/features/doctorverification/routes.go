package doctorverification

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts doctor verification document endpoints.
// r must already have auth + RequireRole(doctor) applied.
func RegisterRoutes(r gin.IRouter, h *Handler) {
	r.GET("/verification-documents", h.List)
	r.POST("/verification-documents", h.Upload)
	r.DELETE("/verification-documents/:id", h.Delete)
}
