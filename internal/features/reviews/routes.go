package reviews

import "github.com/gin-gonic/gin"

// RegisterPatientRoutes mounts the review creation endpoint.
// patient must have auth + patient role middleware.
func RegisterPatientRoutes(patient *gin.RouterGroup, h *Handler) {
	patient.POST("/appointments/:id/review", h.CreateReview)
}

// RegisterPublicRoutes mounts public doctor review listing.
func RegisterPublicRoutes(r *gin.RouterGroup, h *Handler) {
	r.GET("/doctors/:id/reviews", h.ListDoctorReviews)
}
