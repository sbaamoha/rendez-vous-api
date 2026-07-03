package jwtutil_test

import (
	"testing"
	"time"

	"github.com/sba/rendez-vous-api/internal/shared/jwtutil"
)

const secret = "test-secret-32-chars-minimum-ok!"

func TestSignAndParseAccessToken(t *testing.T) {
	token, err := jwtutil.SignAccessToken(42, "doctor", secret, 15)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	claims, err := jwtutil.ParseToken(token, secret)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.UserID != 42 {
		t.Errorf("user_id: got %d, want 42", claims.UserID)
	}
	if claims.Role != "doctor" {
		t.Errorf("role: got %s, want doctor", claims.Role)
	}
	if claims.ExpiresAt.Before(time.Now()) {
		t.Error("token should not be expired yet")
	}
}

func TestSignAndParseRefreshToken(t *testing.T) {
	token, err := jwtutil.SignRefreshToken(7, secret, 7)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	claims, err := jwtutil.ParseToken(token, secret)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.UserID != 7 {
		t.Errorf("user_id: got %d, want 7", claims.UserID)
	}
}

func TestParseToken_WrongSecret(t *testing.T) {
	token, _ := jwtutil.SignAccessToken(1, "patient", secret, 15)
	if _, err := jwtutil.ParseToken(token, "wrong-secret"); err == nil {
		t.Error("expected error with wrong secret")
	}
}

func TestParseToken_Expired(t *testing.T) {
	// TTL of 0 minutes → expired immediately
	token, _ := jwtutil.SignAccessToken(1, "patient", secret, 0)
	// Give it a moment to actually expire
	time.Sleep(time.Second)
	if _, err := jwtutil.ParseToken(token, secret); err == nil {
		t.Error("expected error for expired token")
	}
}

func TestParseToken_InvalidFormat(t *testing.T) {
	if _, err := jwtutil.ParseToken("not.a.token", secret); err == nil {
		t.Error("expected error for malformed token")
	}
}
