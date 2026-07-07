package documents

import "gorm.io/gorm"

type Store interface {
	Create(d *MedicalDocument) error
	FindByPatientID(patientID uint) ([]MedicalDocument, error)
	FindByID(id uint) (*MedicalDocument, error)
	Delete(id uint) error
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(d *MedicalDocument) error {
	return r.db.Create(d).Error
}

func (r *Repository) FindByPatientID(patientID uint) ([]MedicalDocument, error) {
	var docs []MedicalDocument
	err := r.db.Where("patient_id = ?", patientID).Order("created_at DESC").Find(&docs).Error
	return docs, err
}

func (r *Repository) FindByID(id uint) (*MedicalDocument, error) {
	var d MedicalDocument
	if err := r.db.First(&d, id).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *Repository) Delete(id uint) error {
	return r.db.Delete(&MedicalDocument{}, id).Error
}
