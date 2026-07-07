package secretarylogs

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(entry *SecretaryLog) error {
	return r.db.Create(entry).Error
}

type ListFilters struct {
	SecretaryUserID uint
	Action          string
	EntityType      string
}

func (r *Repository) List(doctorID uint, f ListFilters, page, limit int) ([]SecretaryLog, int64, error) {
	q := r.db.Model(&SecretaryLog{}).Where("doctor_id = ?", doctorID)
	if f.SecretaryUserID != 0 {
		q = q.Where("secretary_user_id = ?", f.SecretaryUserID)
	}
	if f.Action != "" {
		q = q.Where("action = ?", f.Action)
	}
	if f.EntityType != "" {
		q = q.Where("entity_type = ?", f.EntityType)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	var rows []SecretaryLog
	err := q.Order("created_at DESC").Offset(offset).Limit(limit).Find(&rows).Error
	return rows, total, err
}
