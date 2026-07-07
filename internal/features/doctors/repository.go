package doctors

import (
	"fmt"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// marketplaceRow is a flat projection used for both public and console queries.
type marketplaceRow struct {
	DoctorID                      uint     `gorm:"column:doctor_id"`
	UserID                        uint     `gorm:"column:user_id"`
	DisplayName                   string   `gorm:"column:display_name"`
	Bio                           *string  `gorm:"column:bio"`
	ConsultationPrice             *float64 `gorm:"column:consultation_price"`
	AppointmentMode               string   `gorm:"column:appointment_mode"`
	QueueCapacity                 *int     `gorm:"column:queue_capacity"`
	AveragePatientDurationMinutes *int     `gorm:"column:average_patient_duration_minutes"`
	IsActive                      bool     `gorm:"column:is_active"`
	IsVerified                    bool     `gorm:"column:is_verified"`
	SpecialtyID                   *uint    `gorm:"column:specialty_id"`
	ClinicID                      *uint    `gorm:"column:clinic_id"`
	FirstName                     string   `gorm:"column:first_name"`
	LastName                      string   `gorm:"column:last_name"`
	UserAvatarURL                 *string  `gorm:"column:user_avatar_url"`
	SpecialtyName                 *string  `gorm:"column:specialty_name"`
	SpecialtyNameAr               *string  `gorm:"column:specialty_name_ar"`
	ClinicName                    *string  `gorm:"column:clinic_name"`
	ClinicAddress                 *string  `gorm:"column:clinic_address"`
	ClinicPhone                   *string  `gorm:"column:clinic_phone"`
	ClinicPhotoURL                *string  `gorm:"column:clinic_photo_url"`
	Latitude                      *float64 `gorm:"column:latitude"`
	Longitude                     *float64 `gorm:"column:longitude"`
	WilayaID                      *uint    `gorm:"column:wilaya_id"`
	WilayaName                    *string  `gorm:"column:wilaya_name"`
	CommuneID                     *uint    `gorm:"column:commune_id"`
	CommuneName                   *string  `gorm:"column:commune_name"`
}

const joinedSelect = `
    d.id AS doctor_id, d.user_id, d.display_name, d.bio, d.consultation_price,
    d.appointment_mode, d.queue_capacity, d.average_patient_duration_minutes,
    d.is_active, d.is_verified, d.specialty_id, d.clinic_id,
    u.first_name, u.last_name, u.avatar_url AS user_avatar_url,
    s.name AS specialty_name, s.name_ar AS specialty_name_ar,
    c.name AS clinic_name, c.address AS clinic_address, c.phone AS clinic_phone,
    c.photo_url AS clinic_photo_url, c.latitude, c.longitude,
    w.id AS wilaya_id, w.name AS wilaya_name,
    com.id AS commune_id, com.name AS commune_name
`

func (r *Repository) joinedBase() *gorm.DB {
	return r.db.Table("doctors d").
		Select(joinedSelect).
		Joins("JOIN users u ON u.id = d.user_id AND u.deleted_at IS NULL").
		Joins("LEFT JOIN specialties s ON s.id = d.specialty_id").
		Joins("LEFT JOIN clinics c ON c.id = d.clinic_id AND c.deleted_at IS NULL").
		Joins("LEFT JOIN wilayas w ON w.id = c.wilaya_id").
		Joins("LEFT JOIN communes com ON com.id = c.commune_id").
		Where("d.deleted_at IS NULL")
}

func (r *Repository) FindPublic(f Filters) ([]marketplaceRow, error) {
	q := r.joinedBase().Where("d.is_active = ? AND d.is_verified = ?", true, true)

	if f.Name != "" {
		like := fmt.Sprintf("%%%s%%", f.Name)
		q = q.Where("d.display_name LIKE ? OR CONCAT(u.first_name, ' ', u.last_name) LIKE ?", like, like)
	}
	if f.SpecialtyID > 0 {
		q = q.Where("d.specialty_id = ?", f.SpecialtyID)
	}
	if f.WilayaID > 0 {
		q = q.Where("c.wilaya_id = ?", f.WilayaID)
	}
	if f.CommuneID > 0 {
		q = q.Where("c.commune_id = ?", f.CommuneID)
	}
	if f.AppointmentMode != "" {
		q = q.Where("d.appointment_mode = ?", f.AppointmentMode)
	}

	offset := (f.Page - 1) * f.Limit
	var rows []marketplaceRow
	err := q.Offset(offset).Limit(f.Limit).Scan(&rows).Error
	return rows, err
}

func (r *Repository) FindPublicByID(id uint) (*marketplaceRow, error) {
	var row marketplaceRow
	err := r.joinedBase().
		Where("d.id = ? AND d.is_active = ? AND d.is_verified = ?", id, true, true).
		Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.DoctorID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

func (r *Repository) FindByUserIDWithDetails(userID uint) (*marketplaceRow, error) {
	var row marketplaceRow
	err := r.joinedBase().Where("d.user_id = ?", userID).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.DoctorID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

func (r *Repository) FindByDoctorIDWithDetails(id uint) (*marketplaceRow, error) {
	var row marketplaceRow
	err := r.joinedBase().Where("d.id = ?", id).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.DoctorID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

func (r *Repository) FindByUserID(userID uint) (*Doctor, error) {
	var d Doctor
	if err := r.db.Where("user_id = ?", userID).First(&d).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *Repository) FindByID(id uint) (*Doctor, error) {
	var d Doctor
	if err := r.db.First(&d, id).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *Repository) FindAll(page, limit int) ([]marketplaceRow, int64, error) {
	var total int64
	r.db.Model(&Doctor{}).Where("deleted_at IS NULL").Count(&total)

	offset := (page - 1) * limit
	var rows []marketplaceRow
	err := r.joinedBase().Offset(offset).Limit(limit).Scan(&rows).Error
	return rows, total, err
}

func (r *Repository) Create(d *Doctor) error {
	return r.db.Create(d).Error
}

func (r *Repository) Save(d *Doctor) error {
	return r.db.Save(d).Error
}

func (r *Repository) IncrementProfileVisits(id uint) error {
	return r.db.Model(&Doctor{}).Where("id = ?", id).
		UpdateColumn("profile_visits", gorm.Expr("profile_visits + 1")).Error
}

func (r *Repository) FindMostVisited(limit int) ([]marketplaceRow, error) {
	var rows []marketplaceRow
	err := r.joinedBase().
		Where("d.is_active = ? AND d.is_verified = ?", true, true).
		Order("d.profile_visits DESC").
		Limit(limit).
		Scan(&rows).Error
	return rows, err
}

func (r *Repository) FindHighestRated(limit int) ([]marketplaceRow, error) {
	var rows []marketplaceRow
	err := r.joinedBase().
		Where("d.is_active = ? AND d.is_verified = ?", true, true).
		Joins("LEFT JOIN reviews rev ON rev.doctor_id = d.id").
		Group("d.id, d.user_id, d.display_name, d.bio, d.consultation_price, d.appointment_mode, d.queue_capacity, d.average_patient_duration_minutes, d.is_active, d.is_verified, d.specialty_id, d.clinic_id, u.first_name, u.last_name, u.avatar_url, s.name, s.name_ar, c.name, c.address, c.phone, c.photo_url, c.latitude, c.longitude, w.id, w.name, com.id, com.name").
		Order("CASE WHEN AVG(rev.rating) IS NULL THEN 1 ELSE 0 END, AVG(rev.rating) DESC").
		Limit(limit).
		Scan(&rows).Error
	return rows, err
}

type doctorRatingStats struct {
	DoctorAvg   float64
	DoctorCount int64
	ClinicAvg   *float64
	ClinicCount int64
}

func (r *Repository) RatingStatsForDoctor(doctorID uint) (*doctorRatingStats, error) {
	var stats doctorRatingStats
	err := r.db.Table("reviews").
		Select(`
			COALESCE(AVG(rating), 0) AS doctor_avg,
			COUNT(*) AS doctor_count,
			AVG(clinic_rating) AS clinic_avg,
			COUNT(clinic_rating) AS clinic_count`).
		Where("doctor_id = ?", doctorID).
		Scan(&stats).Error
	if err != nil {
		return nil, err
	}
	return &stats, nil
}
