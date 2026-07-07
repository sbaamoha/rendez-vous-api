package clinicpatients

import (
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(cp *ClinicPatient) error {
	return r.db.Create(cp).Error
}

func (r *Repository) Save(cp *ClinicPatient) error {
	return r.db.Save(cp).Error
}

func (r *Repository) FindByID(id uint) (*ClinicPatient, error) {
	var cp ClinicPatient
	if err := r.db.First(&cp, id).Error; err != nil {
		return nil, err
	}
	return &cp, nil
}

func (r *Repository) FindByIDAndClinic(id, clinicID uint) (*ClinicPatient, error) {
	var cp ClinicPatient
	err := r.db.Where("id = ? AND clinic_id = ?", id, clinicID).First(&cp).Error
	if err != nil {
		return nil, err
	}
	return &cp, nil
}

func (r *Repository) FindByClinicAndPhone(clinicID uint, phoneNormalized string) (*ClinicPatient, error) {
	var cp ClinicPatient
	err := r.db.Where("clinic_id = ? AND phone_normalized = ?", clinicID, phoneNormalized).First(&cp).Error
	if err != nil {
		return nil, err
	}
	return &cp, nil
}

func (r *Repository) Search(clinicID uint, search string, page, limit int) ([]ClinicPatient, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	q := r.db.Model(&ClinicPatient{}).Where("clinic_id = ?", clinicID)
	if search != "" {
		like := "%" + search + "%"
		q = q.Where(
			"first_name LIKE ? OR last_name LIKE ? OR phone LIKE ? OR email LIKE ? OR CONCAT(first_name, ' ', last_name) LIKE ?",
			like, like, like, like, like,
		)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []ClinicPatient
	err := q.Order("last_name ASC, first_name ASC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&rows).Error
	return rows, total, err
}

func (r *Repository) CountAppointments(clinicPatientID uint) (int64, error) {
	var count int64
	err := r.db.Table("appointments").
		Where("clinic_patient_id = ? AND deleted_at IS NULL", clinicPatientID).
		Count(&count).Error
	return count, err
}

func (r *Repository) LinkByPhoneNormalized(phoneNormalized string, userID uint) ([]uint, error) {
	var ids []uint
	err := r.db.Model(&ClinicPatient{}).
		Where("phone_normalized = ? AND user_id IS NULL", phoneNormalized).
		Pluck("id", &ids).Error
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, nil
	}
	err = r.db.Model(&ClinicPatient{}).
		Where("id IN ?", ids).
		Update("user_id", userID).Error
	return ids, err
}

func (r *Repository) BackfillAppointmentsPatientID(clinicPatientIDs []uint, userID uint) error {
	if len(clinicPatientIDs) == 0 {
		return nil
	}
	return r.db.Exec(`
		UPDATE appointments
		SET patient_id = ?
		WHERE clinic_patient_id IN ? AND patient_id IS NULL AND deleted_at IS NULL
	`, userID, clinicPatientIDs).Error
}
