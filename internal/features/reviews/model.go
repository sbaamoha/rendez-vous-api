package reviews

import "time"

type Review struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	AppointmentID uint      `gorm:"uniqueIndex;not null" json:"appointment_id"`
	PatientID     uint      `gorm:"not null;index" json:"patient_id"`
	DoctorID      uint      `gorm:"not null;index" json:"doctor_id"`
	Rating        uint8     `gorm:"not null" json:"rating"` // 1–5, doctor rating
	ClinicRating  *uint8    `gorm:"default:null" json:"clinic_rating,omitempty"` // 1–5, optional
	Comment       *string   `gorm:"type:text" json:"comment,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}
