package vacations

import "time"

type CreateVacationReq struct {
	StartDate string  `json:"start_date" binding:"required"` // YYYY-MM-DD
	EndDate   string  `json:"end_date" binding:"required"`   // YYYY-MM-DD
	Reason    *string `json:"reason"`
}

type VacationResponse struct {
	ID        uint    `json:"id"`
	DoctorID  uint    `json:"doctor_id"`
	StartDate string  `json:"start_date"`
	EndDate   string  `json:"end_date"`
	Reason    *string `json:"reason,omitempty"`
	Status    string  `json:"status"`
	CreatedAt string  `json:"created_at"`
}

type AffectedAppointment struct {
	ID              uint    `json:"id"`
	PatientID       *uint   `json:"patient_id,omitempty"`
	ClinicPatientID *uint   `json:"clinic_patient_id,omitempty"`
	Date            string  `json:"date"`
	Status          string  `json:"status"`
}

type PreviewResponse struct {
	AffectedCount int                   `json:"affected_count"`
	Appointments  []AffectedAppointment `json:"appointments"`
}

func toVacationResponse(v Vacation) VacationResponse {
	return VacationResponse{
		ID:        v.ID,
		DoctorID:  v.DoctorID,
		StartDate: v.StartDate.Format("2006-01-02"),
		EndDate:   v.EndDate.Format("2006-01-02"),
		Reason:    v.Reason,
		Status:    v.Status,
		CreatedAt: v.CreatedAt.Format(time.RFC3339),
	}
}
