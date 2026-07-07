package auth

import (
	"time"

	"gorm.io/gorm"
)

// ResetStore handles password reset code and token persistence.
type ResetStore interface {
	// Codes
	FindLatestCode(userID uint) (*PasswordResetCode, error)
	CreateCode(c *PasswordResetCode) error
	MarkCodeUsed(id uint) error
	// Tokens
	CreateToken(t *PasswordResetToken) error
	FindToken(token string) (*PasswordResetToken, error)
	MarkTokenUsed(id uint) error
}

// EmailVerificationStore handles email OTP persistence.
type EmailVerificationStore interface {
	CreateVerificationCode(c *EmailVerificationCode) error
	FindLatestVerificationCode(userID uint) (*EmailVerificationCode, error)
	MarkVerificationCodeUsed(id uint) error
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// ── ResetStore impl ────────────────────────────────────────────────────────

func (r *Repository) FindLatestCode(userID uint) (*PasswordResetCode, error) {
	var c PasswordResetCode
	err := r.db.Where("user_id = ? AND used_at IS NULL", userID).Order("created_at DESC").First(&c).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *Repository) CreateCode(c *PasswordResetCode) error {
	return r.db.Create(c).Error
}

func (r *Repository) MarkCodeUsed(id uint) error {
	now := time.Now()
	return r.db.Model(&PasswordResetCode{}).Where("id = ?", id).Update("used_at", &now).Error
}

func (r *Repository) CreateToken(t *PasswordResetToken) error {
	return r.db.Create(t).Error
}

func (r *Repository) FindToken(token string) (*PasswordResetToken, error) {
	var t PasswordResetToken
	err := r.db.Where("token = ? AND used_at IS NULL AND expires_at > ?", token, time.Now()).First(&t).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *Repository) MarkTokenUsed(id uint) error {
	now := time.Now()
	return r.db.Model(&PasswordResetToken{}).Where("id = ?", id).Update("used_at", &now).Error
}

// ── EmailVerificationStore impl ────────────────────────────────────────────

func (r *Repository) CreateVerificationCode(c *EmailVerificationCode) error {
	return r.db.Create(c).Error
}

func (r *Repository) FindLatestVerificationCode(userID uint) (*EmailVerificationCode, error) {
	var c EmailVerificationCode
	err := r.db.Where("user_id = ? AND used_at IS NULL", userID).Order("created_at DESC").First(&c).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *Repository) MarkVerificationCodeUsed(id uint) error {
	now := time.Now()
	return r.db.Model(&EmailVerificationCode{}).Where("id = ?", id).Update("used_at", &now).Error
}
