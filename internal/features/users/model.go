package users

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	UUID         string         `gorm:"type:varchar(36);uniqueIndex;not null" json:"uuid"`
	FirstName    string         `gorm:"type:varchar(100);not null" json:"first_name"`
	LastName     string         `gorm:"type:varchar(100);not null" json:"last_name"`
	Email        *string        `gorm:"type:varchar(255);uniqueIndex" json:"email,omitempty"`
	Phone        *string        `gorm:"type:varchar(20);uniqueIndex" json:"phone,omitempty"`
	PasswordHash string         `gorm:"type:varchar(255);not null" json:"-"`
	Role              string         `gorm:"type:enum('patient','doctor','secretary','admin');not null;default:'patient'" json:"role"`
	IsEmailVerified   bool           `gorm:"default:false" json:"is_email_verified"`
	PreferredLanguage string         `gorm:"type:varchar(5);not null;default:'ar'" json:"preferred_language"`
	AvatarURL         *string        `gorm:"type:varchar(500)" json:"avatar_url,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// PatchFields holds optional updates for a user profile; nil means no change.
type PatchFields struct {
	FirstName         *string
	LastName          *string
	Email             *string
	Phone             *string
	AvatarURL         *string
	PreferredLanguage *string
}
