package chronicdiseases

import "github.com/gin-gonic/gin"

func RegisterRoutes(public *gin.RouterGroup, admin *gin.RouterGroup, h *Handler) {
	public.GET("/chronic-diseases", h.List)
	admin.GET("/chronic-diseases", h.List)
	admin.POST("/chronic-diseases", h.Create)
	admin.PUT("/chronic-diseases/:id", h.Update)
	admin.DELETE("/chronic-diseases/:id", h.Delete)
}
