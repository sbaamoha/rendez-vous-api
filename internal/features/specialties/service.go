package specialties

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List() ([]Specialty, error) {
	return s.repo.FindAll()
}

func (s *Service) Create(req CreateSpecialtyReq) (*Specialty, error) {
	spec := &Specialty{
		Name:        req.Name,
		NameAr:      req.NameAr,
		Description: req.Description,
	}
	return spec, s.repo.Create(spec)
}

func (s *Service) Update(id uint, req UpdateSpecialtyReq) (*Specialty, error) {
	spec, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		spec.Name = *req.Name
	}
	if req.NameAr != nil {
		spec.NameAr = *req.NameAr
	}
	if req.Description != nil {
		spec.Description = req.Description
	}
	return spec, s.repo.Save(spec)
}

func (s *Service) Delete(id uint) error {
	return s.repo.Delete(id)
}
