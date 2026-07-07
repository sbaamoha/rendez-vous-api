package followups

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/sba/rendez-vous-api/internal/features/appointments"
	"github.com/sba/rendez-vous-api/internal/shared/notifier"
)

var (
	ErrNotFound         = errors.New("follow-up not found")
	ErrForbidden        = errors.New("action not allowed")
	ErrInvalidTransition = errors.New("invalid status transition")
	ErrInvalidDate      = errors.New("invalid date format, expected YYYY-MM-DD")
)

// appointmentBooker allows the followup service to book an appointment
// using the same validation engine as the patient flow.
type appointmentBooker interface {
	Request(patientID uint, req appointments.RequestAppointmentReq) (*appointments.AppointmentResponse, error)
}

type Service struct {
	repo     Store
	apptSvc  appointmentBooker
	notifier notifier.Emitter
}

func NewService(repo Store, apptSvc appointmentBooker, n notifier.Emitter) *Service {
	return &Service{repo: repo, apptSvc: apptSvc, notifier: n}
}

func (s *Service) List(doctorID uint, filters ListFilters, page, limit int) ([]FollowUpResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	items, total, err := s.repo.FindByDoctorIDFiltered(doctorID, filters, page, limit)
	if err != nil {
		return nil, 0, err
	}
	out := make([]FollowUpResponse, len(items))
	for i, f := range items {
		out[i] = toResponseWithPatient(f)
	}
	return out, total, nil
}

func (s *Service) Get(id, doctorID uint) (*FollowUpResponse, error) {
	f, err := s.repo.FindByIDWithPatient(id)
	if err != nil {
		return nil, notFoundOrErr(err)
	}
	if f.DoctorID != doctorID {
		return nil, ErrForbidden
	}
	resp := toResponseWithPatient(*f)
	return &resp, nil
}

func (s *Service) Create(doctorID, createdBy uint, req CreateFollowUpReq) (*FollowUpResponse, error) {
	f := &FollowUp{
		DoctorID:      doctorID,
		PatientID:     req.PatientID,
		AppointmentID: req.AppointmentID,
		Title:         req.Title,
		Note:          req.Note,
		Status:        StatusOpen,
		CreatedBy:     createdBy,
	}
	if req.NextFollowUpDate != nil && *req.NextFollowUpDate != "" {
		t, err := time.Parse("2006-01-02", *req.NextFollowUpDate)
		if err != nil {
			return nil, ErrInvalidDate
		}
		f.NextFollowUpDate = &t
	}
	if err := s.repo.Create(f); err != nil {
		return nil, err
	}
	s.notifier.Emit(req.PatientID, "follow_up_created", nil,
		map[string]interface{}{"follow_up_id": f.ID})
	resp := toResponse(*f)
	return &resp, nil
}

func (s *Service) Update(id, doctorID uint, req UpdateFollowUpReq) (*FollowUpResponse, error) {
	f, err := s.repo.FindByID(id)
	if err != nil {
		return nil, notFoundOrErr(err)
	}
	if f.DoctorID != doctorID {
		return nil, ErrForbidden
	}
	if req.Title != nil {
		f.Title = *req.Title
	}
	if req.Note != nil {
		f.Note = req.Note
	}
	if req.NextFollowUpDate != nil {
		if *req.NextFollowUpDate == "" {
			f.NextFollowUpDate = nil
		} else {
			t, err := time.Parse("2006-01-02", *req.NextFollowUpDate)
			if err != nil {
				return nil, ErrInvalidDate
			}
			f.NextFollowUpDate = &t
		}
	}
	if err := s.repo.Save(f); err != nil {
		return nil, err
	}
	resp := toResponse(*f)
	return &resp, nil
}

func (s *Service) ReserveAppointment(id, doctorID uint, req ReserveAppointmentReq) (*FollowUpResponse, error) {
	f, err := s.repo.FindByID(id)
	if err != nil {
		return nil, notFoundOrErr(err)
	}
	if f.DoctorID != doctorID {
		return nil, ErrForbidden
	}
	if f.Status != StatusOpen {
		return nil, ErrInvalidTransition
	}

	// Use the same appointment validation engine.
	appt, err := s.apptSvc.Request(f.PatientID, appointments.RequestAppointmentReq{
		DoctorID: f.DoctorID,
		Date:     req.Date,
		Time:     req.Time,
	})
	if err != nil {
		return nil, err
	}

	f.Status = StatusReserved
	f.ReservedApptID = &appt.ID
	if err := s.repo.Save(f); err != nil {
		return nil, err
	}
	s.notifier.Emit(f.PatientID, "follow_up_reserved", nil,
		map[string]interface{}{"follow_up_id": f.ID, "appointment_id": appt.ID})
	resp := toResponse(*f)
	return &resp, nil
}

func (s *Service) Complete(id, doctorID uint) (*FollowUpResponse, error) {
	f, err := s.repo.FindByID(id)
	if err != nil {
		return nil, notFoundOrErr(err)
	}
	if f.DoctorID != doctorID {
		return nil, ErrForbidden
	}
	if f.Status == StatusCancelled || f.Status == StatusCompleted {
		return nil, ErrInvalidTransition
	}
	f.Status = StatusCompleted
	if err := s.repo.Save(f); err != nil {
		return nil, err
	}
	resp := toResponse(*f)
	return &resp, nil
}

func (s *Service) Cancel(id, doctorID uint) (*FollowUpResponse, error) {
	f, err := s.repo.FindByID(id)
	if err != nil {
		return nil, notFoundOrErr(err)
	}
	if f.DoctorID != doctorID {
		return nil, ErrForbidden
	}
	if f.Status == StatusCompleted || f.Status == StatusCancelled {
		return nil, ErrInvalidTransition
	}
	f.Status = StatusCancelled
	if err := s.repo.Save(f); err != nil {
		return nil, err
	}
	resp := toResponse(*f)
	return &resp, nil
}

func notFoundOrErr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	return err
}

// ── File methods ───────────────────────────────────────────────────────────

func (s *Service) GetFiles(followUpID uint) ([]FollowUpFile, error) {
	return s.repo.GetFiles(followUpID)
}

func (s *Service) StoreFile(file *FollowUpFile) error {
	return s.repo.StoreFile(file)
}

func (s *Service) DeleteFile(id uint) (*FollowUpFile, error) {
	return s.repo.DeleteFile(id)
}
