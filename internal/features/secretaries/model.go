package secretaries

import (
	"time"

	"gorm.io/gorm"
)

type Secretary struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    uint           `gorm:"uniqueIndex;not null" json:"user_id"`
	DoctorID  uint           `gorm:"not null;index" json:"doctor_id"`
	ClinicID  *uint          `gorm:"index" json:"clinic_id,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
