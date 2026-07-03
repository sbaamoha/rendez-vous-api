package workinghours

import (
	"testing"
)

// ── In-memory stub ────────────────────────────────────────────────────────

type stubRepo struct {
	shifts map[uint][]WorkingHour // doctorID → shifts stored
}

func newStubRepo() *stubRepo {
	return &stubRepo{shifts: make(map[uint][]WorkingHour)}
}

func (r *stubRepo) FindByDoctorID(doctorID uint) ([]WorkingHour, error) {
	return r.shifts[doctorID], nil
}

func (r *stubRepo) FindEnabledForDay(doctorID uint, day uint8) ([]WorkingHour, error) {
	var out []WorkingHour
	for _, s := range r.shifts[doctorID] {
		if s.DayOfWeek == day && s.IsEnabled {
			out = append(out, s)
		}
	}
	return out, nil
}

func (r *stubRepo) ReplaceForDoctor(doctorID uint, shifts []WorkingHour) error {
	r.shifts[doctorID] = shifts
	return nil
}

func newSvc() *Service { return NewService(newStubRepo()) }

// ── Tests ─────────────────────────────────────────────────────────────────

func TestReplace_Valid(t *testing.T) {
	svc := newSvc()
	req := ReplaceRequest{Shifts: []ShiftInput{
		{DayOfWeek: 1, StartTime: "08:00", EndTime: "12:00", IsEnabled: true},
		{DayOfWeek: 1, StartTime: "14:00", EndTime: "18:00", IsEnabled: true},
	}}
	list, err := svc.Replace(1, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 shifts, got %d", len(list))
	}
}

func TestReplace_InvalidDayOfWeek(t *testing.T) {
	svc := newSvc()
	req := ReplaceRequest{Shifts: []ShiftInput{
		{DayOfWeek: 7, StartTime: "08:00", EndTime: "12:00", IsEnabled: true},
	}}
	_, err := svc.Replace(1, req)
	if err != ErrInvalidDayOfWeek {
		t.Fatalf("expected ErrInvalidDayOfWeek, got %v", err)
	}
}

func TestReplace_InvalidTimeFormat(t *testing.T) {
	svc := newSvc()
	cases := []string{"8:00", "0800", "25:00", "08:60", "ab:cd"}
	for _, tc := range cases {
		req := ReplaceRequest{Shifts: []ShiftInput{
			{DayOfWeek: 1, StartTime: tc, EndTime: "12:00", IsEnabled: true},
		}}
		_, err := svc.Replace(1, req)
		if err != ErrInvalidTimeFormat {
			t.Errorf("time %q: expected ErrInvalidTimeFormat, got %v", tc, err)
		}
	}
}

func TestReplace_EndBeforeStart(t *testing.T) {
	svc := newSvc()
	req := ReplaceRequest{Shifts: []ShiftInput{
		{DayOfWeek: 1, StartTime: "12:00", EndTime: "08:00", IsEnabled: true},
	}}
	_, err := svc.Replace(1, req)
	if err != ErrEndBeforeStart {
		t.Fatalf("expected ErrEndBeforeStart, got %v", err)
	}
}

func TestReplace_EqualStartEnd(t *testing.T) {
	svc := newSvc()
	req := ReplaceRequest{Shifts: []ShiftInput{
		{DayOfWeek: 1, StartTime: "08:00", EndTime: "08:00", IsEnabled: true},
	}}
	_, err := svc.Replace(1, req)
	if err != ErrEndBeforeStart {
		t.Fatalf("expected ErrEndBeforeStart, got %v", err)
	}
}

func TestReplace_OverlappingShifts(t *testing.T) {
	svc := newSvc()
	req := ReplaceRequest{Shifts: []ShiftInput{
		{DayOfWeek: 1, StartTime: "08:00", EndTime: "13:00", IsEnabled: true},
		{DayOfWeek: 1, StartTime: "12:00", EndTime: "18:00", IsEnabled: true},
	}}
	_, err := svc.Replace(1, req)
	if err != ErrOverlappingShifts {
		t.Fatalf("expected ErrOverlappingShifts, got %v", err)
	}
}

func TestReplace_AdjacentShifts_OK(t *testing.T) {
	svc := newSvc()
	req := ReplaceRequest{Shifts: []ShiftInput{
		{DayOfWeek: 1, StartTime: "08:00", EndTime: "12:00", IsEnabled: true},
		{DayOfWeek: 1, StartTime: "12:00", EndTime: "18:00", IsEnabled: true},
	}}
	_, err := svc.Replace(1, req)
	if err != nil {
		t.Fatalf("adjacent shifts should not overlap: %v", err)
	}
}

func TestReplace_OverlapCheckedPerDay(t *testing.T) {
	svc := newSvc()
	// Same time range on different days — should pass.
	req := ReplaceRequest{Shifts: []ShiftInput{
		{DayOfWeek: 1, StartTime: "08:00", EndTime: "18:00", IsEnabled: true},
		{DayOfWeek: 2, StartTime: "08:00", EndTime: "18:00", IsEnabled: true},
	}}
	_, err := svc.Replace(1, req)
	if err != nil {
		t.Fatalf("different-day shifts should not conflict: %v", err)
	}
}

func TestGet(t *testing.T) {
	repo := newStubRepo()
	repo.shifts[5] = []WorkingHour{
		{ID: 1, DoctorID: 5, DayOfWeek: 0, StartTime: "09:00", EndTime: "17:00", IsEnabled: true},
	}
	svc := NewService(repo)
	list, err := svc.Get(5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 shift, got %d", len(list))
	}
}
