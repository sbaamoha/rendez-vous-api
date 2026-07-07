package clinics

import (
	"time"

	"gorm.io/gorm"
)

type Clinic struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"type:varchar(255);not null" json:"name"`
	Address   *string        `gorm:"type:varchar(500)" json:"address,omitempty"`
	Phone     *string        `gorm:"type:varchar(20)" json:"phone,omitempty"`
	WilayaID  *uint          `gorm:"index" json:"wilaya_id,omitempty"`
	CommuneID *uint          `gorm:"index" json:"commune_id,omitempty"`
	Latitude  *float64       `gorm:"type:decimal(10,7)" json:"latitude,omitempty"`
	Longitude *float64       `gorm:"type:decimal(10,7)" json:"longitude,omitempty"`
	PhotoURL  *string        `gorm:"type:varchar(500)" json:"photo_url,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
