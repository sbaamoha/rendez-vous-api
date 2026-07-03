package appointments

import "github.com/gin-gonic/gin"

// RegisterPatientRoutes mounts patient-facing appointment endpoints.
// r must already have auth + RequireRole(patient) applied.
func RegisterPatientRoutes(r *gin.RouterGroup, h *Handler) {
	r.POST("/appointments/request", h.RequestAppointment)
	r.GET("/appointments/my", h.MyAppointments)
	r.GET("/appointments/:id", h.GetAppointment)
	r.POST("/appointments/:id/cancel", h.CancelByPatient)
	r.POST("/appointments/:id/accept-reschedule", h.AcceptReschedule)
	r.POST("/appointments/:id/reject-reschedule", h.RejectReschedule)
}

// RegisterConsoleRoutes mounts doctor-console appointment endpoints.
// r must already have auth + RequireRole(doctor, secretary) applied.
func RegisterConsoleRoutes(r *gin.RouterGroup, h *Handler) {
	r.GET("/appointments", h.ListConsoleAppointments)
	r.GET("/appointments/:id", h.GetConsoleAppointment)
	r.POST("/appointments/:id/approve", h.Approve)
	r.POST("/appointments/:id/reject", h.Reject)
	r.POST("/appointments/:id/reschedule", h.Reschedule)
	r.POST("/appointments/:id/complete", h.Complete)
	r.POST("/appointments/:id/no-show", h.NoShow)
	r.POST("/appointments/:id/cancel", h.CancelByDoctor)
	r.POST("/appointments/:id/send-ready", h.SendReady)
}
