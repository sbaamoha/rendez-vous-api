package doctors

import "github.com/gin-gonic/gin"

// RegisterPublicRoutes registers unauthenticated marketplace endpoints.
func RegisterPublicRoutes(r *gin.RouterGroup, h *Handler) {
	r.GET("/doctors", h.List)
	r.GET("/doctors/:id", h.Get)
}

// RegisterConsoleRoutes registers doctor-console endpoints.
// The router group must already have auth + role middleware applied.
func RegisterConsoleRoutes(console *gin.RouterGroup, h *Handler) {
	console.GET("/profile", h.GetProfile)
	console.PUT("/profile", h.UpdateProfile)
	console.PUT("/clinic", h.UpdateClinic)
	console.GET("/secretaries", h.ListSecretaries)
	console.POST("/secretaries", h.AddSecretary)
	console.DELETE("/secretaries/:id", h.RemoveSecretary)
}
