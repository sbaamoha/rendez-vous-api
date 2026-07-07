package familymembers

import (
	"time"

	"gorm.io/gorm"
)

type FamilyMember struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	PatientID   uint           `gorm:"not null;index" json:"patient_id"`
	FullName    string         `gorm:"type:varchar(255);not null" json:"full_name"`
	Relation    string         `gorm:"type:varchar(50);not null" json:"relation"`
	DateOfBirth *string        `gorm:"type:varchar(10)" json:"date_of_birth,omitempty"` // "YYYY-MM-DD"
	Gender      *string        `gorm:"type:enum('male','female','other')" json:"gender,omitempty"`
	Notes       *string        `gorm:"type:text" json:"notes,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
