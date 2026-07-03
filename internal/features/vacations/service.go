package vacations

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/sba/rendez-vous-api/internal/features/appointments"
	"github.com/sba/rendez-vous-api/internal/shared/notifier"
)

var (
	ErrInvalidDateRange = errors.New("end_date must be on or after start_date")
	ErrInvalidDate      = errors.New("invalid date format, expected YYYY-MM-DD")
	ErrOverlapExists    = errors.New("an active vacation already covers part of that date range")
	ErrNotFound         = errors.New("vacation not found")
	ErrAlreadyCancelled = errors.New("vacation is already cancelled")
	ErrForbidden        = errors.New("action not allowed")
)

// AppointmentVacationHandler provides the appointment operations needed by the vacation service.
type AppointmentVacationHandler interface {
	FindActiveInRange(doctorID uint, startDate, endDate string) ([]appointments.VacationApptRow, error)
	CancelInRange(doctorID uint, startDate, endDate, reason string) ([]uint, error)
}

type Service struct {
	repo     Store
	apptRepo AppointmentVacationHandler
	notifier notifier.Emitter
}

func NewService(repo Store, apptRepo AppointmentVacationHandler, n notifier.Emitter) *Service {
	return &Service{repo: repo, apptRepo: apptRepo, notifier: n}
}

func (s *Service) List(doctorID uint) ([]VacationResponse, error) {
	items, err := s.repo.FindByDoctorID(doctorID)
	if err != nil {
		return nil, err
	}
	out := make([]VacationResponse, len(items))
	for i, v := range items {
		out[i] = toVacationResponse(v)
	}
	return out, nil
}

func (s *Service) Preview(doctorID uint, req CreateVacationReq) (*PreviewResponse, error) {
	if _, _, err := parseDateRange(req.StartDate, req.EndDate); err != nil {
		return nil, err
	}
	rows, err := s.apptRepo.FindActiveInRange(doctorID, req.StartDate, req.EndDate)
	if err != nil {
		return nil, err
	}
	affected := make([]AffectedAppointment, len(rows))
	for i, r := range rows {
		affected[i] = AffectedAppointment{
			ID:        r.ID,
			PatientID: r.PatientID,
			Date:      r.Date,
			Status:    r.Status,
		}
	}
	return &PreviewResponse{AffectedCount: len(rows), Appointments: affected}, nil
}

func (s *Service) Create(doctorID uint, req CreateVacationReq) (*VacationResponse, error) {
	start, end, err := parseDateRange(req.StartDate, req.EndDate)
	if err != nil {
		return nil, err
	}
	overlap, err := s.repo.HasOverlap(doctorID, req.StartDate, req.EndDate)
	if err != nil {
		return nil, err
	}
	if overlap {
		return nil, ErrOverlapExists
	}

	// Cancel affected appointments and notify patients.
	patientIDs, err := s.apptRepo.CancelInRange(doctorID, req.StartDate, req.EndDate, "Doctor vacation")
	if err != nil {
		return nil, err
	}
	for _, pid := range patientIDs {
		s.notifier.Emit(pid, "vacation_appointment_cancelled",
			"Appointment Cancelled",
			"Your appointment has been cancelled due to a doctor vacation.",
			nil)
	}

	v := &Vacation{
		DoctorID:  doctorID,
		StartDate: start,
		EndDate:   end,
		Reason:    req.Reason,
		Status:    StatusActive,
	}
	if err := s.repo.Create(v); err != nil {
		return nil, err
	}
	resp := toVacationResponse(*v)
	return &resp, nil
}

func (s *Service) Cancel(id, doctorID uint) (*VacationResponse, error) {
	v, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if v.DoctorID != doctorID {
		return nil, ErrForbidden
	}
	if v.Status == StatusCancelled {
		return nil, ErrAlreadyCancelled
	}
	v.Status = StatusCancelled
	if err := s.repo.Save(v); err != nil {
		return nil, err
	}
	resp := toVacationResponse(*v)
	return &resp, nil
}

func parseDateRange(startStr, endStr string) (time.Time, time.Time, error) {
	start, err := time.Parse("2006-01-02", startStr)
	if err != nil {
		return time.Time{}, time.Time{}, ErrInvalidDate
	}
	end, err := time.Parse("2006-01-02", endStr)
	if err != nil {
		return time.Time{}, time.Time{}, ErrInvalidDate
	}
	if end.Before(start) {
		return time.Time{}, time.Time{}, ErrInvalidDateRange
	}
	return start, end, nil
}
