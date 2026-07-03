package workinghours

import "gorm.io/gorm"

// ShiftLookup is the interface consumed by the appointments service.
type ShiftLookup interface {
	FindEnabledForDay(doctorID uint, day uint8) ([]WorkingHour, error)
}

// Store is the full interface consumed by the working-hours Service.
type Store interface {
	ShiftLookup
	FindByDoctorID(doctorID uint) ([]WorkingHour, error)
	ReplaceForDoctor(doctorID uint, shifts []WorkingHour) error
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindByDoctorID(doctorID uint) ([]WorkingHour, error) {
	var hours []WorkingHour
	err := r.db.Where("doctor_id = ?", doctorID).
		Order("day_of_week, start_time").
		Find(&hours).Error
	return hours, err
}

func (r *Repository) FindEnabledForDay(doctorID uint, day uint8) ([]WorkingHour, error) {
	var hours []WorkingHour
	err := r.db.Where("doctor_id = ? AND day_of_week = ? AND is_enabled = ?", doctorID, day, true).
		Order("start_time").
		Find(&hours).Error
	return hours, err
}

// ReplaceForDoctor deletes all shifts for the doctor and inserts the new set atomically.
func (r *Repository) ReplaceForDoctor(doctorID uint, shifts []WorkingHour) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("doctor_id = ?", doctorID).Delete(&WorkingHour{}).Error; err != nil {
			return err
		}
		if len(shifts) == 0 {
			return nil
		}
		return tx.Create(&shifts).Error
	})
}
