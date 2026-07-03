package clinics

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(c *Clinic) error {
	return r.db.Create(c).Error
}

func (r *Repository) FindByID(id uint) (*Clinic, error) {
	var c Clinic
	if err := r.db.First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *Repository) Save(c *Clinic) error {
	return r.db.Save(c).Error
}
