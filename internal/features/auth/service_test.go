package auth_test

import (
	"errors"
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
		JWTSecret:      "test-secret-32-chars-minimum-ok!",
		AccessTokenTTL: 15,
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

func (m *mockUserRepo) Update(id uint, f users.PatchFields) (*users.User, error) {
	u, err := m.FindByID(id)
	if err != nil {
		return nil, err
	}
	if f.FirstName != nil {
		u.FirstName = *f.FirstName
	}
	if f.LastName != nil {
		u.LastName = *f.LastName
	}
	if f.Email != nil {
		u.Email = f.Email
	}
	if f.Phone != nil {
		u.Phone = f.Phone
	}
	return u, nil
}

func (m *mockUserRepo) UpdatePassword(id uint, hash string) error {
	u, err := m.FindByID(id)
	if err != nil {
		return err
	}
	u.PasswordHash = hash
	return nil
}

func (m *mockUserRepo) VerifyEmail(userID uint) error {
	u, err := m.FindByID(userID)
	if err != nil {
		return err
	}
	u.IsEmailVerified = true
	return nil
}

func (m *mockUserRepo) FindIDsByRole(role string) ([]uint, error) {
	var ids []uint
	for _, u := range m.byID {
		if u.Role == role {
			ids = append(ids, u.ID)
		}
	}
	return ids, nil
}

// ── Mock: auth.EmailVerificationStore ─────────────────────────────────────

type mockEmailVerStore struct {
	codes map[uint]*auth.EmailVerificationCode
}

func newMockEmailVerStore() *mockEmailVerStore {
	return &mockEmailVerStore{codes: make(map[uint]*auth.EmailVerificationCode)}
}

func (m *mockEmailVerStore) CreateVerificationCode(c *auth.EmailVerificationCode) error {
	m.codes[c.UserID] = c
	return nil
}

func (m *mockEmailVerStore) FindLatestVerificationCode(userID uint) (*auth.EmailVerificationCode, error) {
	if c, ok := m.codes[userID]; ok {
		return c, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockEmailVerStore) MarkVerificationCodeUsed(id uint) error { return nil }

// ── Mock: auth.ResetStore ──────────────────────────────────────────────────

type mockResetStore struct {
	codes  map[uint]*auth.PasswordResetCode
	tokens map[string]*auth.PasswordResetToken
}

func newMockResetStore() *mockResetStore {
	return &mockResetStore{
		codes:  make(map[uint]*auth.PasswordResetCode),
		tokens: make(map[string]*auth.PasswordResetToken),
	}
}

func (m *mockResetStore) FindLatestCode(userID uint) (*auth.PasswordResetCode, error) {
	if c, ok := m.codes[userID]; ok {
		return c, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockResetStore) CreateCode(c *auth.PasswordResetCode) error {
	m.codes[c.UserID] = c
	return nil
}

func (m *mockResetStore) MarkCodeUsed(id uint) error { return nil }

func (m *mockResetStore) CreateToken(t *auth.PasswordResetToken) error {
	m.tokens[t.Token] = t
	return nil
}

func (m *mockResetStore) FindToken(token string) (*auth.PasswordResetToken, error) {
	if t, ok := m.tokens[token]; ok && t.ExpiresAt.After(time.Now()) {
		return t, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockResetStore) MarkTokenUsed(id uint) error { return nil }

// ── Tests ─────────────────────────────────────────────────────────────────

func newSvc() (*auth.Service, *mockEmailVerStore, *mockUserRepo) {
	evStore := newMockEmailVerStore()
	uRepo := newMockUserRepo()
	svc := auth.NewService(testCfg(), evStore, uRepo, nil, newMockResetStore(), nil)
	return svc, evStore, uRepo
}

func TestRegister_Success(t *testing.T) {
	svc, _, _ := newSvc()
	user, err := svc.Register(auth.RegisterRequest{
		FirstName: "Ali", LastName: "Ben",
		Email:    "ali@test.dz",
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
	svc, _, _ := newSvc()
	req := auth.RegisterRequest{
		FirstName: "A", LastName: "B", Email: "dup@test.dz", Password: "pass1234", Role: "patient",
	}
	if _, err := svc.Register(req); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Register(req); err == nil {
		t.Fatal("expected duplicate email error on second register")
	}
}

func TestLogin_UnknownEmail(t *testing.T) {
	svc, _, _ := newSvc()
	_, _, err := svc.Login(auth.LoginRequest{Email: strPtr("ghost@test.dz"), Password: "x"})
	if err == nil {
		t.Fatal("expected error for unknown email")
	}
	if !errors.Is(err, auth.ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	svc, _, uRepo := newSvc()
	emailStr := "doc@test.dz"
	_, _ = svc.Register(auth.RegisterRequest{
		FirstName: "Doc", LastName: "Tor", Email: emailStr, Password: "correct99", Role: "doctor",
	})
	// Must verify first
	uRepo.byEmail[emailStr].IsEmailVerified = true

	_, _, err := svc.Login(auth.LoginRequest{Email: strPtr(emailStr), Password: "wrong"})
	if err == nil {
		t.Fatal("expected wrong password error")
	}
	if !errors.Is(err, auth.ErrWrongPassword) {
		t.Fatalf("expected ErrWrongPassword, got %v", err)
	}
}

func TestLogin_AllowsUnverifiedEmail(t *testing.T) {
	svc, _, _ := newSvc()
	emailStr := "unverified@test.dz"
	_, _ = svc.Register(auth.RegisterRequest{
		FirstName: "U", LastName: "V", Email: emailStr, Password: "pass1234", Role: "patient",
	})
	user, token, err := svc.Login(auth.LoginRequest{Email: strPtr(emailStr), Password: "pass1234"})
	if err != nil {
		t.Fatalf("expected login to succeed for unverified user: %v", err)
	}
	if user == nil || token == "" {
		t.Fatal("expected user and token")
	}
	if user.IsEmailVerified {
		t.Fatal("expected user to remain unverified")
	}
}

func TestLogin_Success(t *testing.T) {
	svc, _, uRepo := newSvc()

	emailStr := "doc@test.dz"
	_, _ = svc.Register(auth.RegisterRequest{
		FirstName: "Doc", LastName: "Tor", Email: emailStr, Password: "secret99", Role: "doctor",
	})
	// Mark email verified to allow login
	uRepo.byEmail[emailStr].IsEmailVerified = true

	user, at, err := svc.Login(auth.LoginRequest{Email: strPtr(emailStr), Password: "secret99"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if user == nil || at == "" {
		t.Error("expected user and access token")
	}
}

func TestVerifyEmail_Success(t *testing.T) {
	svc, evStore, _ := newSvc()

	emailStr := "verify@test.dz"
	_, _ = svc.Register(auth.RegisterRequest{
		FirstName: "V", LastName: "E", Email: emailStr, Password: "pass1234", Role: "patient",
	})

	// Get the OTP that was stored during registration
	var storedCode *auth.EmailVerificationCode
	for _, c := range evStore.codes {
		storedCode = c
	}
	if storedCode == nil {
		t.Fatal("no verification code stored after register")
	}

	user, token, err := svc.VerifyEmail(emailStr, storedCode.Code)
	if err != nil {
		t.Fatalf("verify email: %v", err)
	}
	if user == nil || token == "" {
		t.Error("expected user and token after verification")
	}
}

func TestVerifyEmail_WrongCode(t *testing.T) {
	svc, _, _ := newSvc()

	emailStr := "verify2@test.dz"
	_, _ = svc.Register(auth.RegisterRequest{
		FirstName: "V", LastName: "E", Email: emailStr, Password: "pass1234", Role: "patient",
	})

	_, _, err := svc.VerifyEmail(emailStr, "000000")
	if err == nil {
		t.Fatal("expected error for wrong verification code")
	}
}
