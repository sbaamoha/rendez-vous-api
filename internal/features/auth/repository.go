package auth

import (
	"time"

	"gorm.io/gorm"
)

// TokenStore is the interface the Service depends on for refresh token persistence.
type TokenStore interface {
	StoreRefreshToken(userID uint, token string, expiresAt time.Time) error
	FindRefreshToken(token string) (*RefreshToken, error)
	DeleteRefreshToken(token string) error
	DeleteAllForUser(userID uint) error
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) StoreRefreshToken(userID uint, token string, expiresAt time.Time) error {
	return r.db.Create(&RefreshToken{
		UserID:    userID,
		Token:     token,
		ExpiresAt: expiresAt,
	}).Error
}

func (r *Repository) FindRefreshToken(token string) (*RefreshToken, error) {
	var rt RefreshToken
	err := r.db.Where("token = ? AND expires_at > ?", token, time.Now()).First(&rt).Error
	if err != nil {
		return nil, err
	}
	return &rt, nil
}

func (r *Repository) DeleteRefreshToken(token string) error {
	return r.db.Where("token = ?", token).Delete(&RefreshToken{}).Error
}

func (r *Repository) DeleteAllForUser(userID uint) error {
	return r.db.Where("user_id = ?", userID).Delete(&RefreshToken{}).Error
}
