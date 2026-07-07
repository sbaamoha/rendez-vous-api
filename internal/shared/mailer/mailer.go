package mailer

import (
	"log"
	"net/smtp"
)

// Provider is the interface for sending emails.
type Provider interface {
	Send(to, subject, body string) error
}

// MockProvider logs emails instead of sending them.
type MockProvider struct{}

func (m *MockProvider) Send(to, subject, body string) error {
	log.Printf("[mailer] to=%s subject=%q body=%q", to, subject, body)
	return nil
}

// SMTPProvider sends emails via SMTP using Go stdlib net/smtp.
type SMTPProvider struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

func (s *SMTPProvider) Send(to, subject, body string) error {
	addr := s.Host + ":" + s.Port
	auth := smtp.PlainAuth("", s.Username, s.Password, s.Host)
	contentType := "text/plain; charset=UTF-8"
	if looksLikeHTML(body) {
		contentType = "text/html; charset=UTF-8"
	}
	msg := []byte("To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: " + contentType + "\r\n" +
		"\r\n" + body + "\r\n")
	return smtp.SendMail(addr, auth, s.From, []string{to}, msg)
}

func looksLikeHTML(body string) bool {
	return len(body) > 0 && body[0] == '<'
}
