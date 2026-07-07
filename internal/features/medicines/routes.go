package medicines

import "github.com/gin-gonic/gin"

func RegisterRoutes(public *gin.RouterGroup, admin *gin.RouterGroup, h *Handler) {
	public.GET("/medicines", h.List)
	admin.GET("/medicines", h.List)
	admin.POST("/medicines", h.Create)
	admin.PUT("/medicines/:id", h.Update)
	admin.DELETE("/medicines/:id", h.Delete)
}
