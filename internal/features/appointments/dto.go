package appointments

import (
	"time"

	"github.com/sba/rendez-vous-api/internal/features/clinicpatients"
)

// ── Requests ──────────────────────────────────────────────────────────────

type RequestAppointmentReq struct {
	DoctorID       uint    `json:"doctor_id" binding:"required"`
	Date           string  `json:"date" binding:"required"` // "YYYY-MM-DD"
	Time           *string `json:"time"`                    // "HH:MM", only for datetime mode
	Notes          *string `json:"notes"`
	FamilyMemberID *uint   `json:"family_member_id"` // optional — book for a family member
}

// ManualCreateReq is used by doctor/secretary to book directly for a patient.
// Exactly one of patient_id, clinic_patient_id, or offline_patient must be provided.
type ManualCreateReq struct {
	PatientID       *uint                              `json:"patient_id"`
	ClinicPatientID *uint                              `json:"clinic_patient_id"`
	OfflinePatient  *clinicpatients.OfflinePatientInline `json:"offline_patient"`
	Date            string                             `json:"date" binding:"required"` // "YYYY-MM-DD"
	Time            *string                            `json:"time"`                    // "HH:MM", datetime mode only
	Notes           *string                            `json:"notes"`
}

type PatientSearchResult struct {
	Source    string  `json:"source"` // "registered" or "offline"
	ID        uint    `json:"id"`
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	Email     *string `json:"email,omitempty"`
	Phone     *string `json:"phone,omitempty"`
	Linked    bool    `json:"linked,omitempty"`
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

type FamilyMemberSummary struct {
	ID       uint   `json:"id"`
	FullName string `json:"full_name"`
	Relation string `json:"relation"`
}

type DoctorSummary struct {
	ID          uint   `json:"id"`
	DisplayName string `json:"display_name"`
	FirstName   string  `json:"first_name"`
	LastName    string  `json:"last_name"`
	AvatarURL   *string `json:"avatar_url,omitempty"`
}

type AppointmentResponse struct {
	ID                    uint                 `json:"id"`
	DoctorID              uint                 `json:"doctor_id"`
	PatientID             *uint                `json:"patient_id,omitempty"`
	ClinicPatientID       *uint                `json:"clinic_patient_id,omitempty"`
	PatientSource         string               `json:"patient_source"` // "registered" or "offline"
	FamilyMemberID        *uint                `json:"family_member_id,omitempty"`
	FamilyMember          *FamilyMemberSummary `json:"family_member,omitempty"`
	Mode                  string           `json:"mode"`
	Status                string           `json:"status"`
	AppointmentDate       string           `json:"appointment_date"` // "YYYY-MM-DD"
	AppointmentTime       *string          `json:"appointment_time,omitempty"`
	QueueNumber           *int             `json:"queue_number,omitempty"`
	EstimatedArrivalTime  *string          `json:"estimated_arrival_time,omitempty"`
	Notes                 *string          `json:"notes,omitempty"`
	RejectionReason       *string          `json:"rejection_reason,omitempty"`
	RescheduleDate        *string          `json:"reschedule_date,omitempty"`
	RescheduleTime        *string          `json:"reschedule_time,omitempty"`
	RescheduleInitiatedBy *string          `json:"reschedule_initiated_by,omitempty"`
	ConsentGranted        bool             `json:"consent_granted"`
	ConsentSharedAt       *string          `json:"consent_shared_at,omitempty"`
	CreatedAt             string           `json:"created_at"`
	Doctor                *DoctorSummary   `json:"doctor,omitempty"`
	Patient               *PersonSummary   `json:"patient,omitempty"`
}

// ── Available slots ───────────────────────────────────────────────────────

type QueueInfo struct {
	Capacity     *int  `json:"capacity"`
	CurrentCount int64 `json:"current_count"`
	Available    bool  `json:"available"`
}

type AvailableSlotsResponse struct {
	Mode             string     `json:"mode"`
	Date             string     `json:"date"`
	Available        bool       `json:"available"`
	AppointmentCount int64      `json:"appointment_count"`
	TotalCapacity    *int       `json:"total_capacity,omitempty"`
	AvailableSlots   []string   `json:"available_slots,omitempty"`
	QueueInfo        *QueueInfo `json:"queue_info,omitempty"`
}

type DayAvailabilityItem struct {
	Date             string `json:"date"`
	Available        bool   `json:"available"`
	AppointmentCount int64  `json:"appointment_count"`
	TotalCapacity    *int   `json:"total_capacity,omitempty"`
}

type DayAvailabilityBatchResponse struct {
	Mode string                `json:"mode"`
	Days []DayAvailabilityItem `json:"days"`
}

func toResponse(r appointmentRow) AppointmentResponse {
	patientSource := "offline"
	if r.PatientID != nil && *r.PatientID > 0 {
		patientSource = "registered"
	}
	resp := AppointmentResponse{
		ID:                    r.ID,
		DoctorID:              r.DoctorID,
		PatientID:             r.PatientID,
		ClinicPatientID:       r.ClinicPatientID,
		PatientSource:         patientSource,
		FamilyMemberID:        r.FamilyMemberID,
		Mode:                  r.Mode,
		Status:                r.Status,
		AppointmentDate:       r.AppointmentDate.Format("2006-01-02"),
		AppointmentTime:       r.AppointmentTime,
		QueueNumber:           r.QueueNumber,
		EstimatedArrivalTime:  r.EstimatedArrivalTime,
		Notes:                 r.Notes,
		RejectionReason:       r.RejectionReason,
		RescheduleTime:        r.RescheduleTime,
		RescheduleInitiatedBy: r.RescheduleInitiatedBy,
		ConsentGranted:        r.ConsentSharedAt != nil,
		CreatedAt:             r.CreatedAt.Format(time.RFC3339),
		Doctor: &DoctorSummary{
			ID:          r.DoctorID,
			DisplayName: r.DoctorDisplayName,
			FirstName:   r.DoctorFirstName,
			LastName:    r.DoctorLastName,
			AvatarURL:   r.DoctorAvatarURL,
		},
		Patient: &PersonSummary{
			FirstName: r.PatientFirstName,
			LastName:  r.PatientLastName,
			Phone:     r.PatientPhone,
			Email:     r.PatientEmail,
		},
	}
	if r.FamilyMemberID != nil && r.FamilyMemberName != nil {
		resp.FamilyMember = &FamilyMemberSummary{
			ID:       *r.FamilyMemberID,
			FullName: *r.FamilyMemberName,
			Relation: derefStr(r.FamilyMemberRelation),
		}
	}
	if r.RescheduleDate != nil {
		s := r.RescheduleDate.Format("2006-01-02")
		resp.RescheduleDate = &s
	}
	if r.ConsentSharedAt != nil {
		s := r.ConsentSharedAt.Format(time.RFC3339)
		resp.ConsentSharedAt = &s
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

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
