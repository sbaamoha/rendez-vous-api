package documents

import "time"

type MedicalDocument struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	PatientID uint      `gorm:"not null;index" json:"patient_id"`
	Name      string    `gorm:"type:varchar(255);not null" json:"name"`
	FilePath  string    `gorm:"type:varchar(500);not null" json:"-"`
	MimeType  string    `gorm:"type:varchar(100);not null" json:"mime_type"`
	SizeBytes int64     `gorm:"not null" json:"size_bytes"`
	CreatedAt time.Time `json:"created_at"`
}
