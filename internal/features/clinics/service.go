package clinics

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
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
