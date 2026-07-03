package seeds

import (
	"encoding/json"
	"fmt"

	"github.com/sba/rendez-vous-api/internal/features/subscriptions"
	"gorm.io/gorm"
)

type planSeed struct {
	Name         string
	Price        float64
	DurationDays int
	Features     map[string]interface{}
}

var planData = []planSeed{
	{
		Name:         "Free Trial",
		Price:        0,
		DurationDays: 14,
		Features: map[string]interface{}{
			"marketplace_listing": true,
			"max_appointments":    10,
			"analytics":           false,
			"priority_support":    false,
		},
	},
	{
		Name:         "Basic",
		Price:        2500,
		DurationDays: 30,
		Features: map[string]interface{}{
			"marketplace_listing": true,
			"max_appointments":    -1,
			"analytics":           false,
			"priority_support":    false,
		},
	},
	{
		Name:         "Pro",
		Price:        5000,
		DurationDays: 30,
		Features: map[string]interface{}{
			"marketplace_listing": true,
			"max_appointments":    -1,
			"analytics":           true,
			"priority_support":    true,
		},
	},
}

func SeedSubscriptionPlans(db *gorm.DB) error {
	for _, p := range planData {
		var count int64
		db.Model(&subscriptions.SubscriptionPlan{}).Where("name = ?", p.Name).Count(&count)
		if count > 0 {
			continue
		}
		featJSON, err := json.Marshal(p.Features)
		if err != nil {
			return fmt.Errorf("marshal features for %q: %w", p.Name, err)
		}
		featStr := string(featJSON)
		plan := &subscriptions.SubscriptionPlan{
			Name:         p.Name,
			Price:        p.Price,
			DurationDays: p.DurationDays,
			Features:     &featStr,
			IsActive:     true,
		}
		if err := db.Create(plan).Error; err != nil {
			return fmt.Errorf("plan %q: %w", p.Name, err)
		}
	}
	return nil
}
