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

func (m *mockApptStore) PatientAlreadyBooked(patientID, doctorID uint, date string) (bool, error) {
	for _, a := range m.appts {
		if a.PatientID == patientID && a.DoctorID == doctorID &&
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
		ID:                   a.ID,
		DoctorID:             a.DoctorID,
		PatientID:            a.PatientID,
		Mode:                 a.Mode,
		Status:               a.Status,
		AppointmentDate:      a.AppointmentDate,
		AppointmentTime:      a.AppointmentTime,
		QueueNumber:          a.QueueNumber,
		EstimatedArrivalTime: a.EstimatedArrivalTime,
		Notes:                a.Notes,
		RejectionReason:      a.RejectionReason,
		RescheduleDate:       a.RescheduleDate,
		RescheduleTime:       a.RescheduleTime,
		CreatedAt:            a.CreatedAt,
	}, nil
}

func (m *mockApptStore) FindByPatientID(patientID uint, f ListFilters) ([]appointmentRow, error) {
	var rows []appointmentRow
	for _, a := range m.appts {
		if a.PatientID == patientID {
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
	svc := NewService(store, docRepo, whRepo, nil, &notifier.NoOp{})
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

func TestRequest_DoctorNotActive(t *testing.T) {
	docRepo := newMockDocRepo(&doctors.Doctor{ID: 1, IsActive: false, IsVerified: true})
	svc := NewService(newMockApptStore(), docRepo, newMockWHRepo(), nil, &notifier.NoOp{})
	_, err := svc.Request(10, RequestAppointmentReq{DoctorID: 1, Date: testDate, Time: strPtr("09:00")})
	if err != ErrDoctorNotActive {
		t.Fatalf("expected ErrDoctorNotActive, got %v", err)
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
