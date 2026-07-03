package doctors

import (
	"errors"

	"gorm.io/gorm"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// GetOrCreate returns the doctor profile for a user, auto-creating it on first access.
func (s *Service) GetOrCreate(userID uint) (*Doctor, error) {
	doc, err := s.repo.FindByUserID(userID)
	if err == nil {
		return doc, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	doc = &Doctor{UserID: userID, AppointmentMode: ModeDateTime}
	return doc, s.repo.Create(doc)
}

func (s *Service) GetProfileWithDetails(userID uint) (*marketplaceRow, error) {
	return s.repo.FindByUserIDWithDetails(userID)
}

func (s *Service) UpdateProfile(userID uint, req UpdateProfileRequest) (*Doctor, error) {
	doc, err := s.GetOrCreate(userID)
	if err != nil {
		return nil, err
	}

	if req.DisplayName != "" {
		doc.DisplayName = req.DisplayName
	}
	if req.Bio != nil {
		doc.Bio = req.Bio
	}
	if req.ConsultationPrice != nil {
		doc.ConsultationPrice = req.ConsultationPrice
	}
	if req.AppointmentMode != "" {
		doc.AppointmentMode = req.AppointmentMode
	}
	if req.QueueCapacity != nil {
		doc.QueueCapacity = req.QueueCapacity
	}
	if req.AveragePatientDurationMinutes != nil {
		doc.AveragePatientDurationMinutes = req.AveragePatientDurationMinutes
	}
	// specialty_id: explicit null resets it, non-null sets it
	doc.SpecialtyID = req.SpecialtyID

	return doc, s.repo.Save(doc)
}

func (s *Service) SetClinicID(userID uint, clinicID uint) error {
	doc, err := s.GetOrCreate(userID)
	if err != nil {
		return err
	}
	doc.ClinicID = &clinicID
	return s.repo.Save(doc)
}

func (s *Service) ListPublic(f Filters) ([]DoctorPublicResponse, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit < 1 || f.Limit > 100 {
		f.Limit = 20
	}
	rows, err := s.repo.FindPublic(f)
	if err != nil {
		return nil, err
	}
	out := make([]DoctorPublicResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, toPublicResponse(r))
	}
	return out, nil
}

func (s *Service) GetPublicByID(id uint) (*DoctorPublicResponse, error) {
	row, err := s.repo.FindPublicByID(id)
	if err != nil {
		return nil, err
	}
	resp := toPublicResponse(*row)
	return &resp, nil
}

// toPublicResponse converts a flat joined row into a safe public response.
func toPublicResponse(r marketplaceRow) DoctorPublicResponse {
	resp := DoctorPublicResponse{
		ID:                            r.DoctorID,
		DisplayName:                   r.DisplayName,
		FirstName:                     r.FirstName,
		LastName:                      r.LastName,
		Bio:                           r.Bio,
		ConsultationPrice:             r.ConsultationPrice,
		AppointmentMode:               r.AppointmentMode,
		QueueCapacity:                 r.QueueCapacity,
		AveragePatientDurationMinutes: r.AveragePatientDurationMinutes,
	}
	if r.SpecialtyID != nil && r.SpecialtyName != nil {
		resp.Specialty = &SpecialtyRef{ID: *r.SpecialtyID, Name: *r.SpecialtyName}
	}
	if r.ClinicID != nil && r.ClinicName != nil {
		resp.Clinic = &ClinicRef{
			ID:          *r.ClinicID,
			Name:        *r.ClinicName,
			Address:     r.ClinicAddress,
			Phone:       r.ClinicPhone,
			WilayaID:    r.WilayaID,
			WilayaName:  r.WilayaName,
			CommuneID:   r.CommuneID,
			CommuneName: r.CommuneName,
			Latitude:    r.Latitude,
			Longitude:   r.Longitude,
		}
	}
	return resp
}

// toConsoleResponse includes internal fields like is_active, is_verified.
func toConsoleResponse(r marketplaceRow) DoctorConsoleResponse {
	resp := DoctorConsoleResponse{
		ID:                            r.DoctorID,
		UserID:                        r.UserID,
		DisplayName:                   r.DisplayName,
		Bio:                           r.Bio,
		ConsultationPrice:             r.ConsultationPrice,
		AppointmentMode:               r.AppointmentMode,
		QueueCapacity:                 r.QueueCapacity,
		AveragePatientDurationMinutes: r.AveragePatientDurationMinutes,
		SpecialtyID:                   r.SpecialtyID,
		ClinicID:                      r.ClinicID,
		IsActive:                      r.IsActive,
		IsVerified:                    r.IsVerified,
	}
	if r.SpecialtyID != nil && r.SpecialtyName != nil {
		resp.Specialty = &SpecialtyRef{ID: *r.SpecialtyID, Name: *r.SpecialtyName}
	}
	if r.ClinicID != nil && r.ClinicName != nil {
		resp.Clinic = &ClinicRef{
			ID:          *r.ClinicID,
			Name:        *r.ClinicName,
			Address:     r.ClinicAddress,
			Phone:       r.ClinicPhone,
			WilayaID:    r.WilayaID,
			WilayaName:  r.WilayaName,
			CommuneID:   r.CommuneID,
			CommuneName: r.CommuneName,
			Latitude:    r.Latitude,
			Longitude:   r.Longitude,
		}
	}
	return resp
}
