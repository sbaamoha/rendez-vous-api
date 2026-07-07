package clinics

import "github.com/gin-gonic/gin"

func RegisterAdminRoutes(admin *gin.RouterGroup, h *Handler) {
	admin.GET("/clinics", h.AdminList)
	admin.GET("/clinics/:id", h.AdminGet)
}
