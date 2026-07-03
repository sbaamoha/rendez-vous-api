package appointments

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/sba/rendez-vous-api/internal/features/doctors"
	"github.com/sba/rendez-vous-api/internal/features/workinghours"
	"github.com/sba/rendez-vous-api/internal/shared/notifier"
)

var (
	ErrDoctorNotActive      = errors.New("doctor is not active or verified")
	ErrNoActiveSubscription = errors.New("doctor does not have an active subscription")
	ErrInvalidDate          = errors.New("invalid date format, expected YYYY-MM-DD")
	ErrInvalidTime          = errors.New("invalid time format, expected HH:MM")
	ErrDateRequired         = errors.New("date is required")
	ErrTimeRequired         = errors.New("time is required for datetime mode")
	ErrTimeNotAllowed       = errors.New("time must not be set for queue mode")
	ErrNotWorkingDay        = errors.New("doctor has no active shifts on that day")
	ErrTimeOutsideShift     = errors.New("requested time is outside any active shift")
	ErrSlotConflict         = errors.New("that time slot is already taken")
	ErrCapacityReached      = errors.New("queue is full for that date")
	ErrAlreadyBooked        = errors.New("you already have an active appointment with this doctor on that date")
	ErrForbidden            = errors.New("action not allowed")
	ErrNotFound             = errors.New("appointment not found")
	ErrInvalidTransition    = errors.New("invalid status transition")
)

// SubscriptionChecker is defined here to avoid importing the subscriptions package.
type SubscriptionChecker interface {
	IsActive(doctorID uint) (bool, error)
}

type Service struct {
	repo     AppointmentStore
	docRepo  doctors.DoctorLookup
	whRepo   workinghours.ShiftLookup
	subCheck SubscriptionChecker // nil disables subscription enforcement
	notifier notifier.Emitter
}

func NewService(
	repo AppointmentStore,
	docRepo doctors.DoctorLookup,
	whRepo workinghours.ShiftLookup,
	subCheck SubscriptionChecker,
	n notifier.Emitter,
) *Service {
	return &Service{repo: repo, docRepo: docRepo, whRepo: whRepo, subCheck: subCheck, notifier: n}
}

// ── Helpers ───────────────────────────────────────────────────────────────

func parseDate(s string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, ErrInvalidDate
	}
	return t, nil
}

func validateTimeStr(s string) error {
	if len(s) != 5 || s[2] != ':' {
		return ErrInvalidTime
	}
	h, e1 := strconv.Atoi(s[:2])
	m, e2 := strconv.Atoi(s[3:])
	if e1 != nil || e2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return ErrInvalidTime
	}
	return nil
}

func timeInShift(timeStr string, shifts []workinghours.WorkingHour) bool {
	for _, sh := range shifts {
		if timeStr >= sh.StartTime && timeStr < sh.EndTime {
			return true
		}
	}
	return false
}

func minutesToHHMM(mins int) string {
	return fmt.Sprintf("%02d:%02d", mins/60, mins%60)
}

func hhmmToMinutes(s string) int {
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return 0
	}
	h, _ := strconv.Atoi(parts[0])
	m, _ := strconv.Atoi(parts[1])
	return h*60 + m
}

// ── Request (patient books) ───────────────────────────────────────────────

func (s *Service) Request(patientID uint, req RequestAppointmentReq) (*AppointmentResponse, error) {
	doc, err := s.docRepo.FindByID(req.DoctorID)
	if err != nil || !doc.IsActive || !doc.IsVerified {
		return nil, ErrDoctorNotActive
	}

	if s.subCheck != nil {
		ok, err := s.subCheck.IsActive(doc.ID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, ErrNoActiveSubscription
		}
	}

	apptDate, err := parseDate(req.Date)
	if err != nil {
		return nil, err
	}

	dayOfWeek := uint8(apptDate.Weekday())
	shifts, err := s.whRepo.FindEnabledForDay(doc.ID, dayOfWeek)
	if err != nil {
		return nil, err
	}
	if len(shifts) == 0 {
		return nil, ErrNotWorkingDay
	}

	appt := &Appointment{
		DoctorID:        doc.ID,
		PatientID:       patientID,
		Mode:            doc.AppointmentMode,
		Status:          StatusPending,
		AppointmentDate: apptDate,
		Notes:           req.Notes,
	}

	switch doc.AppointmentMode {
	case doctors.ModeDateTime:
		if req.Time == nil || *req.Time == "" {
			return nil, ErrTimeRequired
		}
		if err := validateTimeStr(*req.Time); err != nil {
			return nil, err
		}
		if !timeInShift(*req.Time, shifts) {
			return nil, ErrTimeOutsideShift
		}
		conflict, err := s.repo.ExistsConflict(doc.ID, req.Date, *req.Time)
		if err != nil {
			return nil, err
		}
		if conflict {
			return nil, ErrSlotConflict
		}
		appt.AppointmentTime = req.Time

	case doctors.ModeQueue:
		if req.Time != nil && *req.Time != "" {
			return nil, ErrTimeNotAllowed
		}
		count, err := s.repo.CountActiveForDate(doc.ID, req.Date)
		if err != nil {
			return nil, err
		}
		if doc.QueueCapacity != nil && int(count) >= *doc.QueueCapacity {
			return nil, ErrCapacityReached
		}
		queueNum := int(count) + 1
		appt.QueueNumber = &queueNum
		if len(shifts) > 0 && doc.AveragePatientDurationMinutes != nil {
			eta := minutesToHHMM(hhmmToMinutes(shifts[0].StartTime) + (queueNum-1)**doc.AveragePatientDurationMinutes)
			appt.EstimatedArrivalTime = &eta
		}
	}

	booked, err := s.repo.PatientAlreadyBooked(patientID, doc.ID, req.Date)
	if err != nil {
		return nil, err
	}
	if booked {
		return nil, ErrAlreadyBooked
	}

	if err := s.repo.Create(appt); err != nil {
		return nil, err
	}

	// Notify doctor of new request.
	s.notifier.Emit(doc.UserID, "appointment_requested",
		"New Appointment Request",
		"A patient has requested an appointment.",
		map[string]interface{}{"appointment_id": appt.ID})

	return s.detailRow(appt.ID)
}

// ── Patient list / detail ─────────────────────────────────────────────────

func (s *Service) ListForPatient(patientID uint, f ListFilters) ([]AppointmentResponse, error) {
	rows, err := s.repo.FindByPatientID(patientID, f)
	if err != nil {
		return nil, err
	}
	return toResponseList(rows), nil
}

func (s *Service) GetByID(id, callerID uint, callerRole string) (*AppointmentResponse, error) {
	row, err := s.repo.FindByIDWithDetails(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if !canView(row, callerID, callerRole) {
		return nil, ErrForbidden
	}
	resp := toResponse(*row)
	return &resp, nil
}

func canView(row *appointmentRow, callerID uint, role string) bool {
	switch role {
	case "patient":
		return row.PatientID == callerID
	case "doctor", "secretary":
		return true
	}
	return false
}

// ── Doctor console list ───────────────────────────────────────────────────

func (s *Service) ListForDoctor(doctorID uint, f ListFilters) ([]AppointmentResponse, error) {
	rows, err := s.repo.FindByDoctorID(doctorID, f)
	if err != nil {
		return nil, err
	}
	return toResponseList(rows), nil
}

// ── Status transitions ─────────────────────────────────────────────────────

func (s *Service) Approve(apptID, doctorID uint) (*AppointmentResponse, error) {
	a, err := s.repo.FindByID(apptID)
	if err != nil {
		return nil, apptErr(err)
	}
	if a.DoctorID != doctorID {
		return nil, ErrForbidden
	}
	if a.Status != StatusPending && a.Status != StatusRescheduled {
		return nil, ErrInvalidTransition
	}
	a.Status = StatusApproved
	if err := s.repo.Save(a); err != nil {
		return nil, err
	}
	s.notifier.Emit(a.PatientID, "appointment_approved",
		"Appointment Approved", "Your appointment has been approved.", nil)
	return s.detailRow(a.ID)
}

func (s *Service) Reject(apptID, doctorID uint, reason string) (*AppointmentResponse, error) {
	a, err := s.repo.FindByID(apptID)
	if err != nil {
		return nil, apptErr(err)
	}
	if a.DoctorID != doctorID {
		return nil, ErrForbidden
	}
	if a.Status != StatusPending && a.Status != StatusRescheduled {
		return nil, ErrInvalidTransition
	}
	a.Status = StatusRejected
	a.RejectionReason = &reason
	if err := s.repo.Save(a); err != nil {
		return nil, err
	}
	s.notifier.Emit(a.PatientID, "appointment_rejected",
		"Appointment Rejected", "Your appointment has been rejected.", nil)
	return s.detailRow(a.ID)
}

func (s *Service) Reschedule(apptID, doctorID uint, req RescheduleReq) (*AppointmentResponse, error) {
	a, err := s.repo.FindByID(apptID)
	if err != nil {
		return nil, apptErr(err)
	}
	if a.DoctorID != doctorID {
		return nil, ErrForbidden
	}
	if a.Status != StatusPending && a.Status != StatusApproved {
		return nil, ErrInvalidTransition
	}
	d, err := parseDate(req.Date)
	if err != nil {
		return nil, err
	}
	a.Status = StatusRescheduled
	a.RescheduleDate = &d
	if req.Time != nil && *req.Time != "" {
		if err := validateTimeStr(*req.Time); err != nil {
			return nil, err
		}
		a.RescheduleTime = req.Time
	}
	if err := s.repo.Save(a); err != nil {
		return nil, err
	}
	s.notifier.Emit(a.PatientID, "appointment_rescheduled",
		"Appointment Rescheduled", "Your doctor has proposed a new time.", nil)
	return s.detailRow(a.ID)
}

func (s *Service) AcceptReschedule(apptID, patientID uint) (*AppointmentResponse, error) {
	a, err := s.repo.FindByID(apptID)
	if err != nil {
		return nil, apptErr(err)
	}
	if a.PatientID != patientID {
		return nil, ErrForbidden
	}
	if a.Status != StatusRescheduled {
		return nil, ErrInvalidTransition
	}
	if a.RescheduleDate != nil {
		a.AppointmentDate = *a.RescheduleDate
	}
	if a.RescheduleTime != nil {
		a.AppointmentTime = a.RescheduleTime
	}
	a.RescheduleDate = nil
	a.RescheduleTime = nil
	a.Status = StatusApproved
	if err := s.repo.Save(a); err != nil {
		return nil, err
	}
	return s.detailRow(a.ID)
}

func (s *Service) RejectReschedule(apptID, patientID uint) (*AppointmentResponse, error) {
	a, err := s.repo.FindByID(apptID)
	if err != nil {
		return nil, apptErr(err)
	}
	if a.PatientID != patientID {
		return nil, ErrForbidden
	}
	if a.Status != StatusRescheduled {
		return nil, ErrInvalidTransition
	}
	a.Status = StatusCancelled
	a.RescheduleDate = nil
	a.RescheduleTime = nil
	if err := s.repo.Save(a); err != nil {
		return nil, err
	}
	return s.detailRow(a.ID)
}

func (s *Service) Complete(apptID, doctorID uint) (*AppointmentResponse, error) {
	a, err := s.repo.FindByID(apptID)
	if err != nil {
		return nil, apptErr(err)
	}
	if a.DoctorID != doctorID {
		return nil, ErrForbidden
	}
	if a.Status != StatusApproved {
		return nil, ErrInvalidTransition
	}
	a.Status = StatusCompleted
	if err := s.repo.Save(a); err != nil {
		return nil, err
	}
	return s.detailRow(a.ID)
}

func (s *Service) NoShow(apptID, doctorID uint) (*AppointmentResponse, error) {
	a, err := s.repo.FindByID(apptID)
	if err != nil {
		return nil, apptErr(err)
	}
	if a.DoctorID != doctorID {
		return nil, ErrForbidden
	}
	if a.Status != StatusApproved {
		return nil, ErrInvalidTransition
	}
	a.Status = StatusNoShow
	if err := s.repo.Save(a); err != nil {
		return nil, err
	}
	return s.detailRow(a.ID)
}

func (s *Service) Cancel(apptID, callerID uint, callerRole string) (*AppointmentResponse, error) {
	a, err := s.repo.FindByID(apptID)
	if err != nil {
		return nil, apptErr(err)
	}
	if callerRole == "patient" && a.PatientID != callerID {
		return nil, ErrForbidden
	}
	if (callerRole == "doctor" || callerRole == "secretary") && a.DoctorID != callerID {
		return nil, ErrForbidden
	}
	terminal := map[string]bool{
		StatusRejected: true, StatusCompleted: true,
		StatusCancelled: true, StatusNoShow: true,
	}
	if terminal[a.Status] {
		return nil, ErrInvalidTransition
	}
	a.Status = StatusCancelled
	if err := s.repo.Save(a); err != nil {
		return nil, err
	}
	s.notifier.Emit(a.PatientID, "appointment_cancelled",
		"Appointment Cancelled", "Your appointment has been cancelled.", nil)
	return s.detailRow(a.ID)
}

func (s *Service) SendReady(apptID, doctorID uint) error {
	a, err := s.repo.FindByID(apptID)
	if err != nil {
		return apptErr(err)
	}
	if a.DoctorID != doctorID {
		return ErrForbidden
	}
	if a.Status != StatusApproved {
		return ErrInvalidTransition
	}
	if err := s.repo.CreateEvent(&NotificationEvent{
		AppointmentID: a.ID,
		PatientID:     a.PatientID,
		DoctorID:      a.DoctorID,
		Type:          "ready",
	}); err != nil {
		return err
	}
	s.notifier.Emit(a.PatientID, "appointment_ready",
		"Doctor is Ready", "The doctor is ready to see you.", nil)
	return nil
}

// ── internals ─────────────────────────────────────────────────────────────

func (s *Service) detailRow(id uint) (*AppointmentResponse, error) {
	row, err := s.repo.FindByIDWithDetails(id)
	if err != nil {
		return nil, err
	}
	resp := toResponse(*row)
	return &resp, nil
}

func apptErr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	return err
}
