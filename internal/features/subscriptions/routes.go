package subscriptions

import "github.com/gin-gonic/gin"

// RegisterConsoleRoutes mounts the doctor subscription endpoint.
// console must have auth + doctor role middleware.
func RegisterConsoleRoutes(console *gin.RouterGroup, h *Handler) {
	console.GET("/subscription", h.GetSubscription)
}

// RegisterAdminRoutes mounts admin subscription-plan endpoints.
// admin must have auth + admin role middleware.
func RegisterAdminRoutes(admin *gin.RouterGroup, h *Handler) {
	admin.GET("/subscription-plans", h.ListPlans)
	admin.POST("/subscription-plans", h.CreatePlan)
	admin.PUT("/subscription-plans/:id", h.UpdatePlan)
	admin.POST("/doctors/:id/subscription", h.AssignSubscription)
}
