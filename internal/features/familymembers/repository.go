package familymembers

import (
	"errors"

	"gorm.io/gorm"
)

var ErrNotFound = errors.New("family member not found")

type Store interface {
	Create(m *FamilyMember) error
	FindByPatientID(patientID uint) ([]FamilyMember, error)
	FindByIDAndPatient(id, patientID uint) (*FamilyMember, error)
	Delete(id, patientID uint) error
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(m *FamilyMember) error {
	return r.db.Create(m).Error
}

func (r *Repository) FindByPatientID(patientID uint) ([]FamilyMember, error) {
	var members []FamilyMember
	err := r.db.Where("patient_id = ?", patientID).Order("created_at ASC").Find(&members).Error
	return members, err
}

func (r *Repository) FindByIDAndPatient(id, patientID uint) (*FamilyMember, error) {
	var m FamilyMember
	if err := r.db.Where("id = ? AND patient_id = ?", id, patientID).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *Repository) Delete(id, patientID uint) error {
	res := r.db.Where("id = ? AND patient_id = ?", id, patientID).Delete(&FamilyMember{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
