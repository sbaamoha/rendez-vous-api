package chronicdiseases

import "time"

type ChronicDisease struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"type:varchar(200);not null;uniqueIndex" json:"name"`
	NameAr      string    `gorm:"type:varchar(200);not null;default:''" json:"name_ar"`
	Description *string   `gorm:"type:text" json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}
