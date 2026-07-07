package notifications

import (
	"encoding/json"
	"log"
	"time"

	"github.com/sba/rendez-vous-api/internal/shared/notifier"
)

type userLangReader interface {
	PreferredLanguage(userID uint) (string, error)
}

type Service struct {
	repo     Store
	provider PushProvider
	users    userLangReader
}

func NewService(repo Store, provider PushProvider, users userLangReader) *Service {
	return &Service{repo: repo, provider: provider, users: users}
}

// Emit implements notifier.Emitter. It runs in a goroutine so callers are never blocked.
func (s *Service) Emit(userID uint, eventType string, params map[string]string, data map[string]interface{}) {
	go func() {
		lang := "ar"
		if s.users != nil {
			if l, err := s.users.PreferredLanguage(userID); err == nil {
				lang = l
			}
		}
		title, body := notifier.Translate(eventType, lang, params)
		var dataStr *string
		if data != nil {
			b, _ := json.Marshal(data)
			str := string(b)
			dataStr = &str
		}
		n := &Notification{
			UserID: userID,
			Type:   eventType,
			Title:  title,
			Body:   body,
			Data:   dataStr,
		}
		if err := s.repo.CreateNotification(n); err != nil {
			log.Printf("[notify] store error: %v", err)
			return
		}
		// Send push to all registered device tokens.
		tokens, err := s.repo.FindTokensByUserID(userID)
		if err != nil {
			log.Printf("[notify] fetch tokens error: %v", err)
			return
		}
		for _, t := range tokens {
			if err := s.provider.Send(t.Token, title, body, data); err != nil {
				log.Printf("[notify] push error token=%s: %v", t.Token, err)
			}
		}
	}()
}

// ── Read-side helpers ────────────────────────────────────────────────────

func (s *Service) List(userID uint, page, limit int) ([]NotificationResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	items, total, err := s.repo.FindByUserID(userID, page, limit)
	if err != nil {
		return nil, 0, err
	}
	out := make([]NotificationResponse, len(items))
	for i, n := range items {
		out[i] = toNotifResponse(n)
	}
	return out, total, nil
}

func (s *Service) MarkRead(id, userID uint) error { return s.repo.MarkRead(id, userID) }
func (s *Service) MarkAllRead(userID uint) error  { return s.repo.MarkAllRead(userID) }

func (s *Service) RegisterToken(userID uint, req RegisterTokenReq) error {
	return s.repo.RegisterToken(&DeviceToken{
		UserID:   userID,
		Token:    req.Token,
		Platform: req.Platform,
	})
}

func toNotifResponse(n Notification) NotificationResponse {
	r := NotificationResponse{
		ID:        n.ID,
		Type:      n.Type,
		Title:     n.Title,
		Body:      n.Body,
		Data:      n.Data,
		CreatedAt: n.CreatedAt.Format(time.RFC3339),
	}
	if n.ReadAt != nil {
		s := n.ReadAt.Format(time.RFC3339)
		r.ReadAt = &s
	}
	return r
}
