package followups

import "time"

type CreateFollowUpReq struct {
	PatientID        uint    `json:"patient_id" binding:"required"`
	AppointmentID    *uint   `json:"appointment_id"`
	Title            string  `json:"title" binding:"required,min=2"`
	Note             *string `json:"note"`
	NextFollowUpDate *string `json:"next_follow_up_date"` // YYYY-MM-DD
}

type UpdateFollowUpReq struct {
	Title            *string `json:"title"`
	Note             *string `json:"note"`
	NextFollowUpDate *string `json:"next_follow_up_date"` // YYYY-MM-DD, empty string to clear
}

type ReserveAppointmentReq struct {
	Date string  `json:"date" binding:"required"` // YYYY-MM-DD
	Time *string `json:"time"`                    // HH:MM, required for datetime mode
}

type PatientSummary struct {
	ID        uint    `json:"id"`
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	Phone     *string `json:"phone,omitempty"`
}

type FollowUpResponse struct {
	ID               uint            `json:"id"`
	DoctorID         uint            `json:"doctor_id"`
	PatientID        uint            `json:"patient_id"`
	Patient          *PatientSummary `json:"patient,omitempty"`
	AppointmentID    *uint           `json:"appointment_id,omitempty"`
	ReservedApptID   *uint           `json:"reserved_appointment_id,omitempty"`
	Title            string          `json:"title"`
	Note             *string         `json:"note,omitempty"`
	Status           string          `json:"status"`
	NextFollowUpDate *string         `json:"next_follow_up_date,omitempty"`
	CreatedBy        uint            `json:"created_by"`
	CreatedAt        string          `json:"created_at"`
	UpdatedAt        string          `json:"updated_at"`
}

func toResponse(f FollowUp) FollowUpResponse {
	r := FollowUpResponse{
		ID:             f.ID,
		DoctorID:       f.DoctorID,
		PatientID:      f.PatientID,
		AppointmentID:  f.AppointmentID,
		ReservedApptID: f.ReservedApptID,
		Title:          f.Title,
		Note:           f.Note,
		Status:         f.Status,
		CreatedBy:      f.CreatedBy,
		CreatedAt:      f.CreatedAt.Format(time.RFC3339),
		UpdatedAt:      f.UpdatedAt.Format(time.RFC3339),
	}
	if f.NextFollowUpDate != nil {
		s := f.NextFollowUpDate.Format("2006-01-02")
		r.NextFollowUpDate = &s
	}
	return r
}

func toResponseWithPatient(row followUpWithPatient) FollowUpResponse {
	r := toResponse(row.FollowUp)
	r.Patient = &PatientSummary{
		ID:        row.PatientID,
		FirstName: row.PatientFirstName,
		LastName:  row.PatientLastName,
		Phone:     row.PatientPhone,
	}
	return r
}
