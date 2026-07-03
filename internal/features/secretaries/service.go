package secretaries

import (
	"errors"

	"github.com/google/uuid"
	"github.com/sba/rendez-vous-api/internal/features/users"
	"github.com/sba/rendez-vous-api/internal/shared/password"
	"github.com/sba/rendez-vous-api/internal/shared/roles"
	"gorm.io/gorm"
)

var (
	ErrEmailOrPhoneRequired = errors.New("email or phone is required")
	ErrEmailAlreadyExists   = errors.New("email already in use")
	ErrPhoneAlreadyExists   = errors.New("phone already in use")
	ErrNotFound             = errors.New("secretary not found")
)

type Service struct {
	repo     *Repository
	userRepo users.Store
}

func NewService(repo *Repository, userRepo users.Store) *Service {
	return &Service{repo: repo, userRepo: userRepo}
}

func (s *Service) List(doctorID uint) ([]SecretaryListItem, error) {
	rows, err := s.repo.FindByDoctorID(doctorID)
	if err != nil {
		return nil, err
	}
	items := make([]SecretaryListItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, SecretaryListItem{
			ID:        r.ID,
			UserID:    r.UserID,
			DoctorID:  r.DoctorID,
			FirstName: r.FirstName,
			LastName:  r.LastName,
			Email:     r.Email,
			Phone:     r.Phone,
		})
	}
	return items, nil
}

func (s *Service) Create(doctorID uint, clinicID *uint, req CreateRequest) (*SecretaryListItem, error) {
	if req.Email == nil && req.Phone == nil {
		return nil, ErrEmailOrPhoneRequired
	}

	if req.Email != nil {
		_, err := s.userRepo.FindByEmail(*req.Email)
		if err == nil {
			return nil, ErrEmailAlreadyExists
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}

	if req.Phone != nil {
		_, err := s.userRepo.FindByPhone(*req.Phone)
		if err == nil {
			return nil, ErrPhoneAlreadyExists
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}

	hash, err := password.Hash(req.Password)
	if err != nil {
		return nil, err
	}

	user := &users.User{
		UUID:         uuid.NewString(),
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Email:        req.Email,
		Phone:        req.Phone,
		PasswordHash: hash,
		Role:         roles.Secretary,
	}
	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	secretary := &Secretary{
		UserID:   user.ID,
		DoctorID: doctorID,
		ClinicID: clinicID,
	}
	if err := s.repo.Create(secretary); err != nil {
		return nil, err
	}

	return &SecretaryListItem{
		ID:        secretary.ID,
		UserID:    user.ID,
		DoctorID:  doctorID,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Email:     user.Email,
		Phone:     user.Phone,
	}, nil
}

func (s *Service) Delete(id, doctorID uint) error {
	if err := s.repo.Delete(id, doctorID); errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	} else {
		return err
	}
}
