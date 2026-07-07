package medicalprofile

import "gorm.io/gorm"

type Service struct {
	repo Store
}

func NewService(repo Store) *Service {
	return &Service{repo: repo}
}

// Get returns the patient's medical profile, or an empty one if none exists yet.
func (s *Service) Get(patientID uint) (*MedicalProfile, error) {
	p, err := s.repo.FindByPatientID(patientID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return &MedicalProfile{PatientID: patientID}, nil
		}
		return nil, err
	}
	return p, nil
}

func (s *Service) Update(patientID uint, req UpdateReq) (*MedicalProfile, error) {
	p := &MedicalProfile{
		PatientID:             patientID,
		BloodType:             req.BloodType,
		Allergies:             req.Allergies,
		ChronicConditions:     req.ChronicConditions,
		CurrentMedications:    req.CurrentMedications,
		EmergencyContactName:  req.EmergencyContactName,
		EmergencyContactPhone: req.EmergencyContactPhone,
	}
	if err := s.repo.Upsert(p); err != nil {
		return nil, err
	}
	return p, nil
}
