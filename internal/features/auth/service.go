package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/sba/rendez-vous-api/internal/config"
	"github.com/sba/rendez-vous-api/internal/features/users"
	"github.com/sba/rendez-vous-api/internal/shared/jwtutil"
	"github.com/sba/rendez-vous-api/internal/shared/mailer"
	"github.com/sba/rendez-vous-api/internal/shared/password"
	"gorm.io/gorm"
)

var (
	ErrEmailOrPhoneRequired = errors.New("email or phone is required")
	ErrEmailAlreadyExists   = errors.New("email already in use")
	ErrPhoneAlreadyExists   = errors.New("phone already in use")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrUserNotFound         = errors.New("account not found")
	ErrWrongPassword        = errors.New("wrong password")
	ErrEmailNotVerified     = errors.New("email not verified")
	ErrEmailNotFound        = errors.New("email not found")
	ErrRateLimited          = errors.New("please wait before requesting another code")
	ErrResetCodeInvalid     = errors.New("invalid or expired reset code")
	ErrResetTokenInvalid    = errors.New("invalid or expired reset token")
	ErrWrongCurrentPassword = errors.New("current password is incorrect")
)

const otpResendCooldown = 2 * time.Minute

// DoctorProvisioner is satisfied by doctors.Service — creates a doctor row on registration.
type DoctorProvisioner interface {
	Provision(userID uint, firstName, lastName string) error
}

type Service struct {
	cfg               *config.Config
	emailVerStore     EmailVerificationStore
	resetStore        ResetStore
	userRepo          users.Store
	doctorProvisioner DoctorProvisioner
	mailer            mailer.Provider
}

func NewService(cfg *config.Config, emailVerStore EmailVerificationStore, userRepo users.Store, dp DoctorProvisioner, resetStore ResetStore, m mailer.Provider) *Service {
	return &Service{cfg: cfg, emailVerStore: emailVerStore, resetStore: resetStore, userRepo: userRepo, doctorProvisioner: dp, mailer: m}
}

func (s *Service) Register(req RegisterRequest) (*users.User, error) {
	_, err := s.userRepo.FindByEmail(req.Email)
	if err == nil {
		return nil, ErrEmailAlreadyExists
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	if req.Phone != nil {
		_, err := s.userRepo.FindByPhone(*req.Phone)
		if err == nil {
			return nil, ErrPhoneAlreadyExists
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}

	hash, err := password.Hash(req.Password)
	if err != nil {
		return nil, err
	}

	user := &users.User{
		UUID:            uuid.NewString(),
		FirstName:       req.FirstName,
		LastName:        req.LastName,
		Email:           &req.Email,
		Phone:           req.Phone,
		PasswordHash:    hash,
		Role:            req.Role,
		IsEmailVerified: false,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	if user.Role == "doctor" && s.doctorProvisioner != nil {
		if err := s.doctorProvisioner.Provision(user.ID, user.FirstName, user.LastName); err != nil {
			return nil, err
		}
	}

	// Send verification OTP
	if s.emailVerStore != nil {
		code := mustGenCode()
		expiresAt := time.Now().Add(10 * time.Minute)
		_ = s.emailVerStore.CreateVerificationCode(&EmailVerificationCode{
			UserID:    user.ID,
			Code:      code,
			ExpiresAt: expiresAt,
		})
		if s.mailer != nil {
			subject, body := mailer.VerificationOTP(code)
			_ = s.mailer.Send(req.Email, subject, body)
		}
	}

	return user, nil
}

func (s *Service) Login(req LoginRequest) (*users.User, string, error) {
	if req.Email == nil && req.Phone == nil {
		return nil, "", ErrEmailOrPhoneRequired
	}

	var (
		user *users.User
		err  error
	)

	if req.Email != nil {
		user, err = s.userRepo.FindByEmail(*req.Email)
	} else {
		user, err = s.userRepo.FindByPhone(*req.Phone)
	}

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", ErrUserNotFound
		}
		return nil, "", err
	}

	if !password.Verify(req.Password, user.PasswordHash) {
		return nil, "", ErrWrongPassword
	}

	accessToken, err := jwtutil.SignAccessToken(user.ID, user.Role, s.cfg.JWTSecret, s.cfg.AccessTokenTTL)
	if err != nil {
		return nil, "", err
	}

	return user, accessToken, nil
}

// SendVerificationOTP resends a verification OTP to the given email.
func (s *Service) SendVerificationOTP(email string) error {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrEmailNotFound
		}
		return err
	}
	if user.IsEmailVerified {
		return nil // already verified, silently succeed
	}
	existing, err := s.emailVerStore.FindLatestVerificationCode(user.ID)
	if err == nil && time.Since(existing.CreatedAt) < otpResendCooldown {
		return ErrRateLimited
	}
	code := mustGenCode()
	expiresAt := time.Now().Add(10 * time.Minute)
	if err := s.emailVerStore.CreateVerificationCode(&EmailVerificationCode{
		UserID:    user.ID,
		Code:      code,
		ExpiresAt: expiresAt,
	}); err != nil {
		return err
	}
	subject, body := mailer.VerificationOTP(code)
	_ = s.mailer.Send(email, subject, body)
	return nil
}

// VerifyEmail checks the OTP code, marks email as verified, and returns a token.
func (s *Service) VerifyEmail(email, code string) (*users.User, string, error) {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return nil, "", ErrResetCodeInvalid
	}
	vc, err := s.emailVerStore.FindLatestVerificationCode(user.ID)
	if err != nil || vc.Code != code || vc.ExpiresAt.Before(time.Now()) {
		return nil, "", ErrResetCodeInvalid
	}
	if err := s.emailVerStore.MarkVerificationCodeUsed(vc.ID); err != nil {
		return nil, "", err
	}
	if err := s.userRepo.VerifyEmail(user.ID); err != nil {
		return nil, "", err
	}
	user.IsEmailVerified = true
	token, err := jwtutil.SignAccessToken(user.ID, user.Role, s.cfg.JWTSecret, s.cfg.AccessTokenTTL)
	if err != nil {
		return nil, "", err
	}
	return user, token, nil
}

// ForgotPassword sends a 6-digit reset code to the user's email.
// Rate-limited to one code per 2 minutes per user.
func (s *Service) ForgotPassword(email string) error {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrEmailNotFound
		}
		return err
	}

	// Rate-limit: reject if a code was issued within the cooldown window
	existing, err := s.resetStore.FindLatestCode(user.ID)
	if err == nil && time.Since(existing.CreatedAt) < otpResendCooldown {
		return ErrRateLimited
	}

	code := mustGenCode()
	expiresAt := time.Now().Add(10 * time.Minute)
	if err := s.resetStore.CreateCode(&PasswordResetCode{
		UserID:    user.ID,
		Code:      code,
		ExpiresAt: expiresAt,
	}); err != nil {
		return err
	}

	body := fmt.Sprintf("Votre code de réinitialisation est : %s (valable 10 minutes).", code)
	_ = s.mailer.Send(email, "Réinitialisation de mot de passe", body)
	return nil
}

// VerifyResetCode checks the 6-digit code and returns a short-lived reset token.
func (s *Service) VerifyResetCode(email, code string) (string, error) {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return "", ErrResetCodeInvalid
	}

	rc, err := s.resetStore.FindLatestCode(user.ID)
	if err != nil || rc.Code != code || rc.ExpiresAt.Before(time.Now()) {
		return "", ErrResetCodeInvalid
	}

	if err := s.resetStore.MarkCodeUsed(rc.ID); err != nil {
		return "", err
	}

	token := mustGenToken()
	if err := s.resetStore.CreateToken(&PasswordResetToken{
		Token:     token,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(15 * time.Minute),
	}); err != nil {
		return "", err
	}
	return token, nil
}

// ResetPassword sets a new password using the token from VerifyResetCode.
func (s *Service) ResetPassword(token, newPassword string) error {
	rt, err := s.resetStore.FindToken(token)
	if err != nil {
		return ErrResetTokenInvalid
	}

	hash, err := password.Hash(newPassword)
	if err != nil {
		return err
	}

	if err := s.userRepo.UpdatePassword(rt.UserID, hash); err != nil {
		return err
	}

	return s.resetStore.MarkTokenUsed(rt.ID)
}

func (s *Service) ChangePassword(userID uint, currentPw, newPw string) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return err
	}
	if !password.Verify(currentPw, user.PasswordHash) {
		return ErrWrongCurrentPassword
	}
	hash, err := password.Hash(newPw)
	if err != nil {
		return err
	}
	return s.userRepo.UpdatePassword(userID, hash)
}

func mustGenCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%06d", n.Int64())
}

func mustGenToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
