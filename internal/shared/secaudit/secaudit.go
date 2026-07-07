package secaudit

// Logger records an action performed by a secretary on behalf of a doctor.
// Implementations must be safe to call from any goroutine.
type Logger interface {
	Log(secretaryUserID, doctorID uint, action, entityType string, entityID uint, detail string)
}

// NoOp satisfies Logger without doing anything. Use when no audit store is wired (tests, etc.).
type NoOp struct{}

func (NoOp) Log(_, _ uint, _, _ string, _ uint, _ string) {}
