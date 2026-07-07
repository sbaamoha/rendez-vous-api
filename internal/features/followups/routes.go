package followups

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts follow-up endpoints.
// r must have auth + RequireRole(doctor, secretary) middleware.
func RegisterRoutes(r *gin.RouterGroup, h *Handler) {
	r.GET("/follow-ups", h.List)
	r.GET("/follow-ups/:id", h.Get)
	r.POST("/follow-ups", h.Create)
	r.PUT("/follow-ups/:id", h.Update)
	r.POST("/follow-ups/:id/reserve-appointment", h.ReserveAppointment)
	r.POST("/follow-ups/:id/complete", h.Complete)
	r.POST("/follow-ups/:id/cancel", h.Cancel)

	// File attachment endpoints
	r.GET("/follow-ups/:id/files", h.ListFiles)
	r.POST("/follow-ups/:id/files", h.UploadFile)
	r.DELETE("/follow-ups/:id/files/:file_id", h.DeleteFile)
}
