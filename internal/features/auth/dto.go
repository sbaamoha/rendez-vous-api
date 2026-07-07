package auth

import "github.com/sba/rendez-vous-api/internal/features/users"

type ForgotPasswordReq struct {
	Email string `json:"email" binding:"required,email"`
}

type VerifyResetCodeReq struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required,len=6"`
}

type ResetPasswordReq struct {
	ResetToken string `json:"reset_token" binding:"required"`
	Password   string `json:"password" binding:"required,min=8"`
}

type RegisterRequest struct {
	FirstName string  `json:"first_name" binding:"required,min=2,max=100"`
	LastName  string  `json:"last_name" binding:"required,min=2,max=100"`
	Email     string  `json:"email" binding:"required,email"`
	Phone     *string `json:"phone" binding:"omitempty,min=9,max=20"`
	Password  string  `json:"password" binding:"required,min=8"`
	Role      string  `json:"role" binding:"required,oneof=patient doctor"`
}

type UpdateMeRequest struct {
	FirstName         *string `json:"first_name" binding:"omitempty,min=2,max=100"`
	LastName          *string `json:"last_name"  binding:"omitempty,min=2,max=100"`
	Email             *string `json:"email"      binding:"omitempty,email"`
	Phone             *string `json:"phone"      binding:"omitempty,min=9,max=20"`
	PreferredLanguage *string `json:"preferred_language" binding:"omitempty,oneof=ar fr"`
}

type ChangePasswordReq struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8"`
}

type LoginRequest struct {
	Email    *string `json:"email" binding:"omitempty,email"`
	Phone    *string `json:"phone" binding:"omitempty"`
	Password string  `json:"password" binding:"required"`
}

type UserResponse struct {
	ID                uint    `json:"id"`
	UUID              string  `json:"uuid"`
	FirstName         string  `json:"first_name"`
	LastName          string  `json:"last_name"`
	Email             *string `json:"email,omitempty"`
	Phone             *string `json:"phone,omitempty"`
	Role              string  `json:"role"`
	AvatarURL         *string `json:"avatar_url,omitempty"`
	IsEmailVerified   bool    `json:"is_email_verified"`
	PreferredLanguage string  `json:"preferred_language"`
}

func toUserResponse(u *users.User) UserResponse {
	lang := u.PreferredLanguage
	if lang != "fr" {
		lang = "ar"
	}
	return UserResponse{
		ID:                u.ID,
		UUID:              u.UUID,
		FirstName:         u.FirstName,
		LastName:          u.LastName,
		Email:             u.Email,
		Phone:             u.Phone,
		Role:              u.Role,
		AvatarURL:         u.AvatarURL,
		IsEmailVerified:   u.IsEmailVerified,
		PreferredLanguage: lang,
	}
}

type LoginResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

type VerifyEmailRequest struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code"  binding:"required,len=6"`
}

type RegisterResponse struct {
	Email string `json:"email"`
}
