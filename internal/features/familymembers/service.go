package familymembers

type Service struct {
	repo Store
}

func NewService(repo Store) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(patientID uint) ([]FamilyMember, error) {
	return s.repo.FindByPatientID(patientID)
}

func (s *Service) Create(patientID uint, req CreateReq) (*FamilyMember, error) {
	m := &FamilyMember{
		PatientID:   patientID,
		FullName:    req.FullName,
		Relation:    req.Relation,
		DateOfBirth: req.DateOfBirth,
		Gender:      req.Gender,
		Notes:       req.Notes,
	}
	if err := s.repo.Create(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *Service) Delete(id, patientID uint) error {
	return s.repo.Delete(id, patientID)
}
