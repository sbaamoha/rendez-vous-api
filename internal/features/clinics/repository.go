package clinics

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(c *Clinic) error {
	return r.db.Create(c).Error
}

func (r *Repository) FindByID(id uint) (*Clinic, error) {
	var c Clinic
	if err := r.db.First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *Repository) Save(c *Clinic) error {
	return r.db.Save(c).Error
}

type adminClinicRow struct {
	ClinicID    uint     `gorm:"column:clinic_id"`
	Name        string   `gorm:"column:name"`
	Address     *string  `gorm:"column:address"`
	Phone       *string  `gorm:"column:phone"`
	WilayaID    *uint    `gorm:"column:wilaya_id"`
	WilayaName  *string  `gorm:"column:wilaya_name"`
	CommuneID   *uint    `gorm:"column:commune_id"`
	CommuneName *string  `gorm:"column:commune_name"`
	Latitude    *float64 `gorm:"column:latitude"`
	Longitude   *float64 `gorm:"column:longitude"`
	PhotoURL    *string  `gorm:"column:photo_url"`
	DoctorCount int64    `gorm:"column:doctor_count"`
}

type adminClinicDoctorRow struct {
	DoctorID      uint    `gorm:"column:doctor_id"`
	DisplayName   string  `gorm:"column:display_name"`
	SpecialtyName *string `gorm:"column:specialty_name"`
	SpecialtyAr   *string `gorm:"column:specialty_name_ar"`
	IsActive      bool    `gorm:"column:is_active"`
	IsVerified    bool    `gorm:"column:is_verified"`
}

func (r *Repository) adminBaseQuery() *gorm.DB {
	return r.db.Table("clinics c").
		Select(`
			c.id AS clinic_id, c.name, c.address, c.phone,
			c.wilaya_id, w.name AS wilaya_name,
			c.commune_id, com.name AS commune_name,
			c.latitude, c.longitude, c.photo_url,
			(SELECT COUNT(*) FROM doctors d WHERE d.clinic_id = c.id AND d.deleted_at IS NULL) AS doctor_count
		`).
		Joins("LEFT JOIN wilayas w ON w.id = c.wilaya_id").
		Joins("LEFT JOIN communes com ON com.id = c.commune_id").
		Where("c.deleted_at IS NULL")
}

func (r *Repository) FindAllAdmin(search string, page, limit int) ([]adminClinicRow, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	countQ := r.db.Table("clinics c").Where("c.deleted_at IS NULL")
	if search != "" {
		like := "%" + search + "%"
		countQ = countQ.Where("c.name LIKE ? OR c.address LIKE ? OR c.phone LIKE ?", like, like, like)
	}
	var total int64
	if err := countQ.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	q := r.adminBaseQuery()
	if search != "" {
		like := "%" + search + "%"
		q = q.Where("c.name LIKE ? OR c.address LIKE ? OR c.phone LIKE ?", like, like, like)
	}
	var rows []adminClinicRow
	err := q.Order("c.name ASC").Offset((page - 1) * limit).Limit(limit).Scan(&rows).Error
	return rows, total, err
}

func (r *Repository) FindAdminByID(id uint) (*adminClinicRow, error) {
	var row adminClinicRow
	err := r.adminBaseQuery().Where("c.id = ?", id).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.ClinicID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

func (r *Repository) FindDoctorsByClinicID(clinicID uint) ([]adminClinicDoctorRow, error) {
	var rows []adminClinicDoctorRow
	err := r.db.Table("doctors d").
		Select(`
			d.id AS doctor_id, d.display_name, d.is_active, d.is_verified,
			s.name AS specialty_name, s.name_ar AS specialty_name_ar
		`).
		Joins("LEFT JOIN specialties s ON s.id = d.specialty_id").
		Where("d.clinic_id = ? AND d.deleted_at IS NULL", clinicID).
		Order("d.display_name ASC").
		Scan(&rows).Error
	return rows, err
}
