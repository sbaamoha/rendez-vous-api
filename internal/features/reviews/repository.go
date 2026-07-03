package reviews

import "gorm.io/gorm"

type Store interface {
	Create(r *Review) error
	FindByAppointmentID(apptID uint) (*Review, error)
	FindByDoctorID(doctorID uint, page, limit int) ([]Review, int64, error)
	ExistsForAppointment(apptID uint) (bool, error)
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(rev *Review) error { return r.db.Create(rev).Error }

func (r *Repository) FindByAppointmentID(apptID uint) (*Review, error) {
	var rev Review
	if err := r.db.Where("appointment_id = ?", apptID).First(&rev).Error; err != nil {
		return nil, err
	}
	return &rev, nil
}

func (r *Repository) FindByDoctorID(doctorID uint, page, limit int) ([]Review, int64, error) {
	var (
		items []Review
		total int64
	)
	q := r.db.Model(&Review{}).Where("doctor_id = ?", doctorID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("created_at DESC").
		Offset((page - 1) * limit).Limit(limit).
		Find(&items).Error
	return items, total, err
}

func (r *Repository) ExistsForAppointment(apptID uint) (bool, error) {
	var count int64
	err := r.db.Model(&Review{}).Where("appointment_id = ?", apptID).Count(&count).Error
	return count > 0, err
}
