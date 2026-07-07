package medicalprofile

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts patient medical-profile endpoints.
// r must already have auth + RequireRole(patient) applied.
func RegisterRoutes(r *gin.RouterGroup, h *Handler) {
	r.GET("/patient/medical-profile", h.Get)
	r.PUT("/patient/medical-profile", h.Update)
}

// RegisterConsoleRoutes mounts doctor-console patient medical record endpoints.
// r must already have auth + RequireRole(doctor, secretary) applied.
func RegisterConsoleRoutes(r *gin.RouterGroup, h *Handler) {
	r.GET("/patients/:patient_id/medical-profile", h.GetForDoctor)
}
