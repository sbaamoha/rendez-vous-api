package clinicpatients

import "github.com/gin-gonic/gin"

func RegisterConsoleRoutes(r *gin.RouterGroup, h *Handler) {
	r.GET("/clinic-patients", h.List)
	r.POST("/clinic-patients", h.Create)
	r.GET("/clinic-patients/:id", h.Get)
	r.PUT("/clinic-patients/:id", h.Update)
}
