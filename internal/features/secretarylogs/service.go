package secretarylogs

import "log"

// Service implements secaudit.Logger and persists entries to the DB.
type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Log writes an audit entry asynchronously so it never blocks the caller.
func (s *Service) Log(secretaryUserID, doctorID uint, action, entityType string, entityID uint, detail string) {
	go func() {
		entry := &SecretaryLog{
			SecretaryUserID: secretaryUserID,
			DoctorID:        doctorID,
			Action:          action,
			EntityType:      entityType,
			EntityID:        entityID,
			Detail:          detail,
		}
		if err := s.repo.Create(entry); err != nil {
			log.Printf("[secaudit] failed to write log: %v", err)
		}
	}()
}

func (s *Service) List(doctorID uint, f ListFilters, page, limit int) ([]SecretaryLog, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return s.repo.List(doctorID, f, page, limit)
}
