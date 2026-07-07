package notifications

import "time"

const (
	EventAppointmentRequested   = "appointment_requested"
	EventAppointmentApproved    = "appointment_approved"
	EventAppointmentRejected    = "appointment_rejected"
	EventAppointmentRescheduled = "appointment_rescheduled"
	EventAppointmentCancelled   = "appointment_cancelled"
	EventAppointmentReady       = "appointment_ready"
	EventVacationApptCancelled  = "vacation_appointment_cancelled"
	EventFollowUpCreated        = "follow_up_created"
	EventFollowUpReserved       = "follow_up_reserved"
	EventAppointmentReminder    = "appointment_reminder"

	PlatformIOS     = "ios"
	PlatformAndroid = "android"
	PlatformWeb     = "web"
)

type DeviceToken struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Token     string    `gorm:"type:varchar(512);uniqueIndex;not null" json:"token"`
	Platform  string    `gorm:"type:enum('ios','android','web');not null" json:"platform"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Notification struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	UserID    uint       `gorm:"not null;index" json:"user_id"`
	Type      string     `gorm:"type:varchar(100);not null" json:"type"`
	Title     string     `gorm:"type:varchar(255);not null" json:"title"`
	Body      string     `gorm:"type:text;not null" json:"body"`
	Data      *string    `gorm:"type:json" json:"data,omitempty"`
	ReadAt    *time.Time `json:"read_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}
