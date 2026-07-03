package vacations

import "gorm.io/gorm"

type Store interface {
	Create(v *Vacation) error
	Save(v *Vacation) error
	FindByID(id uint) (*Vacation, error)
	FindByDoctorID(doctorID uint) ([]Vacation, error)
	HasOverlap(doctorID uint, startDate, endDate string) (bool, error)
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(v *Vacation) error { return r.db.Create(v).Error }
func (r *Repository) Save(v *Vacation) error   { return r.db.Save(v).Error }

func (r *Repository) FindByID(id uint) (*Vacation, error) {
	var v Vacation
	if err := r.db.First(&v, id).Error; err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *Repository) FindByDoctorID(doctorID uint) ([]Vacation, error) {
	var items []Vacation
	err := r.db.Where("doctor_id = ?", doctorID).
		Order("start_date DESC").Find(&items).Error
	return items, err
}

// HasOverlap checks if an active vacation already covers any part of the requested range.
func (r *Repository) HasOverlap(doctorID uint, startDate, endDate string) (bool, error) {
	var count int64
	err := r.db.Model(&Vacation{}).
		Where(`doctor_id = ? AND status = 'active' AND
			DATE(start_date) <= ? AND DATE(end_date) >= ?`,
			doctorID, endDate, startDate).
		Count(&count).Error
	return count > 0, err
}
