package specialties

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindAll() ([]Specialty, error) {
	var list []Specialty
	err := r.db.Order("name").Find(&list).Error
	return list, err
}

func (r *Repository) Create(s *Specialty) error {
	return r.db.Create(s).Error
}

func (r *Repository) FindByID(id uint) (*Specialty, error) {
	var s Specialty
	if err := r.db.First(&s, id).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *Repository) Save(s *Specialty) error {
	return r.db.Save(s).Error
}

func (r *Repository) Delete(id uint) error {
	return r.db.Delete(&Specialty{}, id).Error
}
