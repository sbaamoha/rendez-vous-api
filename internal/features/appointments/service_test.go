package appointments

import (
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/sba/rendez-vous-api/internal/features/doctors"
	"github.com/sba/rendez-vous-api/internal/features/workinghours"
	"github.com/sba/rendez-vous-api/internal/shared/notifier"
)

// ── Mock doctor lookup ─────────────────────────────────────────────────────

type mockDocRepo struct {
	docs map[uint]*doctors.Doctor
}

func newMockDocRepo(docs ...*doctors.Doctor) *mockDocRepo {
	m := &mockDocRepo{docs: make(map[uint]*doctors.Doctor)}
	for _, d := range docs {
		m.docs[d.ID] = d
	}
	return m
}

func (m *mockDocRepo) FindByID(id uint) (*doctors.Doctor, error) {
	d, ok := m.docs[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return d, nil
}

// ── Mock shift lookup ──────────────────────────────────────────────────────

type mockWHRepo struct {
	shifts map[uint]map[uint8][]workinghours.WorkingHour
}

func newMockWHRepo() *mockWHRepo {
	return &mockWHRepo{shifts: make(map[uint]map[uint8][]workinghours.WorkingHour)}
}

func (m *mockWHRepo) addShift(doctorID uint, day uint8, start, end string) {
	if m.shifts[doctorID] == nil {
		m.shifts[doctorID] = make(map[uint8][]workinghours.WorkingHour)
	}
	m.shifts[doctorID][day] = append(m.shifts[doctorID][day], workinghours.WorkingHour{
		DoctorID: doctorID, DayOfWeek: day, StartTime: start, EndTime: end, IsEnabled: true,
	})
}

func (m *mockWHRepo) FindEnabledForDay(doctorID uint, day uint8) ([]workinghours.WorkingHour, error) {
	if m.shifts[doctorID] == nil {
		return nil, nil
	}
	return m.shifts[doctorID][day], nil
}

// ── Mock appointment store (implements full AppointmentStore) ──────────────

type mockApptStore struct {
	appts  map[uint]*Appointment
	events []NotificationEvent
	nextID uint
}

func newMockApptStore() *mockApptStore {
	return &mockApptStore{appts: make(map[uint]*Appointment), nextID: 1}
}

func (m *mockApptStore) Create(a *Appointment) error {
	a.ID = m.nextID
	a.CreatedAt = time.Now()
	m.nextID++
	cp := *a
	m.appts[a.ID] = &cp
	return nil
}

func (m *mockApptStore) FindByID(id uint) (*Appointment, error) {
	a, ok := m.appts[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	cp := *a
	return &cp, nil
}

func (m *mockApptStore) Save(a *Appointment) error {
	cp := *a
	m.appts[a.ID] = &cp
	return nil
}

func (m *mockApptStore) CountActiveForDate(doctorID uint, date string) (int64, error) {
	var count int64
	for _, a := range m.appts {
		if a.DoctorID == doctorID && a.AppointmentDate.Format("2006-01-02") == date {
			for _, s := range ActiveStatuses {
				if a.Status == s {
					count++
					break
				}
			}
		}
	}
	return count, nil
}

func (m *mockApptStore) ExistsConflict(doctorID uint, date, timeStr string) (bool, error) {
	for _, a := range m.appts {
		if a.DoctorID == doctorID &&
			a.AppointmentDate.Format("2006-01-02") == date &&
			a.AppointmentTime != nil && *a.AppointmentTime == timeStr {
			for _, s := range ActiveStatuses {
				if a.Status == s {
					return true, nil
				}
			}
		}
	}
	return false, nil
}

func (m *mockApptStore) PatientAlreadyBooked(patientID, doctorID uint, date string, familyMemberID *uint) (bool, error) {
	for _, a := range m.appts {
		if a.PatientID != nil && *a.PatientID == patientID && a.DoctorID == doctorID &&
			a.AppointmentDate.Format("2006-01-02") == date {
			for _, s := range ActiveStatuses {
				if a.Status == s {
					return true, nil
				}
			}
		}
	}
	return false, nil
}

func (m *mockApptStore) CreateEvent(e *NotificationEvent) error {
	m.events = append(m.events, *e)
	return nil
}

func (m *mockApptStore) FindByIDWithDetails(id uint) (*appointmentRow, error) {
	a, ok := m.appts[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return &appointmentRow{
		ID:                    a.ID,
		DoctorID:              a.DoctorID,
		PatientID:             a.PatientID,
		Mode:                  a.Mode,
		Status:                a.Status,
		AppointmentDate:       a.AppointmentDate,
		AppointmentTime:       a.AppointmentTime,
		QueueNumber:           a.QueueNumber,
		EstimatedArrivalTime:  a.EstimatedArrivalTime,
		Notes:                 a.Notes,
		RejectionReason:       a.RejectionReason,
		RescheduleDate:        a.RescheduleDate,
		RescheduleTime:        a.RescheduleTime,
		RescheduleInitiatedBy: a.RescheduleInitiatedBy,
		ConsentSharedAt:       a.ConsentSharedAt,
		CreatedAt:             a.CreatedAt,
	}, nil
}

func (m *mockApptStore) FindByPatientID(patientID uint, f ListFilters) ([]appointmentRow, error) {
	var rows []appointmentRow
	for _, a := range m.appts {
		if a.PatientID != nil && *a.PatientID == patientID {
			rows = append(rows, appointmentRow{ID: a.ID, PatientID: a.PatientID, DoctorID: a.DoctorID})
		}
	}
	return rows, nil
}

func (m *mockApptStore) FindByDoctorID(doctorID uint, f ListFilters) ([]appointmentRow, error) {
	var rows []appointmentRow
	for _, a := range m.appts {
		if a.DoctorID == doctorID {
			rows = append(rows, appointmentRow{ID: a.ID, PatientID: a.PatientID, DoctorID: a.DoctorID})
		}
	}
	return rows, nil
}

func (m *mockApptStore) FindBookedTimesForDate(doctorID uint, date string) ([]string, error) {
	var times []string
	for _, a := range m.appts {
		if a.DoctorID != doctorID || a.AppointmentTime == nil {
			continue
		}
		if a.AppointmentDate.Format("2006-01-02") != date {
			continue
		}
		active := false
		for _, s := range ActiveStatuses {
			if a.Status == s {
				active = true
				break
			}
		}
		if active {
			times = append(times, *a.AppointmentTime)
		}
	}
	return times, nil
}

func (m *mockApptStore) StatsForDoctor(doctorID uint, ref time.Time, period string) (*StatsRow, error) {
	day := ref.Format("2006-01-02")
	weekday := int(ref.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	weekStart := ref.AddDate(0, 0, -(weekday - 1)).Format("2006-01-02")
	weekEnd := ref.AddDate(0, 0, 7-weekday).Format("2006-01-02")

	var stats StatsRow
	for _, a := range m.appts {
		if a.DoctorID != doctorID {
			continue
		}
		dateStr := a.AppointmentDate.Format("2006-01-02")
		inDay := dateStr == day
		inWeek := dateStr >= weekStart && dateStr <= weekEnd
		match := inDay
		if period == "week" {
			match = inWeek
		}
		if match {
			switch a.Status {
			case StatusPending:
				stats.TodayPending++
				stats.TodayTotal++
			case StatusApproved:
				stats.TodayApproved++
				stats.TodayTotal++
			case StatusRescheduled:
				stats.TodayTotal++
			}
		}
		if inWeek {
			switch a.Status {
			case StatusPending, StatusApproved, StatusRescheduled:
				stats.ThisWeekTotal++
			}
		}
		if a.Status == StatusCompleted {
			stats.TotalCompleted++
		}
	}
	return &stats, nil
}

// ── Helpers ────────────────────────────────────────────────────────────────

func intPtr(v int) *int        { return &v }
func strPtr(v string) *string  { return &v }

const testDate = "2024-06-03" // Monday (day 1)

func testDoc(mode string) *doctors.Doctor {
	return &doctors.Doctor{
		ID: 1, IsActive: true, IsVerified: true,
		AppointmentMode:               mode,
		QueueCapacity:                 intPtr(10),
		AveragePatientDurationMinutes: intPtr(15),
	}
}

func buildSvc(mode string) (*Service, *mockApptStore, *mockWHRepo) {
	docRepo := newMockDocRepo(testDoc(mode))
	whRepo := newMockWHRepo()
	whRepo.addShift(1, 1 /* Monday */, "08:00", "17:00")
	store := newMockApptStore()
	svc := NewService(store, docRepo, whRepo, nil, nil, &notifier.NoOp{}, nil, nil)
	return svc, store, whRepo
}

// ── Tests ──────────────────────────────────────────────────────────────────

func TestRequest_Datetime_Success(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	resp, err := svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.AppointmentTime == nil || *resp.AppointmentTime != "09:00" {
		t.Error("appointment_time not set correctly")
	}
}

func TestRequest_Datetime_TimeRequired(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	_, err := svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate})
	if err != ErrTimeRequired {
		t.Fatalf("expected ErrTimeRequired, got %v", err)
	}
}

func TestRequest_Datetime_TimeOutsideShift(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	_, err := svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("20:00")})
	if err != ErrTimeOutsideShift {
		t.Fatalf("expected ErrTimeOutsideShift, got %v", err)
	}
}

func TestRequest_Datetime_SlotConflict(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})
	_, err := svc.Request(11, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})
	if err != ErrSlotConflict {
		t.Fatalf("expected ErrSlotConflict, got %v", err)
	}
}

func TestRequest_Queue_Success(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeQueue)
	resp, err := svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.QueueNumber == nil || *resp.QueueNumber != 1 {
		t.Errorf("expected queue_number=1, got %v", resp.QueueNumber)
	}
	if resp.EstimatedArrivalTime == nil || *resp.EstimatedArrivalTime != "08:00" {
		t.Errorf("expected eta=08:00, got %v", resp.EstimatedArrivalTime)
	}
}

func TestRequest_Queue_SecondPatient(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeQueue)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate})
	resp, err := svc.Request(11, RequestAppointmentReq{DoctorID: 1, Date: testDate})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.QueueNumber == nil || *resp.QueueNumber != 2 {
		t.Errorf("expected queue_number=2, got %v", resp.QueueNumber)
	}
	if resp.EstimatedArrivalTime == nil || *resp.EstimatedArrivalTime != "08:15" {
		t.Errorf("expected eta=08:15, got %v", resp.EstimatedArrivalTime)
	}
}

func TestRequest_Queue_TimeNotAllowed(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeQueue)
	_, err := svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})
	if err != ErrTimeNotAllowed {
		t.Fatalf("expected ErrTimeNotAllowed, got %v", err)
	}
}

func TestRequest_NotWorkingDay(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	_, err := svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: "2024-06-01", Time: strPtr("09:00")})
	if err != ErrNotWorkingDay {
		t.Fatalf("expected ErrNotWorkingDay, got %v", err)
	}
}

func TestRequest_DoctorNotFound(t *testing.T) {
	svc := NewService(newMockApptStore(), newMockDocRepo(), newMockWHRepo(), nil, nil, &notifier.NoOp{}, nil, nil)
	_, err := svc.Request(10, RequestAppointmentReq{DoctorID: 999, Date: testDate, Time: strPtr("09:00")})
	if err != ErrDoctorNotActive {
		t.Fatalf("expected ErrDoctorNotActive for unknown doctor, got %v", err)
	}
}

func TestRequest_AlreadyBooked(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})
	_, err := svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("10:00")})
	if err != ErrAlreadyBooked {
		t.Fatalf("expected ErrAlreadyBooked, got %v", err)
	}
}

func TestApprove_Success(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})
	resp, err := svc.Approve(1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status != StatusApproved {
		t.Errorf("expected approved, got %s", resp.Status)
	}
}

func TestApprove_WrongDoctor(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})
	_, err := svc.Approve(1, 999)
	if err != ErrForbidden {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestReject_Success(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})
	resp, err := svc.Reject(1, 1, "no availability")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status != StatusRejected {
		t.Errorf("expected rejected, got %s", resp.Status)
	}
}

func TestCancel_ByPatient(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})
	resp, err := svc.Cancel(1, 10, "patient")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status != StatusCancelled {
		t.Errorf("expected cancelled, got %s", resp.Status)
	}
}

func TestCancel_TerminalState(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})
	svc.Reject(1, 1, "reason")
	_, err := svc.Cancel(1, 10, "patient")
	if err != ErrInvalidTransition {
		t.Fatalf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestSendReady_Success(t *testing.T) {
	svc, store, _ := buildSvc(doctors.ModeDateTime)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})
	svc.Approve(1, 1)
	if err := svc.SendReady(1, 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(store.events) != 1 {
		t.Errorf("expected 1 event, got %d", len(store.events))
	}
}

func TestSendReady_RequiresApproved(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})
	if err := svc.SendReady(1, 1); err != ErrInvalidTransition {
		t.Fatalf("expected ErrInvalidTransition, got %v", err)
	}
}

// ── PatientRequestReschedule ──────────────────────────────────────────────

func TestPatientRequestReschedule_FromPending(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})

	resp, err := svc.PatientRequestReschedule(1, 10, RescheduleReq{Date: "2024-06-10"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status != StatusRescheduled {
		t.Errorf("expected rescheduled, got %s", resp.Status)
	}
	if resp.RescheduleInitiatedBy == nil || *resp.RescheduleInitiatedBy != "patient" {
		t.Errorf("expected reschedule_initiated_by=patient, got %v", resp.RescheduleInitiatedBy)
	}
	if resp.RescheduleDate == nil || *resp.RescheduleDate != "2024-06-10" {
		t.Errorf("expected reschedule_date=2024-06-10, got %v", resp.RescheduleDate)
	}
}

func TestPatientRequestReschedule_FromApproved(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})
	svc.Approve(1, 1)

	resp, err := svc.PatientRequestReschedule(1, 10, RescheduleReq{Date: "2024-06-10"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status != StatusRescheduled {
		t.Errorf("expected rescheduled, got %s", resp.Status)
	}
}

func TestPatientRequestReschedule_WithTime(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})

	resp, err := svc.PatientRequestReschedule(1, 10, RescheduleReq{Date: "2024-06-10", Time: strPtr("14:00")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.RescheduleTime == nil || *resp.RescheduleTime != "14:00" {
		t.Errorf("expected reschedule_time=14:00, got %v", resp.RescheduleTime)
	}
}

func TestPatientRequestReschedule_WrongPatient(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})

	_, err := svc.PatientRequestReschedule(1, 99, RescheduleReq{Date: "2024-06-10"})
	if err != ErrForbidden {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestPatientRequestReschedule_TerminalStatus(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})
	svc.Reject(1, 1, "no slot")

	_, err := svc.PatientRequestReschedule(1, 10, RescheduleReq{Date: "2024-06-10"})
	if err != ErrInvalidTransition {
		t.Fatalf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestPatientRequestReschedule_InvalidDate(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})

	_, err := svc.PatientRequestReschedule(1, 10, RescheduleReq{Date: "not-a-date"})
	if err != ErrInvalidDate {
		t.Fatalf("expected ErrInvalidDate, got %v", err)
	}
}

func TestPatientRequestReschedule_InvalidTime(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})

	_, err := svc.PatientRequestReschedule(1, 10, RescheduleReq{Date: "2024-06-10", Time: strPtr("99:99")})
	if err != ErrInvalidTime {
		t.Fatalf("expected ErrInvalidTime, got %v", err)
	}
}

func TestPatientRequestReschedule_NotFound(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)

	_, err := svc.PatientRequestReschedule(999, 10, RescheduleReq{Date: "2024-06-10"})
	if err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

// ── Approve adopts patient-initiated reschedule dates ────────────────────

func TestApprove_PatientInitiated_CopiesDates(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})
	svc.PatientRequestReschedule(1, 10, RescheduleReq{Date: "2024-06-10", Time: strPtr("11:00")})

	resp, err := svc.Approve(1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status != StatusApproved {
		t.Errorf("expected approved, got %s", resp.Status)
	}
	if resp.AppointmentDate != "2024-06-10" {
		t.Errorf("expected appointment_date=2024-06-10, got %s", resp.AppointmentDate)
	}
	if resp.AppointmentTime == nil || *resp.AppointmentTime != "11:00" {
		t.Errorf("expected appointment_time=11:00, got %v", resp.AppointmentTime)
	}
	if resp.RescheduleDate != nil {
		t.Error("reschedule_date should be cleared after approve")
	}
	if resp.RescheduleInitiatedBy != nil {
		t.Error("reschedule_initiated_by should be cleared after approve")
	}
}

func TestApprove_DoctorInitiated_DoesNotCopyDates(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})
	// Doctor proposes reschedule (initiated_by = "doctor", not "patient")
	svc.Reschedule(1, 1, RescheduleReq{Date: "2024-06-10", Time: strPtr("11:00")})

	// Patient accepts (AcceptReschedule), not Approve — just confirm Approve
	// on a doctor-initiated reschedule does NOT move dates.
	resp, err := svc.Approve(1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Original date should remain unchanged (approve doesn't copy doctor-proposed dates)
	if resp.AppointmentDate != testDate {
		t.Errorf("expected original date %s, got %s", testDate, resp.AppointmentDate)
	}
}

// ── ShareConsent ──────────────────────────────────────────────────────────

func TestShareConsent_Success(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})

	resp, err := svc.ShareConsent(1, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ConsentSharedAt == nil {
		t.Error("expected consent_shared_at to be set")
	}
}

func TestShareConsent_WrongPatient(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})

	_, err := svc.ShareConsent(1, 99)
	if err != ErrForbidden {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestShareConsent_TerminalStatus(t *testing.T) {
	for _, status := range []string{StatusRejected, StatusCancelled, StatusCompleted, StatusNoShow} {
		svc, _, _ := buildSvc(doctors.ModeDateTime)
		svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})
		switch status {
		case StatusRejected:
			svc.Reject(1, 1, "reason")
		case StatusCancelled:
			svc.Cancel(1, 10, "patient")
		case StatusCompleted:
			svc.Approve(1, 1)
			svc.Complete(1, 1)
		case StatusNoShow:
			svc.Approve(1, 1)
			svc.NoShow(1, 1)
		}
		_, err := svc.ShareConsent(1, 10)
		if err != ErrInvalidTransition {
			t.Errorf("status=%s: expected ErrInvalidTransition, got %v", status, err)
		}
	}
}

func TestShareConsent_NotFound(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	_, err := svc.ShareConsent(999, 10)
	if err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

// ── AvailableSlots ────────────────────────────────────────────────────────

func buildSlotsDoc(mode string, capacity *int, avgMins *int) *doctors.Doctor {
	return &doctors.Doctor{
		ID: 1, IsActive: true, IsVerified: true,
		AppointmentMode:               mode,
		QueueCapacity:                 capacity,
		AveragePatientDurationMinutes: avgMins,
	}
}

func TestAvailableSlots_DateTime_AllFree(t *testing.T) {
	// Shift 08:00-09:00, 30-min interval → 08:00 and 08:30
	docRepo := newMockDocRepo(buildSlotsDoc(doctors.ModeDateTime, nil, intPtr(30)))
	whRepo := newMockWHRepo()
	whRepo.addShift(1, 1 /* Monday */, "08:00", "09:00")
	store := newMockApptStore()
	svc := NewService(store, docRepo, whRepo, nil, nil, &notifier.NoOp{}, nil, nil)

	resp, err := svc.AvailableSlots(1, testDate) // testDate is a Monday
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Mode != doctors.ModeDateTime {
		t.Errorf("expected mode=datetime, got %s", resp.Mode)
	}
	if len(resp.AvailableSlots) != 2 {
		t.Fatalf("expected 2 slots, got %d: %v", len(resp.AvailableSlots), resp.AvailableSlots)
	}
	if resp.AvailableSlots[0] != "08:00" || resp.AvailableSlots[1] != "08:30" {
		t.Errorf("unexpected slots: %v", resp.AvailableSlots)
	}
}

func TestAvailableSlots_DateTime_SomeBooked(t *testing.T) {
	// Shift 08:00-09:30, 30-min → 08:00, 08:30, 09:00
	// Book 08:00 → only 08:30 and 09:00 returned
	docRepo := newMockDocRepo(buildSlotsDoc(doctors.ModeDateTime, nil, intPtr(30)))
	whRepo := newMockWHRepo()
	whRepo.addShift(1, 1, "08:00", "09:30")
	store := newMockApptStore()
	svc := NewService(store, docRepo, whRepo, nil, nil, &notifier.NoOp{}, nil, nil)

	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("08:00")})

	resp, err := svc.AvailableSlots(1, testDate)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, s := range resp.AvailableSlots {
		if s == "08:00" {
			t.Error("booked slot 08:00 should not appear in available slots")
		}
	}
	if len(resp.AvailableSlots) != 2 {
		t.Fatalf("expected 2 remaining slots, got %d: %v", len(resp.AvailableSlots), resp.AvailableSlots)
	}
}

func TestAvailableSlots_DateTime_DefaultInterval30(t *testing.T) {
	// AveragePatientDurationMinutes=nil → default 30 min
	docRepo := newMockDocRepo(buildSlotsDoc(doctors.ModeDateTime, nil, nil))
	whRepo := newMockWHRepo()
	whRepo.addShift(1, 1, "08:00", "09:00")
	store := newMockApptStore()
	svc := NewService(store, docRepo, whRepo, nil, nil, &notifier.NoOp{}, nil, nil)

	resp, err := svc.AvailableSlots(1, testDate)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.AvailableSlots) != 2 {
		t.Errorf("expected 2 slots with 30-min default, got %d", len(resp.AvailableSlots))
	}
}

func TestAvailableSlots_DateTime_NoShifts(t *testing.T) {
	// testDate is Monday; doctor only has Saturday shifts → no slots
	docRepo := newMockDocRepo(buildSlotsDoc(doctors.ModeDateTime, nil, intPtr(30)))
	whRepo := newMockWHRepo()
	whRepo.addShift(1, 6 /* Saturday */, "09:00", "12:00")
	store := newMockApptStore()
	svc := NewService(store, docRepo, whRepo, nil, nil, &notifier.NoOp{}, nil, nil)

	resp, err := svc.AvailableSlots(1, testDate)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.AvailableSlots) != 0 {
		t.Errorf("expected empty slots on non-working day, got %v", resp.AvailableSlots)
	}
}

func TestAvailableSlots_DateTime_MultipleShifts(t *testing.T) {
	// Morning 08:00-09:00 and afternoon 14:00-15:00, 30-min → 4 slots total
	docRepo := newMockDocRepo(buildSlotsDoc(doctors.ModeDateTime, nil, intPtr(30)))
	whRepo := newMockWHRepo()
	whRepo.addShift(1, 1, "08:00", "09:00")
	whRepo.addShift(1, 1, "14:00", "15:00")
	store := newMockApptStore()
	svc := NewService(store, docRepo, whRepo, nil, nil, &notifier.NoOp{}, nil, nil)

	resp, err := svc.AvailableSlots(1, testDate)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.AvailableSlots) != 4 {
		t.Errorf("expected 4 slots across 2 shifts, got %d: %v", len(resp.AvailableSlots), resp.AvailableSlots)
	}
}

func TestAvailableSlots_Queue_Available(t *testing.T) {
	// capacity=5, 0 booked → available=true
	docRepo := newMockDocRepo(buildSlotsDoc(doctors.ModeQueue, intPtr(5), intPtr(15)))
	whRepo := newMockWHRepo()
	whRepo.addShift(1, 1, "08:00", "12:00")
	store := newMockApptStore()
	svc := NewService(store, docRepo, whRepo, nil, nil, &notifier.NoOp{}, nil, nil)

	resp, err := svc.AvailableSlots(1, testDate)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Mode != doctors.ModeQueue {
		t.Errorf("expected mode=queue, got %s", resp.Mode)
	}
	if resp.QueueInfo == nil {
		t.Fatal("expected queue_info to be set")
	}
	if !resp.QueueInfo.Available {
		t.Error("expected available=true when queue not full")
	}
	if resp.QueueInfo.CurrentCount != 0 {
		t.Errorf("expected current_count=0, got %d", resp.QueueInfo.CurrentCount)
	}
	if *resp.QueueInfo.Capacity != 5 {
		t.Errorf("expected capacity=5, got %d", *resp.QueueInfo.Capacity)
	}
}

func TestAvailableSlots_Queue_Full(t *testing.T) {
	// capacity=2, book 2 → available=false
	docRepo := newMockDocRepo(buildSlotsDoc(doctors.ModeQueue, intPtr(2), intPtr(15)))
	whRepo := newMockWHRepo()
	whRepo.addShift(1, 1, "08:00", "12:00")
	store := newMockApptStore()
	svc := NewService(store, docRepo, whRepo, nil, nil, &notifier.NoOp{}, nil, nil)

	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate})
	svc.Request(11, RequestAppointmentReq{DoctorID: 1, Date: testDate})

	resp, err := svc.AvailableSlots(1, testDate)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.QueueInfo.Available {
		t.Error("expected available=false when queue is full")
	}
	if resp.QueueInfo.CurrentCount != 2 {
		t.Errorf("expected current_count=2, got %d", resp.QueueInfo.CurrentCount)
	}
}

func TestAvailableSlots_Queue_UnlimitedCapacity(t *testing.T) {
	// capacity=nil → always available
	docRepo := newMockDocRepo(buildSlotsDoc(doctors.ModeQueue, nil, intPtr(15)))
	whRepo := newMockWHRepo()
	whRepo.addShift(1, 1, "08:00", "12:00")
	store := newMockApptStore()
	svc := NewService(store, docRepo, whRepo, nil, nil, &notifier.NoOp{}, nil, nil)

	for i := uint(10); i < 50; i++ {
		svc.Request(i, RequestAppointmentReq{DoctorID: 1, Date: testDate})
	}

	resp, err := svc.AvailableSlots(1, testDate)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.QueueInfo.Available {
		t.Error("expected available=true when capacity is unlimited")
	}
}

func TestAvailableSlots_UnknownDoctorID(t *testing.T) {
	svc := NewService(newMockApptStore(), newMockDocRepo(), newMockWHRepo(), nil, nil, &notifier.NoOp{}, nil, nil)

	_, err := svc.AvailableSlots(999, testDate)
	if err != ErrDoctorNotActive {
		t.Fatalf("expected ErrDoctorNotActive for unknown doctor, got %v", err)
	}
}

func TestAvailableSlots_InvalidDate(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	_, err := svc.AvailableSlots(1, "not-a-date")
	if err != ErrInvalidDate {
		t.Fatalf("expected ErrInvalidDate, got %v", err)
	}
}

func TestAvailableSlots_UnknownDoctor(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	_, err := svc.AvailableSlots(999, testDate)
	if err != ErrDoctorNotActive {
		t.Fatalf("expected ErrDoctorNotActive, got %v", err)
	}
}

// ── GetStats ──────────────────────────────────────────────────────────────

func TestGetStats_Success(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)

	stats, err := svc.GetStats(1, "", "day")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stats == nil {
		t.Fatal("expected non-nil StatsRow")
	}
}

func TestGetStats_CountsCompleted(t *testing.T) {
	svc, _, _ := buildSvc(doctors.ModeDateTime)
	svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})
	svc.Approve(1, 1)
	svc.Complete(1, 1)

	stats, err := svc.GetStats(1, "", "day")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stats.TotalCompleted != 1 {
		t.Errorf("expected total_completed=1, got %d", stats.TotalCompleted)
	}
}
