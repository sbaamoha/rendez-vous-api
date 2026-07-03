package appointments

import (
	"time"

	"gorm.io/gorm"
)

const (
	StatusPending     = "pending"
	StatusApproved    = "approved"
	StatusRejected    = "rejected"
	StatusRescheduled = "rescheduled"
	StatusCompleted   = "completed"
	StatusCancelled   = "cancelled"
	StatusNoShow      = "no_show"
)

// ActiveStatuses are counted for queue capacity and conflict checks.
var ActiveStatuses = []string{StatusPending, StatusApproved, StatusRescheduled}

type Appointment struct {
	ID                   uint           `gorm:"primaryKey" json:"id"`
	DoctorID             uint           `gorm:"not null;index" json:"doctor_id"`
	PatientID            uint           `gorm:"not null;index" json:"patient_id"`
	Mode                 string         `gorm:"type:enum('datetime','queue');not null" json:"mode"`
	Status               string         `gorm:"type:enum('pending','approved','rejected','rescheduled','completed','cancelled','no_show');not null;default:'pending'" json:"status"`
	AppointmentDate      time.Time      `gorm:"type:date;not null" json:"appointment_date"`
	AppointmentTime      *string        `gorm:"type:varchar(5)" json:"appointment_time,omitempty"`      // "HH:MM", datetime mode
	QueueNumber          *int           `json:"queue_number,omitempty"`                                 // queue mode
	EstimatedArrivalTime *string        `gorm:"type:varchar(5)" json:"estimated_arrival_time,omitempty"` // queue mode
	Notes                *string        `gorm:"type:text" json:"notes,omitempty"`
	RejectionReason      *string        `gorm:"type:text" json:"rejection_reason,omitempty"`
	RescheduleDate       *time.Time     `gorm:"type:date" json:"reschedule_date,omitempty"`
	RescheduleTime       *string        `gorm:"type:varchar(5)" json:"reschedule_time,omitempty"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
	DeletedAt            gorm.DeletedAt `gorm:"index" json:"-"`
}

// VacationApptRow holds minimal appointment data for vacation impact operations.
type VacationApptRow struct {
	ID        uint
	PatientID uint
	Date      string
	Status    string
}

// NotificationEvent records a "send-ready" signal for a patient.
// Actual delivery (push/SMS) is wired in a future phase.
type NotificationEvent struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	AppointmentID uint      `gorm:"not null;index" json:"appointment_id"`
	PatientID     uint      `gorm:"not null;index" json:"patient_id"`
	DoctorID      uint      `gorm:"not null;index" json:"doctor_id"`
	Type          string    `gorm:"type:varchar(50);not null" json:"type"` // "ready"
	CreatedAt     time.Time `json:"created_at"`
}
