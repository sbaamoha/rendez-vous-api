package doctors

import "github.com/gin-gonic/gin"

// RegisterPublicRoutes registers unauthenticated marketplace endpoints.
// most-visited and highest-rated must be registered BEFORE /:id to avoid capture.
func RegisterPublicRoutes(r *gin.RouterGroup, h *Handler) {
	r.GET("/doctors/most-visited", h.MostVisited)
	r.GET("/doctors/highest-rated", h.HighestRated)
	r.GET("/doctors", h.List)
	r.GET("/doctors/:id", h.Get)
}

// RegisterAdminRoutes registers admin-only doctor management endpoints.
func RegisterAdminRoutes(admin *gin.RouterGroup, h *Handler) {
	admin.GET("/doctors", h.AdminListDoctors)
	admin.GET("/doctors/:id", h.AdminGetDoctor)
	admin.POST("/doctors", h.AdminCreateDoctor)
	admin.POST("/doctors/:id/notify-upload-documents", h.AdminNotifyUploadDocuments)
	admin.PUT("/doctors/:id/verify", h.AdminVerifyDoctor)
	admin.PUT("/doctors/:id/reject", h.AdminRejectDoctor)
	admin.PUT("/doctors/:id/activate", h.AdminActivateDoctor)
	admin.PUT("/doctors/:id/toggle-verify", h.AdminToggleVerify)
	admin.PUT("/doctors/:id/toggle-active", h.AdminToggleActive)
}

// RegisterConsoleRoutes registers doctor-console endpoints.
// The router group must already have auth + role middleware applied.
func RegisterConsoleRoutes(console *gin.RouterGroup, h *Handler) {
	console.GET("/profile", h.GetProfile)
	console.PUT("/profile", h.UpdateProfile)
	console.PUT("/clinic", h.UpdateClinic)
	console.PUT("/clinic/photo", h.UploadClinicPhoto)
	console.GET("/catalog", h.GetCatalog)
	console.PUT("/catalog", h.UpdateCatalog)
	console.GET("/secretaries", h.ListSecretaries)
	console.POST("/secretaries", h.AddSecretary)
	console.DELETE("/secretaries/:id", h.RemoveSecretary)
}
