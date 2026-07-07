package appointments

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/sba/rendez-vous-api/internal/features/clinicpatients"
	"github.com/sba/rendez-vous-api/internal/features/doctors"
	"github.com/sba/rendez-vous-api/internal/features/familymembers"
	"github.com/sba/rendez-vous-api/internal/features/workinghours"
	"github.com/sba/rendez-vous-api/internal/shared/notifier"
)

var (
	ErrDoctorNotActive      = errors.New("doctor is not active or verified")
	ErrNoActiveSubscription = errors.New("doctor does not have an active subscription")
	ErrInvalidDate          = errors.New("invalid date format, expected YYYY-MM-DD")
	ErrInvalidPeriod        = errors.New("invalid period, expected day or week")
	ErrInvalidTime          = errors.New("invalid time format, expected HH:MM")
	ErrDateRequired         = errors.New("date is required")
	ErrTimeRequired         = errors.New("time is required for datetime mode")
	ErrTimeNotAllowed       = errors.New("time must not be set for queue mode")
	ErrNotWorkingDay        = errors.New("doctor has no active shifts on that day")
	ErrTimeOutsideShift     = errors.New("requested time is outside any active shift")
	ErrSlotConflict         = errors.New("that time slot is already taken")
	ErrCapacityReached      = errors.New("queue is full for that date")
	ErrAlreadyBooked        = errors.New("you already have an active appointment with this doctor on that date")
	ErrInvalidFamilyMember  = errors.New("invalid family member")
	ErrForbidden            = errors.New("action not allowed")
	ErrNotFound             = errors.New("appointment not found")
	ErrInvalidTransition    = errors.New("invalid status transition")
	ErrOnVacation           = errors.New("doctor is on vacation on this date")
	ErrInvalidPatientTarget = errors.New("provide exactly one of patient_id, clinic_patient_id, or offline_patient")
)

// SubscriptionChecker is defined here to avoid importing the subscriptions package.
type SubscriptionChecker interface {
	IsActive(doctorID uint) (bool, error)
}

// VacationChecker reports whether a doctor is unavailable due to vacation.
type VacationChecker interface {
	IsDateBlocked(doctorID uint, date string) (bool, error)
}

type ClinicPatientStore interface {
	FindByIDAndClinic(id, clinicID uint) (*clinicpatients.ClinicPatient, error)
	FindOrCreate(clinicID, createdByUserID uint, inline clinicpatients.OfflinePatientInline) (*clinicpatients.ClinicPatient, error)
}

type Service struct {
	repo              AppointmentStore
	docRepo           doctors.DoctorLookup
	whRepo            workinghours.ShiftLookup
	subCheck          SubscriptionChecker // nil disables subscription enforcement
	vacationCheck     VacationChecker     // nil disables vacation enforcement
	notifier          notifier.Emitter
	familyRepo        familymembers.Store // nil skips family-member validation
	clinicPatientRepo ClinicPatientStore  // nil disables offline booking
}

func NewService(
	repo AppointmentStore,
	docRepo doctors.DoctorLookup,
	whRepo workinghours.ShiftLookup,
	subCheck SubscriptionChecker,
	vacationCheck VacationChecker,
	n notifier.Emitter,
	familyRepo familymembers.Store,
	clinicPatientRepo ClinicPatientStore,
) *Service {
	return &Service{
		repo:              repo,
		docRepo:           docRepo,
		whRepo:            whRepo,
		subCheck:          subCheck,
		vacationCheck:     vacationCheck,
		notifier:          n,
		familyRepo:        familyRepo,
		clinicPatientRepo: clinicPatientRepo,
	}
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

func (s *Service) ensureNotOnVacation(doctorID uint, dateStr string) error {
	if s.vacationCheck == nil {
		return nil
	}
	blocked, err := s.vacationCheck.IsDateBlocked(doctorID, dateStr)
	if err != nil {
		return err
	}
	if blocked {
		return ErrOnVacation
	}
	return nil
}

func (s *Service) notifyPatient(patientID *uint, eventType string, params map[string]string, data map[string]interface{}) {
	if patientID == nil || *patientID == 0 {
		return
	}
	s.notifier.Emit(*patientID, eventType, params, data)
}

func (s *Service) resolveManualPatient(doc *doctors.Doctor, createdByUserID uint, req ManualCreateReq) (*uint, *uint, error) {
	sources := 0
	if req.PatientID != nil && *req.PatientID > 0 {
		sources++
	}
	if req.ClinicPatientID != nil && *req.ClinicPatientID > 0 {
		sources++
	}
	if req.OfflinePatient != nil {
		sources++
	}
	if sources != 1 {
		return nil, nil, ErrInvalidPatientTarget
	}

	if req.PatientID != nil && *req.PatientID > 0 {
		pid := *req.PatientID
		return &pid, nil, nil
	}

	if doc.ClinicID == nil {
		return nil, nil, clinicpatients.ErrNoClinic
	}
	if s.clinicPatientRepo == nil {
		return nil, nil, clinicpatients.ErrNoClinic
	}

	if req.ClinicPatientID != nil && *req.ClinicPatientID > 0 {
		cp, err := s.clinicPatientRepo.FindByIDAndClinic(*req.ClinicPatientID, *doc.ClinicID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, nil, clinicpatients.ErrNotFound
			}
			return nil, nil, err
		}
		id := cp.ID
		return nil, &id, nil
	}

	cp, err := s.clinicPatientRepo.FindOrCreate(*doc.ClinicID, createdByUserID, *req.OfflinePatient)
	if err != nil {
		return nil, nil, err
	}
	id := cp.ID
	return nil, &id, nil
}

// ── Manual create (doctor/secretary books for patient) ────────────────────

func (s *Service) CreateManual(doctorID, createdByUserID uint, req ManualCreateReq) (*AppointmentResponse, error) {
	doc, err := s.docRepo.FindByID(doctorID)
	if err != nil {
		return nil, ErrNotFound
	}

	patientID, clinicPatientID, err := s.resolveManualPatient(doc, createdByUserID, req)
	if err != nil {
		return nil, err
	}

	apptDate, err := parseDate(req.Date)
	if err != nil {
		return nil, err
	}
	if err := s.ensureNotOnVacation(doctorID, req.Date); err != nil {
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
		ClinicPatientID: clinicPatientID,
		Mode:            doc.AppointmentMode,
		Status:          StatusApproved,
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

	if err := s.repo.Create(appt); err != nil {
		return nil, err
	}

	return s.detailRow(appt.ID)
}

// ── Request (patient books) ───────────────────────────────────────────────

func (s *Service) Request(patientID uint, req RequestAppointmentReq) (*AppointmentResponse, error) {
	doc, err := s.docRepo.FindByID(req.DoctorID)
	if err != nil {
		return nil, ErrDoctorNotActive
	}

	apptDate, err := parseDate(req.Date)
	if err != nil {
		return nil, err
	}
	if err := s.ensureNotOnVacation(doc.ID, req.Date); err != nil {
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
		PatientID:       &patientID,
		Mode:            doc.AppointmentMode,
		Status:          StatusPending,
		AppointmentDate: apptDate,
		Notes:           req.Notes,
	}

	if req.FamilyMemberID != nil {
		if s.familyRepo == nil {
			return nil, ErrInvalidFamilyMember
		}
		member, err := s.familyRepo.FindByIDAndPatient(*req.FamilyMemberID, patientID)
		if err != nil {
			return nil, ErrInvalidFamilyMember
		}
		appt.FamilyMemberID = &member.ID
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

	booked, err := s.repo.PatientAlreadyBooked(patientID, doc.ID, req.Date, appt.FamilyMemberID)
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
	s.notifier.Emit(doc.UserID, "appointment_requested", nil,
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
		if row.PatientID == nil {
			return false
		}
		return *row.PatientID == callerID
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
	// If patient requested the reschedule, adopt their proposed dates.
	if a.Status == StatusRescheduled &&
		a.RescheduleInitiatedBy != nil && *a.RescheduleInitiatedBy == "patient" {
		if a.RescheduleDate != nil {
			a.AppointmentDate = *a.RescheduleDate
		}
		if a.RescheduleTime != nil {
			a.AppointmentTime = a.RescheduleTime
		}
		a.RescheduleDate = nil
		a.RescheduleTime = nil
		a.RescheduleInitiatedBy = nil
	}
	a.Status = StatusApproved
	if err := s.repo.Save(a); err != nil {
		return nil, err
	}
	s.notifyPatient(a.PatientID, "appointment_approved", nil, nil)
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
	s.notifyPatient(a.PatientID, "appointment_rejected", nil, nil)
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
	if err := s.ensureNotOnVacation(doctorID, req.Date); err != nil {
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
	s.notifyPatient(a.PatientID, "appointment_rescheduled", nil, nil)
	return s.detailRow(a.ID)
}

func ownsPatient(a *Appointment, patientID uint) bool {
	return a.PatientID != nil && *a.PatientID == patientID
}

func (s *Service) AcceptReschedule(apptID, patientID uint) (*AppointmentResponse, error) {
	a, err := s.repo.FindByID(apptID)
	if err != nil {
		return nil, apptErr(err)
	}
	if !ownsPatient(a, patientID) {
		return nil, ErrForbidden
	}
	if a.Status != StatusRescheduled {
		return nil, ErrInvalidTransition
	}
	// Patient cannot accept their own reschedule request — only doctor-initiated ones
	if a.RescheduleInitiatedBy != nil && *a.RescheduleInitiatedBy == "patient" {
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
	if !ownsPatient(a, patientID) {
		return nil, ErrForbidden
	}
	if a.Status != StatusRescheduled {
		return nil, ErrInvalidTransition
	}
	// Patient cannot reject their own reschedule request via this endpoint — use cancel instead
	if a.RescheduleInitiatedBy != nil && *a.RescheduleInitiatedBy == "patient" {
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
	if callerRole == "patient" && !ownsPatient(a, callerID) {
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
	s.notifyPatient(a.PatientID, "appointment_cancelled", nil, nil)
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
	if a.PatientID != nil {
		if err := s.repo.CreateEvent(&NotificationEvent{
			AppointmentID: a.ID,
			PatientID:     a.PatientID,
			DoctorID:      a.DoctorID,
			Type:          "ready",
		}); err != nil {
			return err
		}
	}
	s.notifyPatient(a.PatientID, "appointment_ready", nil, nil)
	return nil
}

// ── Patient-initiated reschedule ──────────────────────────────────────────

func (s *Service) PatientRequestReschedule(apptID, patientID uint, req RescheduleReq) (*AppointmentResponse, error) {
	a, err := s.repo.FindByID(apptID)
	if err != nil {
		return nil, apptErr(err)
	}
	if !ownsPatient(a, patientID) {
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
	by := "patient"
	a.RescheduleInitiatedBy = &by
	if err := s.repo.Save(a); err != nil {
		return nil, err
	}
	doc, _ := s.docRepo.FindByID(a.DoctorID)
	if doc != nil {
		s.notifier.Emit(doc.UserID, "reschedule_requested", nil,
			map[string]interface{}{"appointment_id": a.ID})
	}
	return s.detailRow(a.ID)
}

// ── Share consent ─────────────────────────────────────────────────────────

func (s *Service) ShareConsent(apptID, patientID uint) (*AppointmentResponse, error) {
	a, err := s.repo.FindByID(apptID)
	if err != nil {
		return nil, apptErr(err)
	}
	if !ownsPatient(a, patientID) {
		return nil, ErrForbidden
	}
	terminal := map[string]bool{
		StatusRejected: true, StatusCompleted: true,
		StatusCancelled: true, StatusNoShow: true,
	}
	if terminal[a.Status] {
		return nil, ErrInvalidTransition
	}
	now := time.Now()
	a.ConsentSharedAt = &now
	if err := s.repo.Save(a); err != nil {
		return nil, err
	}
	return s.detailRow(a.ID)
}

func (s *Service) RevokeConsent(apptID, patientID uint) (*AppointmentResponse, error) {
	a, err := s.repo.FindByID(apptID)
	if err != nil {
		return nil, apptErr(err)
	}
	if !ownsPatient(a, patientID) {
		return nil, ErrForbidden
	}
	if a.ConsentSharedAt == nil {
		return nil, ErrInvalidTransition
	}
	a.ConsentSharedAt = nil
	if err := s.repo.Save(a); err != nil {
		return nil, err
	}
	return s.detailRow(a.ID)
}

// ── Doctor stats ──────────────────────────────────────────────────────────

func (s *Service) GetStats(doctorID uint, dateStr, period string) (*StatsRow, error) {
	ref := time.Now()
	if dateStr != "" {
		d, err := parseDate(dateStr)
		if err != nil {
			return nil, ErrInvalidDate
		}
		ref = d
	}
	switch period {
	case "", "day":
		period = "day"
	case "week":
	default:
		return nil, ErrInvalidPeriod
	}
	return s.repo.StatsForDoctor(doctorID, ref, period)
}

// ── Available slots ───────────────────────────────────────────────────────

func (s *Service) AvailableSlots(doctorID uint, dateStr string) (*AvailableSlotsResponse, error) {
	doc, err := s.docRepo.FindByID(doctorID)
	if err != nil {
		return nil, ErrDoctorNotActive
	}
	apptDate, err := parseDate(dateStr)
	if err != nil {
		return nil, err
	}
	dayOfWeek := uint8(apptDate.Weekday())
	shifts, err := s.whRepo.FindEnabledForDay(doc.ID, dayOfWeek)
	if err != nil {
		return nil, err
	}

	resp := &AvailableSlotsResponse{Mode: doc.AppointmentMode, Date: dateStr}

	if err := s.ensureNotOnVacation(doc.ID, dateStr); err != nil {
		if errors.Is(err, ErrOnVacation) {
			if doc.AppointmentMode == doctors.ModeQueue {
				resp.QueueInfo = &QueueInfo{Capacity: doc.QueueCapacity, CurrentCount: 0, Available: false}
				resp.Available = false
				resp.AppointmentCount = 0
				resp.TotalCapacity = doc.QueueCapacity
				return resp, nil
			}
			resp.AvailableSlots = []string{}
			resp.Available = false
			return resp, nil
		}
		return nil, err
	}

	if doc.AppointmentMode == doctors.ModeQueue {
		if len(shifts) == 0 {
			resp.QueueInfo = &QueueInfo{Capacity: doc.QueueCapacity, CurrentCount: 0, Available: false}
			resp.Available = false
			resp.AppointmentCount = 0
			resp.TotalCapacity = doc.QueueCapacity
			return resp, nil
		}
		count, err := s.repo.CountActiveForDate(doc.ID, dateStr)
		if err != nil {
			return nil, err
		}
		available := doc.QueueCapacity == nil || int(count) < *doc.QueueCapacity
		resp.QueueInfo = &QueueInfo{
			Capacity:     doc.QueueCapacity,
			CurrentCount: count,
			Available:    available,
		}
		resp.Available = available
		resp.AppointmentCount = count
		resp.TotalCapacity = doc.QueueCapacity
		return resp, nil
	}

	// datetime mode
	if len(shifts) == 0 {
		resp.AvailableSlots = []string{}
		resp.Available = false
		return resp, nil
	}
	booked, err := s.repo.FindBookedTimesForDate(doc.ID, dateStr)
	if err != nil {
		return nil, err
	}
	bookedSet := make(map[string]bool, len(booked))
	for _, t := range booked {
		bookedSet[t] = true
	}
	intervalMins := 30
	if doc.AveragePatientDurationMinutes != nil && *doc.AveragePatientDurationMinutes > 0 {
		intervalMins = *doc.AveragePatientDurationMinutes
	}
	var slots []string
	totalSlots := 0
	for _, sh := range shifts {
		startM := hhmmToMinutes(sh.StartTime)
		endM := hhmmToMinutes(sh.EndTime)
		for t := startM; t+intervalMins <= endM; t += intervalMins {
			totalSlots++
			slot := minutesToHHMM(t)
			if !bookedSet[slot] {
				slots = append(slots, slot)
			}
		}
	}
	if slots == nil {
		slots = []string{}
	}
	resp.AvailableSlots = slots
	resp.Available = len(slots) > 0
	resp.AppointmentCount = int64(len(booked))
	resp.TotalCapacity = &totalSlots
	return resp, nil
}

func (s *Service) AvailableDays(doctorID uint, fromStr string, days int) (*DayAvailabilityBatchResponse, error) {
	if days <= 0 {
		days = 7
	}
	if days > 14 {
		days = 14
	}
	from, err := parseDate(fromStr)
	if err != nil {
		return nil, err
	}
	batch := &DayAvailabilityBatchResponse{Days: make([]DayAvailabilityItem, 0, days)}
	for i := 0; i < days; i++ {
		dateStr := from.AddDate(0, 0, i).Format("2006-01-02")
		day, err := s.AvailableSlots(doctorID, dateStr)
		if err != nil {
			return nil, err
		}
		if batch.Mode == "" {
			batch.Mode = day.Mode
		}
		batch.Days = append(batch.Days, DayAvailabilityItem{
			Date:             day.Date,
			Available:        day.Available,
			AppointmentCount: day.AppointmentCount,
			TotalCapacity:    day.TotalCapacity,
		})
	}
	return batch, nil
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
