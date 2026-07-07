package medicalprofile

type UpdateReq struct {
	BloodType             *string `json:"blood_type"              binding:"omitempty,max=5"`
	Allergies             *string `json:"allergies"               binding:"omitempty"`
	ChronicConditions     *string `json:"chronic_conditions"      binding:"omitempty"`
	CurrentMedications    *string `json:"current_medications"     binding:"omitempty"`
	EmergencyContactName  *string `json:"emergency_contact_name"  binding:"omitempty,max=255"`
	EmergencyContactPhone *string `json:"emergency_contact_phone" binding:"omitempty,max=20"`
}
