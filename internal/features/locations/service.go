package locations

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListWilayas() ([]Wilaya, error) {
	return s.repo.FindAllWilayas()
}

func (s *Service) ListCommunes(wilayaID uint) ([]Commune, error) {
	return s.repo.FindCommunesByWilaya(wilayaID)
}
