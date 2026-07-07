package doctorverification

import "gorm.io/gorm"

type Store interface {
	FindByDoctorID(doctorID uint) ([]DoctorVerificationDocument, error)
	Create(doc *DoctorVerificationDocument) error
	FindByID(id uint) (*DoctorVerificationDocument, error)
	Delete(id uint) error
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindByDoctorID(doctorID uint) ([]DoctorVerificationDocument, error) {
	var docs []DoctorVerificationDocument
	err := r.db.Where("doctor_id = ?", doctorID).Order("created_at DESC").Find(&docs).Error
	return docs, err
}

func (r *Repository) Create(doc *DoctorVerificationDocument) error {
	return r.db.Create(doc).Error
}

func (r *Repository) FindByID(id uint) (*DoctorVerificationDocument, error) {
	var d DoctorVerificationDocument
	if err := r.db.First(&d, id).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *Repository) Delete(id uint) error {
	return r.db.Delete(&DoctorVerificationDocument{}, id).Error
}
