package locations

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindAllWilayas() ([]Wilaya, error) {
	var list []Wilaya
	err := r.db.Order("id").Find(&list).Error
	return list, err
}

func (r *Repository) FindCommunesByWilaya(wilayaID uint) ([]Commune, error) {
	var list []Commune
	err := r.db.Where("wilaya_id = ?", wilayaID).Order("name").Find(&list).Error
	return list, err
}
