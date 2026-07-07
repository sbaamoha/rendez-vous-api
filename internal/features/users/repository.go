package users

import "gorm.io/gorm"

// Store is the interface services depend on, allowing mock injection in tests.
type Store interface {
	Create(user *User) error
	FindByID(id uint) (*User, error)
	FindByEmail(email string) (*User, error)
	FindByPhone(phone string) (*User, error)
	FindIDsByRole(role string) ([]uint, error)
	Update(id uint, f PatchFields) (*User, error)
	UpdatePassword(id uint, hash string) error
	VerifyEmail(userID uint) error
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(user *User) error {
	return r.db.Create(user).Error
}

func (r *Repository) FindByID(id uint) (*User, error) {
	var user User
	if err := r.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) FindByEmail(email string) (*User, error) {
	var user User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) FindByPhone(phone string) (*User, error) {
	var user User
	if err := r.db.Where("phone = ?", phone).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) FindIDsByRole(role string) ([]uint, error) {
	var ids []uint
	err := r.db.Model(&User{}).Where("role = ? AND deleted_at IS NULL", role).Pluck("id", &ids).Error
	return ids, err
}

func (r *Repository) Update(id uint, f PatchFields) (*User, error) {
	updates := map[string]interface{}{}
	if f.FirstName != nil {
		updates["first_name"] = *f.FirstName
	}
	if f.LastName != nil {
		updates["last_name"] = *f.LastName
	}
	if f.Email != nil {
		updates["email"] = *f.Email
	}
	if f.Phone != nil {
		updates["phone"] = *f.Phone
	}
	if f.AvatarURL != nil {
		updates["avatar_url"] = *f.AvatarURL
	}
	if f.PreferredLanguage != nil {
		updates["preferred_language"] = *f.PreferredLanguage
	}
	if len(updates) == 0 {
		return r.FindByID(id)
	}
	if err := r.db.Model(&User{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	return r.FindByID(id)
}

func (r *Repository) UpdatePassword(id uint, hash string) error {
	return r.db.Model(&User{}).Where("id = ?", id).Update("password_hash", hash).Error
}

func (r *Repository) VerifyEmail(userID uint) error {
	return r.db.Model(&User{}).Where("id = ?", userID).Update("is_email_verified", true).Error
}

func (r *Repository) PreferredLanguage(id uint) (string, error) {
	var lang string
	err := r.db.Model(&User{}).Where("id = ?", id).Pluck("preferred_language", &lang).Error
	if err != nil {
		return "ar", err
	}
	if lang != "fr" {
		return "ar", nil
	}
	return "fr", nil
}

func (r *Repository) SearchPatients(name string, page, limit int) ([]User, int64, error) {
	q := r.db.Model(&User{}).Where("role = ? AND deleted_at IS NULL", "patient")
	if name != "" {
		like := "%" + name + "%"
		q = q.Where("first_name LIKE ? OR last_name LIKE ? OR CONCAT(first_name, ' ', last_name) LIKE ?", like, like, like)
	}
	var total int64
	q.Count(&total)
	offset := (page - 1) * limit
	var users []User
	err := q.Offset(offset).Limit(limit).Find(&users).Error
	return users, total, err
}
