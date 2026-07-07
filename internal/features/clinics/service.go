package clinics

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) UpdatePhoto(clinicID uint, photoURL string) (*Clinic, error) {
	c, err := s.repo.FindByID(clinicID)
	if err != nil {
		return nil, err
	}
	c.PhotoURL = &photoURL
	return c, s.repo.Save(c)
}

// Upsert creates a new clinic if clinicID is nil, otherwise updates the existing one.
func (s *Service) Upsert(clinicID *uint, req UpsertRequest) (*Clinic, error) {
	if clinicID == nil {
		c := &Clinic{
			Name:      req.Name,
			Address:   req.Address,
			Phone:     req.Phone,
			WilayaID:  req.WilayaID,
			CommuneID: req.CommuneID,
			Latitude:  req.Latitude,
			Longitude: req.Longitude,
		}
		return c, s.repo.Create(c)
	}

	c, err := s.repo.FindByID(*clinicID)
	if err != nil {
		return nil, err
	}
	c.Name = req.Name
	c.Address = req.Address
	c.Phone = req.Phone
	c.WilayaID = req.WilayaID
	c.CommuneID = req.CommuneID
	c.Latitude = req.Latitude
	c.Longitude = req.Longitude
	return c, s.repo.Save(c)
}

func toAdminSummary(r adminClinicRow) AdminClinicSummary {
	return AdminClinicSummary{
		ID:          r.ClinicID,
		Name:        r.Name,
		Address:     r.Address,
		Phone:       r.Phone,
		WilayaID:    r.WilayaID,
		WilayaName:  r.WilayaName,
		CommuneID:   r.CommuneID,
		CommuneName: r.CommuneName,
		Latitude:    r.Latitude,
		Longitude:   r.Longitude,
		PhotoURL:    r.PhotoURL,
		DoctorCount: r.DoctorCount,
	}
}

func (s *Service) AdminList(search string, page, limit int) ([]AdminClinicSummary, int64, error) {
	rows, total, err := s.repo.FindAllAdmin(search, page, limit)
	if err != nil {
		return nil, 0, err
	}
	out := make([]AdminClinicSummary, 0, len(rows))
	for _, r := range rows {
		out = append(out, toAdminSummary(r))
	}
	return out, total, nil
}

func (s *Service) AdminGetByID(id uint) (*AdminClinicDetail, error) {
	row, err := s.repo.FindAdminByID(id)
	if err != nil {
		return nil, err
	}
	docRows, err := s.repo.FindDoctorsByClinicID(id)
	if err != nil {
		return nil, err
	}
	doctors := make([]AdminClinicDoctor, 0, len(docRows))
	for _, d := range docRows {
		doc := AdminClinicDoctor{
			ID:          d.DoctorID,
			DisplayName: d.DisplayName,
			IsActive:    d.IsActive,
			IsVerified:  d.IsVerified,
		}
		if d.SpecialtyName != nil {
			doc.Specialty = *d.SpecialtyName
		}
		if d.SpecialtyAr != nil {
			doc.SpecialtyAr = *d.SpecialtyAr
		}
		doctors = append(doctors, doc)
	}
	return &AdminClinicDetail{
		AdminClinicSummary: toAdminSummary(*row),
		Doctors:            doctors,
	}, nil
}
