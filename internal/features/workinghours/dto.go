package workinghours

type ShiftInput struct {
	DayOfWeek uint8  `json:"day_of_week" binding:"max=6"`
	StartTime string `json:"start_time" binding:"required"`
	EndTime   string `json:"end_time" binding:"required"`
	IsEnabled bool   `json:"is_enabled"`
}

type ReplaceRequest struct {
	Shifts []ShiftInput `json:"shifts" binding:"required"`
}

type ShiftResponse struct {
	ID        uint   `json:"id"`
	DayOfWeek uint8  `json:"day_of_week"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	IsEnabled bool   `json:"is_enabled"`
}

func toResponse(h WorkingHour) ShiftResponse {
	return ShiftResponse{
		ID:        h.ID,
		DayOfWeek: h.DayOfWeek,
		StartTime: h.StartTime,
		EndTime:   h.EndTime,
		IsEnabled: h.IsEnabled,
	}
}

func toResponseList(hours []WorkingHour) []ShiftResponse {
	out := make([]ShiftResponse, len(hours))
	for i, h := range hours {
		out[i] = toResponse(h)
	}
	return out
}
