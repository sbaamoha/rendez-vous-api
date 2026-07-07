package medicalprofile

import "gorm.io/gorm"

type Store interface {
	Upsert(p *MedicalProfile) error
	FindByPatientID(patientID uint) (*MedicalProfile, error)
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Upsert(p *MedicalProfile) error {
	return r.db.Where("patient_id = ?", p.PatientID).
		Assign(*p).
		FirstOrCreate(p).Error
}

func (r *Repository) FindByPatientID(patientID uint) (*MedicalProfile, error) {
	var p MedicalProfile
	if err := r.db.Where("patient_id = ?", patientID).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}
