package medicines

type Service struct {
	repo Store
}

func NewService(repo Store) *Service { return &Service{repo: repo} }

func (s *Service) List() ([]Medicine, error) { return s.repo.List() }

func (s *Service) GetByID(id uint) (*Medicine, error) { return s.repo.GetByID(id) }

func (s *Service) Create(req CreateMedicineReq) (*Medicine, error) {
	m := &Medicine{Name: req.Name, NameAr: req.NameAr, Description: req.Description}
	if err := s.repo.Create(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *Service) Update(id uint, req UpdateMedicineReq) (*Medicine, error) {
	return s.repo.Update(id, req.Name, req.NameAr, req.Description)
}

func (s *Service) Delete(id uint) error { return s.repo.Delete(id) }
