package analytics

import (
	"github.com/gin-gonic/gin"
	"github.com/sba/rendez-vous-api/internal/shared/response"
	"gorm.io/gorm"
)

type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler {
	return &Handler{db: db}
}

type usersStats struct {
	Total       int64 `json:"total"`
	Patients    int64 `json:"patients"`
	Doctors     int64 `json:"doctors"`
	Secretaries int64 `json:"secretaries"`
}

type doctorsStats struct {
	Total    int64 `json:"total"`
	Active   int64 `json:"active"`
	Verified int64 `json:"verified"`
	Pending  int64 `json:"pending"`
}

type appointmentsStats struct {
	Total     int64 `json:"total"`
	Pending   int64 `json:"pending"`
	Approved  int64 `json:"approved"`
	Completed int64 `json:"completed"`
	Terminal  int64 `json:"terminal"` // cancelled + no_show + rejected
}

type AnalyticsResponse struct {
	Users               usersStats        `json:"users"`
	Doctors             doctorsStats      `json:"doctors"`
	Appointments        appointmentsStats `json:"appointments"`
	ActiveSubscriptions int64             `json:"active_subscriptions"`
	Specialties         int64             `json:"specialties"`
}

func (h *Handler) GetAnalytics(c *gin.Context) {
	var resp AnalyticsResponse

	h.db.Table("users").Where("deleted_at IS NULL").Count(&resp.Users.Total)
	h.db.Table("users").Where("role = ? AND deleted_at IS NULL", "patient").Count(&resp.Users.Patients)
	h.db.Table("users").Where("role = ? AND deleted_at IS NULL", "doctor").Count(&resp.Users.Doctors)
	h.db.Table("users").Where("role = ? AND deleted_at IS NULL", "secretary").Count(&resp.Users.Secretaries)

	h.db.Table("doctors").Where("deleted_at IS NULL").Count(&resp.Doctors.Total)
	h.db.Table("doctors").Where("is_active = ? AND deleted_at IS NULL", true).Count(&resp.Doctors.Active)
	h.db.Table("doctors").Where("is_verified = ? AND deleted_at IS NULL", true).Count(&resp.Doctors.Verified)
	h.db.Table("doctors").Where("is_verified = ? AND deleted_at IS NULL", false).Count(&resp.Doctors.Pending)

	h.db.Table("appointments").Where("deleted_at IS NULL").Count(&resp.Appointments.Total)
	h.db.Table("appointments").Where("status = ? AND deleted_at IS NULL", "pending").Count(&resp.Appointments.Pending)
	h.db.Table("appointments").Where("status = ? AND deleted_at IS NULL", "approved").Count(&resp.Appointments.Approved)
	h.db.Table("appointments").Where("status = ? AND deleted_at IS NULL", "completed").Count(&resp.Appointments.Completed)
	h.db.Table("appointments").Where("status IN ? AND deleted_at IS NULL", []string{"cancelled", "no_show", "rejected"}).Count(&resp.Appointments.Terminal)

	h.db.Table("doctor_subscriptions").Where("status = 'active' AND end_date >= CURDATE()").Count(&resp.ActiveSubscriptions)

	h.db.Table("specialties").Count(&resp.Specialties)

	response.OK(c, resp)
}
