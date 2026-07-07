package secretarylogs

import "time"

// SecretaryLog records a mutating action a secretary performed on behalf of their doctor.
type SecretaryLog struct {
	ID              uint      `gorm:"primaryKey"         json:"id"`
	SecretaryUserID uint      `gorm:"not null;index"     json:"secretary_user_id"`
	DoctorID        uint      `gorm:"not null;index"     json:"doctor_id"`
	Action          string    `gorm:"not null;size:100"  json:"action"`
	EntityType      string    `gorm:"not null;size:50"   json:"entity_type"`
	EntityID        uint      `gorm:"not null"           json:"entity_id"`
	Detail          string    `gorm:"size:500"           json:"detail,omitempty"`
	CreatedAt       time.Time `                          json:"created_at"`
}
