package chronicdiseases

type Service struct {
	repo Store
}

func NewService(repo Store) *Service { return &Service{repo: repo} }

func (s *Service) List() ([]ChronicDisease, error) { return s.repo.List() }

func (s *Service) GetByID(id uint) (*ChronicDisease, error) { return s.repo.GetByID(id) }

func (s *Service) Create(req CreateChronicDiseaseReq) (*ChronicDisease, error) {
	d := &ChronicDisease{Name: req.Name, NameAr: req.NameAr, Description: req.Description}
	if err := s.repo.Create(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *Service) Update(id uint, req UpdateChronicDiseaseReq) (*ChronicDisease, error) {
	return s.repo.Update(id, req.Name, req.NameAr, req.Description)
}

func (s *Service) Delete(id uint) error { return s.repo.Delete(id) }
