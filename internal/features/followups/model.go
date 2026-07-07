package followups

import (
	"time"

	"gorm.io/gorm"
)

type FollowUpFile struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	FollowUpID uint      `gorm:"not null;index" json:"follow_up_id"`
	Name       string    `gorm:"type:varchar(255);not null" json:"name"`
	FilePath   string    `gorm:"type:varchar(500);not null" json:"-"`
	FileURL    string    `gorm:"-" json:"file_url"`
	MimeType   string    `gorm:"type:varchar(100);not null" json:"mime_type"`
	SizeBytes  int64     `gorm:"not null" json:"size_bytes"`
	CreatedAt  time.Time `json:"created_at"`
}

const (
	StatusOpen      = "open"
	StatusReserved  = "reserved"
	StatusCompleted = "completed"
	StatusCancelled = "cancelled"
)

type FollowUp struct {
	ID               uint           `gorm:"primaryKey" json:"id"`
	DoctorID         uint           `gorm:"not null;index" json:"doctor_id"`
	PatientID        uint           `gorm:"not null;index" json:"patient_id"`
	AppointmentID    *uint          `gorm:"index" json:"appointment_id,omitempty"`           // source appointment
	ReservedApptID   *uint          `gorm:"index" json:"reserved_appointment_id,omitempty"` // set after reserve-appointment
	Title            string         `gorm:"type:varchar(255);not null" json:"title"`
	Note             *string        `gorm:"type:text" json:"note,omitempty"`
	Status           string         `gorm:"type:enum('open','reserved','completed','cancelled');not null;default:'open'" json:"status"`
	NextFollowUpDate *time.Time     `gorm:"type:date" json:"next_follow_up_date,omitempty"`
	CreatedBy        uint           `gorm:"not null" json:"created_by"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
}
