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
