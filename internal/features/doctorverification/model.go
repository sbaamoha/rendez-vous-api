package doctorverification

import "time"

type DoctorVerificationDocument struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	DoctorID  uint      `gorm:"not null;index" json:"doctor_id"`
	Name      string    `gorm:"type:varchar(255);not null" json:"name"`
	DocType   string    `gorm:"type:varchar(50);not null" json:"doc_type"` // license|diploma|id|other
	FilePath  string    `gorm:"type:varchar(500);not null" json:"-"`
	MimeType  string    `gorm:"type:varchar(100);not null" json:"mime_type"`
	SizeBytes int64     `gorm:"not null" json:"size_bytes"`
	CreatedAt time.Time `json:"created_at"`
}
