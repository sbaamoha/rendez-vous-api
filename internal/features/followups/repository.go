package followups

import "gorm.io/gorm"

type Store interface {
	Create(f *FollowUp) error
	Save(f *FollowUp) error
	FindByID(id uint) (*FollowUp, error)
	FindByDoctorID(doctorID uint, page, limit int) ([]FollowUp, int64, error)
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(f *FollowUp) error { return r.db.Create(f).Error }
func (r *Repository) Save(f *FollowUp) error   { return r.db.Save(f).Error }

func (r *Repository) FindByID(id uint) (*FollowUp, error) {
	var f FollowUp
	if err := r.db.First(&f, id).Error; err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *Repository) FindByDoctorID(doctorID uint, page, limit int) ([]FollowUp, int64, error) {
	var (
		items []FollowUp
		total int64
	)
	q := r.db.Model(&FollowUp{}).Where("doctor_id = ?", doctorID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("created_at DESC").
		Offset((page - 1) * limit).Limit(limit).
		Find(&items).Error
	return items, total, err
}
