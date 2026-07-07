package appointments

import (
	"context"
	"log"
	"time"

	"github.com/sba/rendez-vous-api/internal/shared/notifier"
)

// Scheduler sends appointment reminder notifications at 48h, 24h, and 3h before each appointment.
// It ticks every 30 minutes; the ±30-minute windows around each target ensure exactly one delivery.
type Scheduler struct {
	repo    *Repository
	emitter notifier.Emitter
}

func NewScheduler(repo *Repository, emitter notifier.Emitter) *Scheduler {
	return &Scheduler{repo: repo, emitter: emitter}
}

// Start blocks until ctx is cancelled. Run it in a goroutine.
func (s *Scheduler) Start(ctx context.Context) {
	s.run() // fire immediately so the first tick isn't 30 min away
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.run()
		case <-ctx.Done():
			return
		}
	}
}

func (s *Scheduler) run() {
	appts, err := s.repo.FindApprovedForReminderCheck()
	if err != nil {
		log.Printf("[reminder] fetch error: %v", err)
		return
	}

	now := time.Now()
	for _, a := range appts {
		dt := apptDateTime(a)
		diff := dt.Sub(now)

		// 48h window: [47h30m, 48h30m)
		if diff >= 47*time.Hour+30*time.Minute && diff < 48*time.Hour+30*time.Minute && a.Reminder48hSentAt == nil {
			s.send(a, "appointment_reminder_48", "reminder_48h_sent_at")
		}
		// 24h window: [23h30m, 24h30m)
		if diff >= 23*time.Hour+30*time.Minute && diff < 24*time.Hour+30*time.Minute && a.Reminder24hSentAt == nil {
			s.send(a, "appointment_reminder_24", "reminder_24h_sent_at")
		}
		// 3h window: [2h30m, 3h30m) — datetime mode only; queue has no fixed time
		if a.AppointmentTime != nil && diff >= 2*time.Hour+30*time.Minute && diff < 3*time.Hour+30*time.Minute && a.Reminder3hSentAt == nil {
			s.send(a, "appointment_reminder_3", "reminder_3h_sent_at")
		}
	}
}

func (s *Scheduler) send(a Appointment, eventType, col string) {
	if a.PatientID == nil {
		return
	}
	s.emitter.Emit(
		*a.PatientID,
		eventType,
		nil,
		map[string]interface{}{"appointment_id": a.ID},
	)
	if err := s.repo.MarkReminderSent(a.ID, col); err != nil {
		log.Printf("[reminder] mark sent failed appt=%d col=%s: %v", a.ID, col, err)
	}
}

// apptDateTime combines appointment_date and appointment_time into a single instant.
// For queue mode (no time), midnight on the appointment day is used.
func apptDateTime(a Appointment) time.Time {
	d := a.AppointmentDate
	loc := d.Location()
	if a.AppointmentTime != nil {
		t, err := time.Parse("15:04", *a.AppointmentTime)
		if err == nil {
			return time.Date(d.Year(), d.Month(), d.Day(), t.Hour(), t.Minute(), 0, 0, loc)
		}
	}
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc)
}
