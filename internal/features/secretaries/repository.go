package secretaries

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

type SecretaryRow struct {
	ID        uint    `gorm:"column:id"`
	UserID    uint    `gorm:"column:user_id"`
	DoctorID  uint    `gorm:"column:doctor_id"`
	FirstName string  `gorm:"column:first_name"`
	LastName  string  `gorm:"column:last_name"`
	Email     *string `gorm:"column:email"`
	Phone     *string `gorm:"column:phone"`
}

func (r *Repository) FindByUserID(userID uint) (*Secretary, error) {
	var s Secretary
	if err := r.db.Where("user_id = ?", userID).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *Repository) FindByDoctorID(doctorID uint) ([]SecretaryRow, error) {
	var rows []SecretaryRow
	err := r.db.Table("secretaries s").
		Select("s.id, s.user_id, s.doctor_id, u.first_name, u.last_name, u.email, u.phone").
		Joins("JOIN users u ON u.id = s.user_id AND u.deleted_at IS NULL").
		Where("s.doctor_id = ? AND s.deleted_at IS NULL", doctorID).
		Scan(&rows).Error
	return rows, err
}

func (r *Repository) Create(s *Secretary) error {
	return r.db.Create(s).Error
}

// Delete soft-deletes only if the secretary belongs to this doctor.
func (r *Repository) Delete(id, doctorID uint) error {
	result := r.db.Where("id = ? AND doctor_id = ?", id, doctorID).Delete(&Secretary{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
