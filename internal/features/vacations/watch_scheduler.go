package vacations

import (
	"context"
	"log"
	"time"

	"github.com/sba/rendez-vous-api/internal/features/doctors"
	"github.com/sba/rendez-vous-api/internal/shared/notifier"
)

// WatchScheduler notifies patients when a watched doctor is no longer on vacation.
type WatchScheduler struct {
	repo       *Repository
	doctorRepo *doctors.Repository
	notifier   notifier.Emitter
}

func NewWatchScheduler(repo *Repository, doctorRepo *doctors.Repository, n notifier.Emitter) *WatchScheduler {
	return &WatchScheduler{repo: repo, doctorRepo: doctorRepo, notifier: n}
}

func (s *WatchScheduler) Start(ctx context.Context) {
	s.run()
	ticker := time.NewTicker(1 * time.Hour)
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

func (s *WatchScheduler) run() {
	doctorIDs, err := s.repo.ListWatchDoctorIDs()
	if err != nil {
		log.Printf("[vacation-watch] list doctors error: %v", err)
		return
	}
	today := time.Now().Format("2006-01-02")
	for _, doctorID := range doctorIDs {
		blocked, err := s.repo.IsDateBlocked(doctorID, today)
		if err != nil {
			log.Printf("[vacation-watch] blocked check doctor=%d: %v", doctorID, err)
			continue
		}
		if !blocked {
			notifyDoctorBack(s.repo, s.doctorRepo, s.notifier, doctorID)
		}
	}
}

func notifyDoctorBack(repo Store, doctorRepo *doctors.Repository, n notifier.Emitter, doctorID uint) {
	watches, err := repo.ListWatchersForDoctor(doctorID)
	if err != nil || len(watches) == 0 {
		return
	}
	doc, err := doctorRepo.FindByID(doctorID)
	name := "Your doctor"
	if err == nil && doc.DisplayName != "" {
		name = doc.DisplayName
	}
	for _, w := range watches {
		n.Emit(w.PatientID, "doctor_back_from_vacation",
			map[string]string{"doctor_name": name},
			map[string]interface{}{"doctor_id": doctorID})
	}
	_ = repo.DeleteWatchesForDoctor(doctorID)
}
