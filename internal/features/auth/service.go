package auth

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/sba/rendez-vous-api/internal/config"
	"github.com/sba/rendez-vous-api/internal/features/users"
	"github.com/sba/rendez-vous-api/internal/shared/jwtutil"
	"github.com/sba/rendez-vous-api/internal/shared/password"
	"gorm.io/gorm"
)

var (
	ErrEmailOrPhoneRequired = errors.New("email or phone is required")
	ErrEmailAlreadyExists   = errors.New("email already in use")
	ErrPhoneAlreadyExists   = errors.New("phone already in use")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrInvalidRefreshToken  = errors.New("invalid or expired refresh token")
)

type Service struct {
	cfg      *config.Config
	authRepo TokenStore
	userRepo users.Store
}

func NewService(cfg *config.Config, authRepo TokenStore, userRepo users.Store) *Service {
	return &Service{cfg: cfg, authRepo: authRepo, userRepo: userRepo}
}

func (s *Service) Register(req RegisterRequest) (*users.User, error) {
	if req.Email == nil && req.Phone == nil {
		return nil, ErrEmailOrPhoneRequired
	}

	if req.Email != nil {
		_, err := s.userRepo.FindByEmail(*req.Email)
		if err == nil {
			return nil, ErrEmailAlreadyExists
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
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
		UUID:         uuid.NewString(),
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Email:        req.Email,
		Phone:        req.Phone,
		PasswordHash: hash,
		Role:         req.Role,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *Service) Login(req LoginRequest) (*users.User, string, string, error) {
	if req.Email == nil && req.Phone == nil {
		return nil, "", "", ErrEmailOrPhoneRequired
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
			return nil, "", "", ErrInvalidCredentials
		}
		return nil, "", "", err
	}

	if !password.Verify(req.Password, user.PasswordHash) {
		return nil, "", "", ErrInvalidCredentials
	}

	accessToken, err := jwtutil.SignAccessToken(user.ID, user.Role, s.cfg.JWTSecret, s.cfg.AccessTokenTTL)
	if err != nil {
		return nil, "", "", err
	}

	refreshToken, err := jwtutil.SignRefreshToken(user.ID, s.cfg.JWTSecret, s.cfg.RefreshTokenTTL)
	if err != nil {
		return nil, "", "", err
	}

	expiresAt := time.Now().Add(time.Duration(s.cfg.RefreshTokenTTL) * 24 * time.Hour)
	if err := s.authRepo.StoreRefreshToken(user.ID, refreshToken, expiresAt); err != nil {
		return nil, "", "", err
	}

	return user, accessToken, refreshToken, nil
}

func (s *Service) Refresh(refreshToken string) (string, error) {
	rt, err := s.authRepo.FindRefreshToken(refreshToken)
	if err != nil {
		return "", ErrInvalidRefreshToken
	}

	user, err := s.userRepo.FindByID(rt.UserID)
	if err != nil {
		return "", ErrInvalidRefreshToken
	}

	return jwtutil.SignAccessToken(user.ID, user.Role, s.cfg.JWTSecret, s.cfg.AccessTokenTTL)
}

func (s *Service) Logout(refreshToken string) error {
	return s.authRepo.DeleteRefreshToken(refreshToken)
}
