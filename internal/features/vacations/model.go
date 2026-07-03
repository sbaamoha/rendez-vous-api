package vacations

import "time"

const (
	StatusActive    = "active"
	StatusCancelled = "cancelled"
)

type Vacation struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	DoctorID  uint      `gorm:"not null;index" json:"doctor_id"`
	StartDate time.Time `gorm:"type:date;not null" json:"start_date"`
	EndDate   time.Time `gorm:"type:date;not null" json:"end_date"`
	Reason    *string   `gorm:"type:text" json:"reason,omitempty"`
	Status    string    `gorm:"type:enum('active','cancelled');not null;default:'active'" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
