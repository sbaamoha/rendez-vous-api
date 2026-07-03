package locations

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.RouterGroup, h *Handler) {
	r.GET("/wilayas", h.ListWilayas)
	r.GET("/communes", h.ListCommunes)
}
