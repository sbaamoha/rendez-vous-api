package notifications

import "log"

// PushProvider abstracts the push delivery backend.
type PushProvider interface {
	Send(token, title, body string, data map[string]interface{}) error
}

// MockPushProvider logs the push without actually sending.
type MockPushProvider struct{}

func (m *MockPushProvider) Send(token, title, body string, data map[string]interface{}) error {
	log.Printf("[push] token=%s title=%q body=%q data=%v", token, title, body, data)
	return nil
}
