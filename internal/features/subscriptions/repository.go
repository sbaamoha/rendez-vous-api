package subscriptions

import "gorm.io/gorm"

type Store interface {
	// Plan operations
	FindPlans(onlyActive bool) ([]SubscriptionPlan, error)
	FindPlanByID(id uint) (*SubscriptionPlan, error)
	CreatePlan(p *SubscriptionPlan) error
	SavePlan(p *SubscriptionPlan) error
	// Subscription operations
	FindCurrentByDoctorID(doctorID uint) (*DoctorSubscription, error)
	CreateSubscription(s *DoctorSubscription) error
	// SubscriptionChecker (used by appointments via interface)
	IsActive(doctorID uint) (bool, error)
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) FindPlans(onlyActive bool) ([]SubscriptionPlan, error) {
	var plans []SubscriptionPlan
	q := r.db.Model(&SubscriptionPlan{})
	if onlyActive {
		q = q.Where("is_active = ?", true)
	}
	err := q.Order("price ASC").Find(&plans).Error
	return plans, err
}

func (r *Repository) FindPlanByID(id uint) (*SubscriptionPlan, error) {
	var p SubscriptionPlan
	if err := r.db.First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) CreatePlan(p *SubscriptionPlan) error { return r.db.Create(p).Error }
func (r *Repository) SavePlan(p *SubscriptionPlan) error   { return r.db.Save(p).Error }

func (r *Repository) FindCurrentByDoctorID(doctorID uint) (*DoctorSubscription, error) {
	var s DoctorSubscription
	err := r.db.Where("doctor_id = ? AND status = 'active' AND end_date >= CURDATE()", doctorID).
		Order("end_date DESC").First(&s).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *Repository) CreateSubscription(s *DoctorSubscription) error {
	return r.db.Create(s).Error
}

func (r *Repository) IsActive(doctorID uint) (bool, error) {
	var count int64
	err := r.db.Model(&DoctorSubscription{}).
		Where("doctor_id = ? AND status = 'active' AND end_date >= CURDATE()", doctorID).
		Count(&count).Error
	return count > 0, err
}
