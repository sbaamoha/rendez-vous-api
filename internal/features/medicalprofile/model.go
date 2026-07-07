package medicalprofile

import "time"

type MedicalProfile struct {
	ID                    uint      `gorm:"primaryKey" json:"id"`
	PatientID             uint      `gorm:"uniqueIndex;not null" json:"patient_id"`
	BloodType             *string   `gorm:"type:varchar(5)" json:"blood_type,omitempty"`
	Allergies             *string   `gorm:"type:text" json:"allergies,omitempty"`
	ChronicConditions     *string   `gorm:"type:text" json:"chronic_conditions,omitempty"`
	CurrentMedications    *string   `gorm:"type:text" json:"current_medications,omitempty"`
	EmergencyContactName  *string   `gorm:"type:varchar(255)" json:"emergency_contact_name,omitempty"`
	EmergencyContactPhone *string   `gorm:"type:varchar(20)" json:"emergency_contact_phone,omitempty"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}
