package medicines

import "gorm.io/gorm"

type Store interface {
	List() ([]Medicine, error)
	GetByID(id uint) (*Medicine, error)
	Create(m *Medicine) error
	Update(id uint, name, nameAr string, desc *string) (*Medicine, error)
	Delete(id uint) error
}

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) List() ([]Medicine, error) {
	var items []Medicine
	err := r.db.Order("name").Find(&items).Error
	return items, err
}

func (r *Repository) GetByID(id uint) (*Medicine, error) {
	var m Medicine
	if err := r.db.First(&m, id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *Repository) Create(m *Medicine) error {
	return r.db.Create(m).Error
}

func (r *Repository) Update(id uint, name, nameAr string, desc *string) (*Medicine, error) {
	m, err := r.GetByID(id)
	if err != nil {
		return nil, err
	}
	m.Name = name
	m.NameAr = nameAr
	m.Description = desc
	if err := r.db.Save(m).Error; err != nil {
		return nil, err
	}
	return m, nil
}

func (r *Repository) Delete(id uint) error {
	return r.db.Delete(&Medicine{}, id).Error
}
