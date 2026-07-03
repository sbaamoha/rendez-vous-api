package appointments

import "time"

// ── Requests ──────────────────────────────────────────────────────────────

type RequestAppointmentReq struct {
	DoctorID uint    `json:"doctor_id" binding:"required"`
	Date     string  `json:"date" binding:"required"` // "YYYY-MM-DD"
	Time     *string `json:"time"`                    // "HH:MM", only for datetime mode
	Notes    *string `json:"notes"`
}

type RejectReq struct {
	Reason string `json:"reason" binding:"required,min=3"`
}

type RescheduleReq struct {
	Date string  `json:"date" binding:"required"` // "YYYY-MM-DD"
	Time *string `json:"time"`                    // "HH:MM", for datetime mode
}

type ListFilters struct {
	Status string
	Date   string
	Mode   string
	Page   int
	Limit  int
}

// ── Responses ─────────────────────────────────────────────────────────────

type PersonSummary struct {
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	Phone     *string `json:"phone,omitempty"`
	Email     *string `json:"email,omitempty"`
}

type DoctorSummary struct {
	ID          uint   `json:"id"`
	DisplayName string `json:"display_name"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
}

type AppointmentResponse struct {
	ID                   uint           `json:"id"`
	DoctorID             uint           `json:"doctor_id"`
	PatientID            uint           `json:"patient_id"`
	Mode                 string         `json:"mode"`
	Status               string         `json:"status"`
	AppointmentDate      string         `json:"appointment_date"`       // "YYYY-MM-DD"
	AppointmentTime      *string        `json:"appointment_time,omitempty"`
	QueueNumber          *int           `json:"queue_number,omitempty"`
	EstimatedArrivalTime *string        `json:"estimated_arrival_time,omitempty"`
	Notes                *string        `json:"notes,omitempty"`
	RejectionReason      *string        `json:"rejection_reason,omitempty"`
	RescheduleDate       *string        `json:"reschedule_date,omitempty"`
	RescheduleTime       *string        `json:"reschedule_time,omitempty"`
	CreatedAt            string         `json:"created_at"`
	Doctor               *DoctorSummary `json:"doctor,omitempty"`
	Patient              *PersonSummary `json:"patient,omitempty"`
}

func toResponse(r appointmentRow) AppointmentResponse {
	resp := AppointmentResponse{
		ID:                   r.ID,
		DoctorID:             r.DoctorID,
		PatientID:            r.PatientID,
		Mode:                 r.Mode,
		Status:               r.Status,
		AppointmentDate:      r.AppointmentDate.Format("2006-01-02"),
		AppointmentTime:      r.AppointmentTime,
		QueueNumber:          r.QueueNumber,
		EstimatedArrivalTime: r.EstimatedArrivalTime,
		Notes:                r.Notes,
		RejectionReason:      r.RejectionReason,
		RescheduleTime:       r.RescheduleTime,
		CreatedAt:            r.CreatedAt.Format(time.RFC3339),
		Doctor: &DoctorSummary{
			ID:          r.DoctorID,
			DisplayName: r.DoctorDisplayName,
			FirstName:   r.DoctorFirstName,
			LastName:    r.DoctorLastName,
		},
		Patient: &PersonSummary{
			FirstName: r.PatientFirstName,
			LastName:  r.PatientLastName,
			Phone:     r.PatientPhone,
			Email:     r.PatientEmail,
		},
	}
	if r.RescheduleDate != nil {
		s := r.RescheduleDate.Format("2006-01-02")
		resp.RescheduleDate = &s
	}
	return resp
}

func toResponseList(rows []appointmentRow) []AppointmentResponse {
	out := make([]AppointmentResponse, len(rows))
	for i, r := range rows {
		out[i] = toResponse(r)
	}
	return out
}
