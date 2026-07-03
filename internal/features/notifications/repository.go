package notifications

import (
	"time"

	"gorm.io/gorm"
)

type Store interface {
	RegisterToken(t *DeviceToken) error
	FindTokensByUserID(userID uint) ([]DeviceToken, error)
	DeleteToken(userID uint, token string) error
	CreateNotification(n *Notification) error
	FindByUserID(userID uint, page, limit int) ([]Notification, int64, error)
	MarkRead(id, userID uint) error
	MarkAllRead(userID uint) error
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) RegisterToken(t *DeviceToken) error {
	return r.db.Where(DeviceToken{Token: t.Token}).
		Assign(DeviceToken{UserID: t.UserID, Platform: t.Platform}).
		FirstOrCreate(t).Error
}

func (r *Repository) FindTokensByUserID(userID uint) ([]DeviceToken, error) {
	var tokens []DeviceToken
	err := r.db.Where("user_id = ?", userID).Find(&tokens).Error
	return tokens, err
}

func (r *Repository) DeleteToken(userID uint, token string) error {
	return r.db.Where("user_id = ? AND token = ?", userID, token).
		Delete(&DeviceToken{}).Error
}

func (r *Repository) CreateNotification(n *Notification) error {
	return r.db.Create(n).Error
}

func (r *Repository) FindByUserID(userID uint, page, limit int) ([]Notification, int64, error) {
	var (
		items []Notification
		total int64
	)
	q := r.db.Model(&Notification{}).Where("user_id = ?", userID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("created_at DESC").
		Offset((page - 1) * limit).Limit(limit).
		Find(&items).Error
	return items, total, err
}

func (r *Repository) MarkRead(id, userID uint) error {
	now := time.Now()
	return r.db.Model(&Notification{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("read_at", now).Error
}

func (r *Repository) MarkAllRead(userID uint) error {
	now := time.Now()
	return r.db.Model(&Notification{}).
		Where("user_id = ? AND read_at IS NULL", userID).
		Update("read_at", now).Error
}
