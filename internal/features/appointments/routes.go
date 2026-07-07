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
	r.POST("/appointments/:id/request-reschedule", h.PatientRequestReschedule)
	r.POST("/appointments/:id/share-consent", h.ShareConsent)
	r.POST("/appointments/:id/revoke-consent", h.RevokeConsent)
}

// RegisterConsoleRoutes mounts doctor-console appointment endpoints.
// r must already have auth + RequireRole(doctor, secretary) applied.
func RegisterConsoleRoutes(r *gin.RouterGroup, h *Handler) {
	r.GET("/stats", h.GetConsoleStats)
	r.GET("/appointments", h.ListConsoleAppointments)
	r.POST("/appointments/create", h.CreateManual)
	r.GET("/appointments/:id", h.GetConsoleAppointment)
	r.POST("/appointments/:id/approve", h.Approve)
	r.POST("/appointments/:id/reject", h.Reject)
	r.POST("/appointments/:id/reschedule", h.Reschedule)
	r.POST("/appointments/:id/complete", h.Complete)
	r.POST("/appointments/:id/no-show", h.NoShow)
	r.POST("/appointments/:id/cancel", h.CancelByDoctor)
	r.POST("/appointments/:id/send-ready", h.SendReady)
	r.GET("/patients", h.SearchPatients)
}

// RegisterPublicRoutes mounts the public available-slots endpoint.
// r should be the /doctors group with no auth middleware.
func RegisterPublicRoutes(r *gin.RouterGroup, h *Handler) {
	r.GET("/:id/available-slots", h.PublicAvailableSlots)
	r.GET("/:id/day-availability", h.PublicDayAvailability)
}
