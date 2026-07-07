package documents

import "github.com/gin-gonic/gin"

// RegisterPatientRoutes mounts patient document endpoints.
// r must already have auth + RequireRole(patient) applied.
func RegisterPatientRoutes(r *gin.RouterGroup, h *Handler) {
	r.GET("/patient/documents", h.List)
	r.POST("/patient/documents", h.Upload)
	r.DELETE("/patient/documents/:id", h.Delete)
}

// RegisterConsoleRoutes mounts doctor-console document endpoints.
// r must already have auth + RequireRole(doctor, secretary) applied.
func RegisterConsoleRoutes(r *gin.RouterGroup, h *Handler) {
	r.GET("/patients/:patient_id/documents", h.ListForDoctor)
}
