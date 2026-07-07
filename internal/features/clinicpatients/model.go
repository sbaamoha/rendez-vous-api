package clinicpatients

import (
	"time"

	"gorm.io/gorm"
)

type ClinicPatient struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	ClinicID        uint           `gorm:"not null;index" json:"clinic_id"`
	UserID          *uint          `gorm:"index" json:"user_id,omitempty"`
	FirstName       string         `gorm:"type:varchar(100);not null" json:"first_name"`
	LastName        string         `gorm:"type:varchar(100);not null" json:"last_name"`
	Phone           *string        `gorm:"type:varchar(20);index" json:"phone,omitempty"`
	PhoneNormalized *string        `gorm:"type:varchar(20);index" json:"-"`
	Email           *string        `gorm:"type:varchar(255)" json:"email,omitempty"`
	DateOfBirth     *string        `gorm:"type:varchar(10)" json:"date_of_birth,omitempty"`
	Notes           *string        `gorm:"type:text" json:"notes,omitempty"`
	CreatedByUserID uint           `gorm:"not null" json:"created_by_user_id"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}
