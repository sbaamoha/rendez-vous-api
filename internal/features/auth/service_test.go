package auth_test

import (
	"testing"
	"time"

	"github.com/sba/rendez-vous-api/internal/config"
	"github.com/sba/rendez-vous-api/internal/features/auth"
	"github.com/sba/rendez-vous-api/internal/features/users"
	"gorm.io/gorm"
)

// ── Helpers ───────────────────────────────────────────────────────────────


func strPtr(s string) *string { return &s }

func testCfg() *config.Config {
	return &config.Config{
		JWTSecret:       "test-secret-32-chars-minimum-ok!",
		AccessTokenTTL:  15,
		RefreshTokenTTL: 7,
	}
}

// ── Mock: users.Store ──────────────────────────────────────────────────────

type mockUserRepo struct {
	byEmail map[string]*users.User
	byPhone map[string]*users.User
	byID    map[uint]*users.User
	nextID  uint
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		byEmail: make(map[string]*users.User),
		byPhone: make(map[string]*users.User),
		byID:    make(map[uint]*users.User),
		nextID:  1,
	}
}

func (m *mockUserRepo) Create(u *users.User) error {
	m.nextID++
	u.ID = m.nextID
	if u.Email != nil {
		m.byEmail[*u.Email] = u
	}
	if u.Phone != nil {
		m.byPhone[*u.Phone] = u
	}
	m.byID[u.ID] = u
	return nil
}

func (m *mockUserRepo) FindByEmail(email string) (*users.User, error) {
	if u, ok := m.byEmail[email]; ok {
		return u, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockUserRepo) FindByPhone(phone string) (*users.User, error) {
	if u, ok := m.byPhone[phone]; ok {
		return u, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockUserRepo) FindByID(id uint) (*users.User, error) {
	if u, ok := m.byID[id]; ok {
		return u, nil
	}
	return nil, gorm.ErrRecordNotFound
}

// ── Mock: auth.TokenStore ──────────────────────────────────────────────────

type mockTokenRepo struct {
	tokens map[string]*auth.RefreshToken
}

func newMockTokenRepo() *mockTokenRepo {
	return &mockTokenRepo{tokens: make(map[string]*auth.RefreshToken)}
}

func (m *mockTokenRepo) StoreRefreshToken(userID uint, token string, expiresAt time.Time) error {
	m.tokens[token] = &auth.RefreshToken{UserID: userID, Token: token, ExpiresAt: expiresAt}
	return nil
}

func (m *mockTokenRepo) FindRefreshToken(token string) (*auth.RefreshToken, error) {
	if rt, ok := m.tokens[token]; ok && rt.ExpiresAt.After(time.Now()) {
		return rt, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockTokenRepo) DeleteRefreshToken(token string) error {
	delete(m.tokens, token)
	return nil
}

func (m *mockTokenRepo) DeleteAllForUser(userID uint) error {
	for k, rt := range m.tokens {
		if rt.UserID == userID {
			delete(m.tokens, k)
		}
	}
	return nil
}

// ── Tests ─────────────────────────────────────────────────────────────────

func TestRegister_RequiresEmailOrPhone(t *testing.T) {
	svc := auth.NewService(testCfg(), newMockTokenRepo(), newMockUserRepo())
	_, err := svc.Register(auth.RegisterRequest{
		FirstName: "Ali", LastName: "Ben", Password: "pass1234", Role: "patient",
	})
	if err == nil {
		t.Fatal("expected error when neither email nor phone provided")
	}
}

func TestRegister_Success(t *testing.T) {
	svc := auth.NewService(testCfg(), newMockTokenRepo(), newMockUserRepo())
	user, err := svc.Register(auth.RegisterRequest{
		FirstName: "Ali", LastName: "Ben",
		Email:    strPtr("ali@test.dz"),
		Password: "pass1234",
		Role:     "patient",
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if user.ID == 0 {
		t.Error("expected non-zero ID")
	}
	if user.PasswordHash == "pass1234" {
		t.Error("password must be hashed")
	}
	if user.UUID == "" {
		t.Error("UUID must be set")
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	svc := auth.NewService(testCfg(), newMockTokenRepo(), newMockUserRepo())
	req := auth.RegisterRequest{
		FirstName: "A", LastName: "B", Email: strPtr("dup@test.dz"), Password: "pass1234", Role: "patient",
	}
	if _, err := svc.Register(req); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Register(req); err == nil {
		t.Fatal("expected duplicate email error on second register")
	}
}

func TestLogin_UnknownEmail(t *testing.T) {
	svc := auth.NewService(testCfg(), newMockTokenRepo(), newMockUserRepo())
	_, _, _, err := svc.Login(auth.LoginRequest{Email: strPtr("ghost@test.dz"), Password: "x"})
	if err == nil {
		t.Fatal("expected error for unknown email")
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	svc := auth.NewService(testCfg(), newMockTokenRepo(), newMockUserRepo())
	email := strPtr("doc@test.dz")
	_, _ = svc.Register(auth.RegisterRequest{
		FirstName: "Doc", LastName: "Tor", Email: email, Password: "correct99", Role: "doctor",
	})
	_, _, _, err := svc.Login(auth.LoginRequest{Email: email, Password: "wrong"})
	if err == nil {
		t.Fatal("expected invalid credentials error")
	}
}

func TestLogin_Success(t *testing.T) {
	tokenRepo := newMockTokenRepo()
	svc := auth.NewService(testCfg(), tokenRepo, newMockUserRepo())

	email := strPtr("doc@test.dz")
	_, _ = svc.Register(auth.RegisterRequest{
		FirstName: "Doc", LastName: "Tor", Email: email, Password: "secret99", Role: "doctor",
	})

	user, at, rt, err := svc.Login(auth.LoginRequest{Email: email, Password: "secret99"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if user == nil || at == "" || rt == "" {
		t.Error("expected user, access token, and refresh token")
	}
	if _, ok := tokenRepo.tokens[rt]; !ok {
		t.Error("refresh token should be persisted")
	}
}

func TestRefresh_InvalidToken(t *testing.T) {
	svc := auth.NewService(testCfg(), newMockTokenRepo(), newMockUserRepo())
	if _, err := svc.Refresh("garbage"); err == nil {
		t.Fatal("expected error for unknown refresh token")
	}
}

func TestLogout_ClearsToken(t *testing.T) {
	tokenRepo := newMockTokenRepo()
	userRepo := newMockUserRepo()
	svc := auth.NewService(testCfg(), tokenRepo, userRepo)

	email := strPtr("bye@test.dz")
	_, _ = svc.Register(auth.RegisterRequest{
		FirstName: "Bye", LastName: "Ser", Email: email, Password: "logout99", Role: "patient",
	})
	_, _, rt, _ := svc.Login(auth.LoginRequest{Email: email, Password: "logout99"})

	if err := svc.Logout(rt); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if _, ok := tokenRepo.tokens[rt]; ok {
		t.Error("refresh token should be deleted after logout")
	}
}
