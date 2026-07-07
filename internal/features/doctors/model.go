package doctors

import (
	"time"

	"gorm.io/gorm"
)

const (
	ModeDateTime = "datetime"
	ModeQueue    = "queue"
)

// DoctorLookup is the minimal interface consumed by the appointments service.
type DoctorLookup interface {
	FindByID(id uint) (*Doctor, error)
}

type Doctor struct {
	ID                            uint           `gorm:"primaryKey" json:"id"`
	UserID                        uint           `gorm:"uniqueIndex;not null" json:"user_id"`
	ClinicID                      *uint          `gorm:"index" json:"clinic_id,omitempty"`
	SpecialtyID                   *uint          `gorm:"index" json:"specialty_id,omitempty"`
	DisplayName                   string         `gorm:"type:varchar(255);not null;default:''" json:"display_name"`
	Bio                           *string        `gorm:"type:text" json:"bio,omitempty"`
	ConsultationPrice             *float64       `gorm:"type:decimal(10,2)" json:"consultation_price,omitempty"`
	AppointmentMode               string         `gorm:"type:enum('datetime','queue');not null;default:'datetime'" json:"appointment_mode"`
	QueueCapacity                 *int           `json:"queue_capacity,omitempty"`
	AveragePatientDurationMinutes *int           `json:"average_patient_duration_minutes,omitempty"`
	IsActive                      bool           `gorm:"not null;default:false" json:"is_active"`
	IsVerified                    bool           `gorm:"not null;default:false" json:"is_verified"`
	ProfileVisits                 int            `gorm:"default:0" json:"-"`
	CreatedAt                     time.Time      `json:"created_at"`
	UpdatedAt                     time.Time      `json:"updated_at"`
	DeletedAt                     gorm.DeletedAt `gorm:"index" json:"-"`
}
