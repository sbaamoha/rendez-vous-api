package subscriptions

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

var (
	ErrPlanNotFound = errors.New("subscription plan not found")
	ErrNotFound     = errors.New("subscription not found")
)

type Service struct {
	repo Store
}

func NewService(repo Store) *Service { return &Service{repo: repo} }

func (s *Service) GetCurrentSubscription(doctorID uint) (*DoctorSubscription, error) {
	sub, err := s.repo.FindCurrentByDoctorID(doctorID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return sub, nil
}

func (s *Service) ListPlans(onlyActive bool) ([]SubscriptionPlan, error) {
	return s.repo.FindPlans(onlyActive)
}

func (s *Service) CreatePlan(req CreatePlanReq) (*SubscriptionPlan, error) {
	p := &SubscriptionPlan{
		Name:         req.Name,
		Price:        req.Price,
		DurationDays: req.DurationDays,
		Features:     req.Features,
		IsActive:     true,
	}
	return p, s.repo.CreatePlan(p)
}

func (s *Service) UpdatePlan(id uint, req UpdatePlanReq) (*SubscriptionPlan, error) {
	p, err := s.repo.FindPlanByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPlanNotFound
		}
		return nil, err
	}
	if req.Name != nil {
		p.Name = *req.Name
	}
	if req.Price != nil {
		p.Price = *req.Price
	}
	if req.DurationDays != nil {
		p.DurationDays = *req.DurationDays
	}
	if req.Features != nil {
		p.Features = req.Features
	}
	if req.IsActive != nil {
		p.IsActive = *req.IsActive
	}
	return p, s.repo.SavePlan(p)
}

func (s *Service) AssignSubscription(doctorID uint, req AssignSubscriptionReq) (*DoctorSubscription, error) {
	plan, err := s.repo.FindPlanByID(req.PlanID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPlanNotFound
		}
		return nil, err
	}
	start, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return nil, errors.New("invalid start_date format, expected YYYY-MM-DD")
	}
	end := start.AddDate(0, 0, plan.DurationDays)
	sub := &DoctorSubscription{
		DoctorID:  doctorID,
		PlanID:    plan.ID,
		StartDate: start,
		EndDate:   end,
		Status:    SubStatusActive,
	}
	return sub, s.repo.CreateSubscription(sub)
}
