package subscriptions

type CreatePlanReq struct {
	Name         string  `json:"name" binding:"required"`
	Price        float64 `json:"price" binding:"required,min=0"`
	DurationDays int     `json:"duration_days" binding:"required,min=1"`
	Features     *string `json:"features"`
}

type UpdatePlanReq struct {
	Name         *string  `json:"name"`
	Price        *float64 `json:"price"`
	DurationDays *int     `json:"duration_days"`
	Features     *string  `json:"features"`
	IsActive     *bool    `json:"is_active"`
}

type AssignSubscriptionReq struct {
	PlanID    uint   `json:"plan_id" binding:"required"`
	StartDate string `json:"start_date" binding:"required"` // YYYY-MM-DD
}
