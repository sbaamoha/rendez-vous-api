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
