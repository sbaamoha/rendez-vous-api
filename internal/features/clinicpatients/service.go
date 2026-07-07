package clinicpatients

import (
	"errors"
	"strings"

	"gorm.io/gorm"
)

var (
	ErrNotFound      = errors.New("clinic patient not found")
	ErrNoClinic      = errors.New("doctor has no clinic assigned")
	ErrPhoneRequired = errors.New("phone is required for offline patients")
	ErrDuplicatePhone = errors.New("a contact with this phone already exists in this clinic")
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) FindByIDAndClinic(id, clinicID uint) (*ClinicPatient, error) {
	return s.repo.FindByIDAndClinic(id, clinicID)
}

func (s *Service) List(clinicID uint, search string, page, limit int) ([]Response, int64, error) {
	rows, total, err := s.repo.Search(clinicID, search, page, limit)
	if err != nil {
		return nil, 0, err
	}
	out := make([]Response, 0, len(rows))
	for _, cp := range rows {
		out = append(out, ToResponse(&cp, 0))
	}
	return out, total, nil
}

func (s *Service) GetByID(clinicID, id uint) (*Response, error) {
	cp, err := s.repo.FindByIDAndClinic(id, clinicID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	count, err := s.repo.CountAppointments(cp.ID)
	if err != nil {
		return nil, err
	}
	resp := ToResponse(cp, count)
	return &resp, nil
}

func (s *Service) Create(clinicID, createdByUserID uint, req CreateRequest) (*Response, error) {
	cp, err := s.buildFromRequest(clinicID, createdByUserID, req.FirstName, req.LastName, req.Phone, req.Email, req.DateOfBirth, req.Notes)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Create(cp); err != nil {
		return nil, err
	}
	resp := ToResponse(cp, 0)
	return &resp, nil
}

func (s *Service) Update(clinicID, id uint, req UpdateRequest) (*Response, error) {
	cp, err := s.repo.FindByIDAndClinic(id, clinicID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	norm := NormalizePhone(req.Phone)
	if norm == "" {
		return nil, ErrPhoneRequired
	}
	if cp.PhoneNormalized == nil || *cp.PhoneNormalized != norm {
		existing, err := s.repo.FindByClinicAndPhone(clinicID, norm)
		if err == nil && existing.ID != cp.ID {
			return nil, ErrDuplicatePhone
		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}

	cp.FirstName = strings.TrimSpace(req.FirstName)
	cp.LastName = strings.TrimSpace(req.LastName)
	phone := strings.TrimSpace(req.Phone)
	cp.Phone = &phone
	cp.PhoneNormalized = &norm
	cp.Email = req.Email
	cp.DateOfBirth = req.DateOfBirth
	cp.Notes = req.Notes

	if err := s.repo.Save(cp); err != nil {
		return nil, err
	}
	count, _ := s.repo.CountAppointments(cp.ID)
	resp := ToResponse(cp, count)
	return &resp, nil
}

// FindOrCreate returns an existing clinic patient by phone or creates a new one.
func (s *Service) FindOrCreate(clinicID, createdByUserID uint, inline OfflinePatientInline) (*ClinicPatient, error) {
	norm := NormalizePhone(inline.Phone)
	if norm == "" {
		return nil, ErrPhoneRequired
	}
	existing, err := s.repo.FindByClinicAndPhone(clinicID, norm)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	cp, err := s.buildFromRequest(clinicID, createdByUserID, inline.FirstName, inline.LastName, inline.Phone, inline.Email, inline.DateOfBirth, inline.Notes)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Create(cp); err != nil {
		return nil, err
	}
	return cp, nil
}

func (s *Service) LinkByPhone(phone string, userID uint) error {
	norm := NormalizePhone(phone)
	if norm == "" {
		return nil
	}
	ids, err := s.repo.LinkByPhoneNormalized(norm, userID)
	if err != nil {
		return err
	}
	return s.repo.BackfillAppointmentsPatientID(ids, userID)
}

func (s *Service) buildFromRequest(
	clinicID, createdByUserID uint,
	firstName, lastName, phone string,
	email, dateOfBirth, notes *string,
) (*ClinicPatient, error) {
	norm := NormalizePhone(phone)
	if norm == "" {
		return nil, ErrPhoneRequired
	}
	if _, err := s.repo.FindByClinicAndPhone(clinicID, norm); err == nil {
		return nil, ErrDuplicatePhone
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	trimmedPhone := strings.TrimSpace(phone)
	return &ClinicPatient{
		ClinicID:        clinicID,
		FirstName:       strings.TrimSpace(firstName),
		LastName:        strings.TrimSpace(lastName),
		Phone:           &trimmedPhone,
		PhoneNormalized: &norm,
		Email:           email,
		DateOfBirth:     dateOfBirth,
		Notes:           notes,
		CreatedByUserID: createdByUserID,
	}, nil
}
