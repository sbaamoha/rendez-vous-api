package reviews

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

var (
	ErrNotCompleted    = errors.New("you can only review a completed appointment")
	ErrNotYourAppt     = errors.New("appointment does not belong to you")
	ErrAlreadyReviewed = errors.New("you have already reviewed this appointment")
	ErrNotFound        = errors.New("review not found")
)

// AppointmentChecker is the minimal interface used to validate the appointment before review.
type AppointmentChecker interface {
	FindByIDForReview(id uint) (patientID uint, doctorID uint, status string, err error)
}

type Service struct {
	repo    Store
	apptChk AppointmentChecker
}

func NewService(repo Store, apptChk AppointmentChecker) *Service {
	return &Service{repo: repo, apptChk: apptChk}
}

func (s *Service) Create(patientID, apptID uint, req CreateReviewReq) (*ReviewResponse, error) {
	pid, doctorID, status, err := s.apptChk.FindByIDForReview(apptID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("appointment not found")
		}
		return nil, err
	}
	if pid != patientID {
		return nil, ErrNotYourAppt
	}
	if status != "completed" {
		return nil, ErrNotCompleted
	}
	exists, err := s.repo.ExistsForAppointment(apptID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrAlreadyReviewed
	}
	rev := &Review{
		AppointmentID: apptID,
		PatientID:     patientID,
		DoctorID:      doctorID,
		Rating:        req.Rating,
		ClinicRating:  req.ClinicRating,
		Comment:       req.Comment,
	}
	if err := s.repo.Create(rev); err != nil {
		return nil, err
	}
	resp := toReviewResponse(*rev)
	return &resp, nil
}

func (s *Service) ListByDoctor(doctorID uint, page, limit int) ([]ReviewResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	items, total, err := s.repo.FindByDoctorID(doctorID, page, limit)
	if err != nil {
		return nil, 0, err
	}
	out := make([]ReviewResponse, len(items))
	for i, r := range items {
		out[i] = toReviewResponse(r)
	}
	return out, total, nil
}

func toReviewResponse(r Review) ReviewResponse {
	return ReviewResponse{
		ID:           r.ID,
		Rating:       r.Rating,
		ClinicRating: r.ClinicRating,
		Comment:      r.Comment,
		CreatedAt:    r.CreatedAt.Format(time.RFC3339),
	}
}
