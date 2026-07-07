package notifier

// Emitter is satisfied by the notifications.Service and used across feature handlers.
type Emitter interface {
	Emit(userID uint, eventType string, params map[string]string, data map[string]interface{})
}

// NoOp is a silent no-op used in tests and as a default.
type NoOp struct{}

func (n *NoOp) Emit(_ uint, _ string, _ map[string]string, _ map[string]interface{}) {}
