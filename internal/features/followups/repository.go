package followups

import (
	"gorm.io/gorm"
)

type ListFilters struct {
	Status  string
	DueDate string // YYYY-MM-DD — filters next_follow_up_date
}

type followUpWithPatient struct {
	FollowUp
	PatientFirstName string  `gorm:"column:patient_first_name"`
	PatientLastName  string  `gorm:"column:patient_last_name"`
	PatientPhone     *string `gorm:"column:patient_phone"`
}

type Store interface {
	Create(f *FollowUp) error
	Save(f *FollowUp) error
	FindByID(id uint) (*FollowUp, error)
	FindByIDWithPatient(id uint) (*followUpWithPatient, error)
	FindByDoctorID(doctorID uint, page, limit int) ([]FollowUp, int64, error)
	FindByDoctorIDFiltered(doctorID uint, filters ListFilters, page, limit int) ([]followUpWithPatient, int64, error)
	StoreFile(file *FollowUpFile) error
	GetFiles(followUpID uint) ([]FollowUpFile, error)
	DeleteFile(id uint) (*FollowUpFile, error)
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

func (r *Repository) FindByIDWithPatient(id uint) (*followUpWithPatient, error) {
	var row followUpWithPatient
	err := r.db.Table("follow_ups AS f").
		Select(`f.*, u.first_name AS patient_first_name, u.last_name AS patient_last_name, u.phone AS patient_phone`).
		Joins("JOIN users u ON u.id = f.patient_id AND u.deleted_at IS NULL").
		Where("f.id = ? AND f.deleted_at IS NULL", id).
		Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

func (r *Repository) filteredBase(doctorID uint, filters ListFilters) *gorm.DB {
	q := r.db.Table("follow_ups AS f").
		Joins("JOIN users u ON u.id = f.patient_id AND u.deleted_at IS NULL").
		Where("f.doctor_id = ? AND f.deleted_at IS NULL", doctorID)
	if filters.Status != "" {
		q = q.Where("f.status = ?", filters.Status)
	}
	if filters.DueDate != "" {
		q = q.Where("DATE(f.next_follow_up_date) = ?", filters.DueDate)
	}
	return q
}

func (r *Repository) FindByDoctorIDFiltered(doctorID uint, filters ListFilters, page, limit int) ([]followUpWithPatient, int64, error) {
	var (
		items []followUpWithPatient
		total int64
	)
	q := r.filteredBase(doctorID, filters)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.
		Select(`f.*, u.first_name AS patient_first_name, u.last_name AS patient_last_name, u.phone AS patient_phone`).
		Order("f.next_follow_up_date ASC, f.created_at DESC").
		Offset((page - 1) * limit).Limit(limit).
		Scan(&items).Error
	return items, total, err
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

func (r *Repository) StoreFile(file *FollowUpFile) error {
	return r.db.Create(file).Error
}

func (r *Repository) GetFiles(followUpID uint) ([]FollowUpFile, error) {
	var files []FollowUpFile
	err := r.db.Where("follow_up_id = ?", followUpID).Order("created_at DESC").Find(&files).Error
	return files, err
}

// DeleteFile deletes the file record and returns it so the caller can remove the actual file.
func (r *Repository) DeleteFile(id uint) (*FollowUpFile, error) {
	var f FollowUpFile
	if err := r.db.First(&f, id).Error; err != nil {
		return nil, err
	}
	if err := r.db.Delete(&f).Error; err != nil {
		return nil, err
	}
	return &f, nil
}
