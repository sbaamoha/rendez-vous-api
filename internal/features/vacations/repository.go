package vacations

import (
	"errors"

	"gorm.io/gorm"
)

type Store interface {
	Create(v *Vacation) error
	Save(v *Vacation) error
	FindByID(id uint) (*Vacation, error)
	FindByDoctorID(doctorID uint) ([]Vacation, error)
	HasOverlap(doctorID uint, startDate, endDate string) (bool, error)
	IsDateBlocked(doctorID uint, date string) (bool, error)
	CreateWatch(w *VacationWatch) error
	DeleteWatch(patientID, doctorID uint) error
	HasWatch(patientID, doctorID uint) (bool, error)
	ListWatchersForDoctor(doctorID uint) ([]VacationWatch, error)
	DeleteWatchesForDoctor(doctorID uint) error
	ListWatchDoctorIDs() ([]uint, error)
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

// IsDateBlocked reports whether the doctor has an active vacation on the given date (YYYY-MM-DD).
func (r *Repository) IsDateBlocked(doctorID uint, date string) (bool, error) {
	var count int64
	err := r.db.Model(&Vacation{}).
		Where(`doctor_id = ? AND status = 'active' AND
			DATE(start_date) <= ? AND DATE(end_date) >= ?`,
			doctorID, date, date).
		Count(&count).Error
	return count > 0, err
}

// ActiveVacationEnd returns the end date of an active vacation covering date, if any.
func (r *Repository) ActiveVacationEnd(doctorID uint, date string) (*string, error) {
	var v Vacation
	err := r.db.Where(`doctor_id = ? AND status = 'active' AND
		DATE(start_date) <= ? AND DATE(end_date) >= ?`,
		doctorID, date, date).
		Order("end_date DESC").
		First(&v).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	end := v.EndDate.Format("2006-01-02")
	return &end, nil
}
