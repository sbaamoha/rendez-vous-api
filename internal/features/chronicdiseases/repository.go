package chronicdiseases

import "gorm.io/gorm"

type Store interface {
	List() ([]ChronicDisease, error)
	GetByID(id uint) (*ChronicDisease, error)
	Create(d *ChronicDisease) error
	Update(id uint, name, nameAr string, desc *string) (*ChronicDisease, error)
	Delete(id uint) error
}

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) List() ([]ChronicDisease, error) {
	var items []ChronicDisease
	err := r.db.Order("name").Find(&items).Error
	return items, err
}

func (r *Repository) GetByID(id uint) (*ChronicDisease, error) {
	var d ChronicDisease
	if err := r.db.First(&d, id).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *Repository) Create(d *ChronicDisease) error {
	return r.db.Create(d).Error
}

func (r *Repository) Update(id uint, name, nameAr string, desc *string) (*ChronicDisease, error) {
	d, err := r.GetByID(id)
	if err != nil {
		return nil, err
	}
	d.Name = name
	d.NameAr = nameAr
	d.Description = desc
	if err := r.db.Save(d).Error; err != nil {
		return nil, err
	}
	return d, nil
}

func (r *Repository) Delete(id uint) error {
	return r.db.Delete(&ChronicDisease{}, id).Error
}
