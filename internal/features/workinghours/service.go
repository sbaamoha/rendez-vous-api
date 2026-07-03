package workinghours

import (
	"errors"
	"sort"
	"strconv"
)

var (
	ErrInvalidDayOfWeek  = errors.New("day_of_week must be 0 (Sunday) to 6 (Saturday)")
	ErrInvalidTimeFormat = errors.New("invalid time format, use HH:MM (00:00-23:59)")
	ErrEndBeforeStart    = errors.New("end_time must be after start_time")
	ErrOverlappingShifts = errors.New("shifts on the same day cannot overlap")
)

type Service struct {
	repo Store
}

func NewService(repo Store) *Service {
	return &Service{repo: repo}
}

func (s *Service) Get(doctorID uint) ([]ShiftResponse, error) {
	hours, err := s.repo.FindByDoctorID(doctorID)
	if err != nil {
		return nil, err
	}
	return toResponseList(hours), nil
}

func (s *Service) Replace(doctorID uint, req ReplaceRequest) ([]ShiftResponse, error) {
	if err := validateAll(req.Shifts); err != nil {
		return nil, err
	}

	models := make([]WorkingHour, 0, len(req.Shifts))
	for _, sh := range req.Shifts {
		models = append(models, WorkingHour{
			DoctorID:  doctorID,
			DayOfWeek: sh.DayOfWeek,
			StartTime: sh.StartTime,
			EndTime:   sh.EndTime,
			IsEnabled: sh.IsEnabled,
		})
	}

	if err := s.repo.ReplaceForDoctor(doctorID, models); err != nil {
		return nil, err
	}

	hours, err := s.repo.FindByDoctorID(doctorID)
	if err != nil {
		return nil, err
	}
	return toResponseList(hours), nil
}

// ── Validation helpers ────────────────────────────────────────────────────

func validateAll(shifts []ShiftInput) error {
	byDay := make(map[uint8][]ShiftInput)
	for _, sh := range shifts {
		if sh.DayOfWeek > 6 {
			return ErrInvalidDayOfWeek
		}
		if err := validateTime(sh.StartTime); err != nil {
			return err
		}
		if err := validateTime(sh.EndTime); err != nil {
			return err
		}
		if sh.EndTime <= sh.StartTime {
			return ErrEndBeforeStart
		}
		byDay[sh.DayOfWeek] = append(byDay[sh.DayOfWeek], sh)
	}
	for _, dayShifts := range byDay {
		if err := checkOverlap(dayShifts); err != nil {
			return err
		}
	}
	return nil
}

func validateTime(t string) error {
	if len(t) != 5 || t[2] != ':' {
		return ErrInvalidTimeFormat
	}
	h, err1 := strconv.Atoi(t[:2])
	m, err2 := strconv.Atoi(t[3:])
	if err1 != nil || err2 != nil || h > 23 || m > 59 {
		return ErrInvalidTimeFormat
	}
	return nil
}

func checkOverlap(shifts []ShiftInput) error {
	sorted := make([]ShiftInput, len(shifts))
	copy(sorted, shifts)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].StartTime < sorted[j].StartTime
	})
	for i := 1; i < len(sorted); i++ {
		// Overlap if previous end is after current start
		if sorted[i-1].EndTime > sorted[i].StartTime {
			return ErrOverlappingShifts
		}
	}
	return nil
}
