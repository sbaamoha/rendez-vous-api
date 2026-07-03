package workinghours

import "time"

// WorkingHour represents one shift slot per day for a doctor.
// Times are stored as "HH:MM" strings for portability and easy comparison.
type WorkingHour struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	DoctorID  uint      `gorm:"not null;index:idx_wh_doctor_day" json:"doctor_id"`
	DayOfWeek uint8     `gorm:"not null;index:idx_wh_doctor_day" json:"day_of_week"` // 0=Sun … 6=Sat
	StartTime string    `gorm:"type:varchar(5);not null" json:"start_time"`          // "HH:MM"
	EndTime   string    `gorm:"type:varchar(5);not null" json:"end_time"`
	IsEnabled bool      `gorm:"not null;default:true" json:"is_enabled"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}
