package password_test

import (
	"testing"

	"github.com/sba/rendez-vous-api/internal/shared/password"
)

func TestHashAndVerify(t *testing.T) {
	plain := "supersecret123"
	hash, err := password.Hash(plain)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if hash == plain {
		t.Error("hash should differ from plain text")
	}
	if !password.Verify(plain, hash) {
		t.Error("Verify should return true for correct password")
	}
}

func TestVerify_WrongPassword(t *testing.T) {
	hash, _ := password.Hash("correct")
	if password.Verify("wrong", hash) {
		t.Error("Verify should return false for wrong password")
	}
}

func TestHash_DifferentSalts(t *testing.T) {
	h1, _ := password.Hash("same")
	h2, _ := password.Hash("same")
	if h1 == h2 {
		t.Error("two hashes of same password should differ (bcrypt salts)")
	}
}
