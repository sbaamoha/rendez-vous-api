package vacations

import "time"

// VacationWatch records a patient's request to be notified when a doctor returns from vacation.
type VacationWatch struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	PatientID uint      `gorm:"not null;uniqueIndex:idx_vacation_watch_patient_doctor" json:"patient_id"`
	DoctorID  uint      `gorm:"not null;uniqueIndex:idx_vacation_watch_patient_doctor" json:"doctor_id"`
	CreatedAt time.Time `json:"created_at"`
}
