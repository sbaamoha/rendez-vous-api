package doctors

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

// VacationReader supplies active vacation info for public doctor profiles.
type VacationReader interface {
	ActiveVacationEnd(doctorID uint, date string) (*string, error)
}

type Service struct {
	repo     *Repository
	vacation VacationReader
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) SetVacationReader(v VacationReader) {
	s.vacation = v
}

// Provision satisfies auth.DoctorProvisioner — creates the doctors row on registration with a default display name.
func (s *Service) Provision(userID uint, firstName, lastName string) error {
	displayName := "Dr. " + firstName + " " + lastName
	doc, err := s.repo.FindByUserID(userID)
	if err == nil {
		// Row exists but may have been created without a display_name (e.g. via GetOrCreate)
		if strings.TrimSpace(doc.DisplayName) == "" {
			doc.DisplayName = displayName
			return s.repo.Save(doc)
		}
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return s.repo.Create(&Doctor{
		UserID:          userID,
		AppointmentMode: ModeDateTime,
		DisplayName:     displayName,
	})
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

func (s *Service) AdminVerify(id uint) (*Doctor, error) {
	doc, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	doc.IsVerified = true
	doc.IsActive = true
	return doc, s.repo.Save(doc)
}

func (s *Service) AdminReject(id uint) (*Doctor, error) {
	doc, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	doc.IsVerified = false
	doc.IsActive = false
	return doc, s.repo.Save(doc)
}

func (s *Service) AdminSetActive(id uint, active bool) (*Doctor, error) {
	doc, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	doc.IsActive = active
	return doc, s.repo.Save(doc)
}

// AdminGetByID fetches a doctor by ID (no active/verified filter).
func (s *Service) AdminGetByID(id uint) (*Doctor, error) {
	return s.repo.FindByID(id)
}

// AdminSave persists changes to a doctor record.
func (s *Service) AdminSave(doc *Doctor) error {
	return s.repo.Save(doc)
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

// AdminGetByUserID fetches a doctor by user ID.
func (s *Service) AdminGetByUserID(userID uint) (*Doctor, error) {
	return s.repo.FindByUserID(userID)
}

// AdminGetDetail returns joined doctor details for admin preview.
func (s *Service) AdminGetDetail(id uint) (*marketplaceRow, error) {
	return s.repo.FindByDoctorIDWithDetails(id)
}

func (s *Service) AdminListDoctors(page, limit int) ([]DoctorConsoleResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 50
	}
	rows, total, err := s.repo.FindAll(page, limit)
	if err != nil {
		return nil, 0, err
	}
	out := make([]DoctorConsoleResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, toConsoleResponse(r))
	}
	return out, total, nil
}

func (s *Service) GetPublicByID(id uint) (*DoctorPublicResponse, error) {
	row, err := s.repo.FindPublicByID(id)
	if err != nil {
		return nil, err
	}
	resp := toPublicResponse(*row)
	s.enrichPublicResponse(&resp)
	return &resp, nil
}

func (s *Service) enrichPublicResponse(resp *DoctorPublicResponse) {
	if stats, err := s.repo.RatingStatsForDoctor(resp.ID); err == nil && stats != nil {
		if stats.DoctorCount > 0 {
			avg := stats.DoctorAvg
			count := int(stats.DoctorCount)
			resp.AverageRating = &avg
			resp.ReviewCount = &count
		}
		if stats.ClinicCount > 0 && stats.ClinicAvg != nil && resp.Clinic != nil {
			avg := *stats.ClinicAvg
			count := int(stats.ClinicCount)
			resp.Clinic.AverageRating = &avg
			resp.Clinic.ReviewCount = &count
		}
	}

	if skills, err := s.repo.FindSkillsByDoctorID(resp.ID); err == nil {
		for _, sk := range skills {
			resp.Skills = append(resp.Skills, sk.Name)
		}
	}
	if services, err := s.repo.FindServicesByDoctorID(resp.ID); err == nil {
		for _, svc := range services {
			resp.Services = append(resp.Services, ServiceRef{Name: svc.Name, Price: svc.Price})
		}
	}

	if s.vacation != nil {
		today := time.Now().Format("2006-01-02")
		if end, err := s.vacation.ActiveVacationEnd(resp.ID, today); err == nil && end != nil {
			resp.IsOnVacation = true
			resp.VacationUntil = end
		}
	}
}

func (s *Service) GetCatalog(doctorID uint) (*CatalogResponse, error) {
	skills, err := s.repo.FindSkillsByDoctorID(doctorID)
	if err != nil {
		return nil, err
	}
	services, err := s.repo.FindServicesByDoctorID(doctorID)
	if err != nil {
		return nil, err
	}
	out := CatalogResponse{Skills: []string{}, Services: []ServiceRef{}}
	for _, sk := range skills {
		out.Skills = append(out.Skills, sk.Name)
	}
	for _, svc := range services {
		out.Services = append(out.Services, ServiceRef{Name: svc.Name, Price: svc.Price})
	}
	return &out, nil
}

func (s *Service) UpdateCatalog(doctorID uint, req UpdateCatalogRequest) (*CatalogResponse, error) {
	if err := s.repo.ReplaceCatalog(doctorID, req.Skills, req.Services); err != nil {
		return nil, err
	}
	return s.GetCatalog(doctorID)
}

func (s *Service) IncrementProfileVisits(id uint) error {
	return s.repo.IncrementProfileVisits(id)
}

func (s *Service) MostVisited(limit int) ([]DoctorPublicResponse, error) {
	if limit < 1 || limit > 100 {
		limit = 10
	}
	rows, err := s.repo.FindMostVisited(limit)
	if err != nil {
		return nil, err
	}
	out := make([]DoctorPublicResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, toPublicResponse(r))
	}
	return out, nil
}

func (s *Service) HighestRated(limit int) ([]DoctorPublicResponse, error) {
	if limit < 1 || limit > 100 {
		limit = 10
	}
	rows, err := s.repo.FindHighestRated(limit)
	if err != nil {
		return nil, err
	}
	out := make([]DoctorPublicResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, toPublicResponse(r))
	}
	return out, nil
}

// toPublicResponse converts a flat joined row into a safe public response.
func toPublicResponse(r marketplaceRow) DoctorPublicResponse {
	resp := DoctorPublicResponse{
		ID:                            r.DoctorID,
		DisplayName:                   r.DisplayName,
		FirstName:                     r.FirstName,
		LastName:                      r.LastName,
		AvatarURL:                     r.UserAvatarURL,
		Bio:                           r.Bio,
		ConsultationPrice:             r.ConsultationPrice,
		AppointmentMode:               r.AppointmentMode,
		QueueCapacity:                 r.QueueCapacity,
		AveragePatientDurationMinutes: r.AveragePatientDurationMinutes,
	}
	if r.SpecialtyID != nil && r.SpecialtyName != nil {
		nameAr := ""
		if r.SpecialtyNameAr != nil {
			nameAr = *r.SpecialtyNameAr
		}
		resp.Specialty = &SpecialtyRef{ID: *r.SpecialtyID, Name: *r.SpecialtyName, NameAr: nameAr}
	}
	if r.ClinicID != nil && r.ClinicName != nil {
		resp.Clinic = &ClinicRef{
			ID:          *r.ClinicID,
			Name:        *r.ClinicName,
			Address:     r.ClinicAddress,
			Phone:       r.ClinicPhone,
			PhotoURL:    r.ClinicPhotoURL,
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
		nameAr := ""
		if r.SpecialtyNameAr != nil {
			nameAr = *r.SpecialtyNameAr
		}
		resp.Specialty = &SpecialtyRef{ID: *r.SpecialtyID, Name: *r.SpecialtyName, NameAr: nameAr}
	}
	if r.ClinicID != nil && r.ClinicName != nil {
		resp.Clinic = &ClinicRef{
			ID:          *r.ClinicID,
			Name:        *r.ClinicName,
			Address:     r.ClinicAddress,
			Phone:       r.ClinicPhone,
			PhotoURL:    r.ClinicPhotoURL,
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
