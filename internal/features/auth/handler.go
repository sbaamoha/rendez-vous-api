package auth

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sba/rendez-vous-api/internal/config"
	"github.com/sba/rendez-vous-api/internal/features/doctors"
	"github.com/sba/rendez-vous-api/internal/features/users"
	"github.com/sba/rendez-vous-api/internal/shared/notifier"
	"github.com/sba/rendez-vous-api/internal/shared/response"
	"github.com/sba/rendez-vous-api/internal/shared/roles"
)

type ClinicPatientLinker interface {
	LinkByPhone(phone string, userID uint) error
}

type Handler struct {
	svc                *Service
	cfg                *config.Config
	userRepo           users.Store
	notifier           notifier.Emitter
	doctorRepo         doctors.DoctorByUserStore
	clinicPatientLinker ClinicPatientLinker
}

func NewHandler(svc *Service, cfg *config.Config, userRepo users.Store, n notifier.Emitter, doctorRepo doctors.DoctorByUserStore, linker ClinicPatientLinker) *Handler {
	return &Handler{svc: svc, cfg: cfg, userRepo: userRepo, notifier: n, doctorRepo: doctorRepo, clinicPatientLinker: linker}
}

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	user, err := h.svc.Register(req)
	if err != nil {
		switch {
		case errors.Is(err, ErrEmailOrPhoneRequired):
			response.BadRequest(c, err.Error())
		case errors.Is(err, ErrEmailAlreadyExists), errors.Is(err, ErrPhoneAlreadyExists):
			response.Conflict(c, err.Error())
		default:
			response.InternalError(c)
		}
		return
	}

	response.Created(c, RegisterResponse{Email: *user.Email})

	if user.Role == "doctor" {
		h.notifyAdminsDoctorRegistered(user)
	}
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	user, token, err := h.svc.Login(req)
	if err != nil {
		switch {
		case errors.Is(err, ErrUserNotFound):
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": err.Error(), "code": "USER_NOT_FOUND"})
		case errors.Is(err, ErrWrongPassword):
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": err.Error(), "code": "WRONG_PASSWORD"})
		case errors.Is(err, ErrEmailOrPhoneRequired):
			response.BadRequest(c, err.Error())
		case errors.Is(err, ErrInvalidCredentials):
			response.Unauthorized(c, err.Error())
		default:
			response.InternalError(c)
		}
		return
	}

	response.OK(c, LoginResponse{Token: token, User: toUserResponse(user)})
}

func (h *Handler) VerifyEmail(c *gin.Context) {
	var req VerifyEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	user, token, err := h.svc.VerifyEmail(req.Email, req.Code)
	if err != nil {
		response.BadRequest(c, "invalid or expired verification code")
		return
	}
	if user.Role == roles.Patient && user.Phone != nil && h.clinicPatientLinker != nil {
		_ = h.clinicPatientLinker.LinkByPhone(*user.Phone, user.ID)
	}
	response.OK(c, LoginResponse{Token: token, User: toUserResponse(user)})
}

func (h *Handler) ResendVerification(c *gin.Context) {
	var req ForgotPasswordReq // reuse: just has email
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.svc.SendVerificationOTP(req.Email); err != nil {
		switch {
		case errors.Is(err, ErrRateLimited):
			c.JSON(429, gin.H{"success": false, "error": err.Error()})
		case errors.Is(err, ErrEmailNotFound):
			// Don't reveal whether email exists
			response.OK(c, gin.H{"message": "code sent if account exists"})
		default:
			response.InternalError(c)
		}
		return
	}
	response.OK(c, gin.H{"message": "verification code sent"})
}

func (h *Handler) ForgotPassword(c *gin.Context) {
	var req ForgotPasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	err := h.svc.ForgotPassword(req.Email)
	if err != nil {
		switch {
		case errors.Is(err, ErrEmailNotFound):
			response.NotFound(c, err.Error())
		case errors.Is(err, ErrRateLimited):
			c.JSON(429, gin.H{"success": false, "error": err.Error()})
		default:
			response.InternalError(c)
		}
		return
	}
	response.OK(c, gin.H{"message": "Reset code sent"})
}

func (h *Handler) VerifyResetCode(c *gin.Context) {
	var req VerifyResetCodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	token, err := h.svc.VerifyResetCode(req.Email, req.Code)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, gin.H{"reset_token": token})
}

func (h *Handler) ResetPassword(c *gin.Context) {
	var req ResetPasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	err := h.svc.ResetPassword(req.ResetToken, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, ErrResetTokenInvalid):
			response.Unauthorized(c, err.Error())
		default:
			response.InternalError(c)
		}
		return
	}
	response.OK(c, gin.H{"message": "Password updated"})
}

func (h *Handler) ChangePassword(c *gin.Context) {
	var req ChangePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	userID := c.MustGet("user_id").(uint)
	if err := h.svc.ChangePassword(userID, req.CurrentPassword, req.NewPassword); err != nil {
		switch {
		case errors.Is(err, ErrWrongCurrentPassword):
			response.BadRequest(c, err.Error())
		default:
			response.InternalError(c)
		}
		return
	}
	response.OK(c, gin.H{"message": "password updated"})
}

func (h *Handler) Me(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	user, err := h.userRepo.FindByID(userID)
	if err != nil {
		response.Unauthorized(c, "user not found")
		return
	}
	response.OK(c, toUserResponse(user))
}

func (h *Handler) UpdateMe(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 5<<20)

	userID := c.MustGet("user_id").(uint)

	patch := users.PatchFields{}
	if v := c.PostForm("first_name"); v != "" {
		patch.FirstName = &v
	}
	if v := c.PostForm("last_name"); v != "" {
		patch.LastName = &v
	}
	if v := c.PostForm("email"); v != "" {
		patch.Email = &v
	}
	if v := c.PostForm("phone"); v != "" {
		patch.Phone = &v
	}
	if v := c.PostForm("preferred_language"); v == "ar" || v == "fr" {
		patch.PreferredLanguage = &v
	}

	if patch.Email != nil {
		existing, err := h.userRepo.FindByEmail(*patch.Email)
		if err == nil && existing.ID != userID {
			response.Conflict(c, ErrEmailAlreadyExists.Error())
			return
		}
	}
	if patch.Phone != nil {
		existing, err := h.userRepo.FindByPhone(*patch.Phone)
		if err == nil && existing.ID != userID {
			response.Conflict(c, ErrPhoneAlreadyExists.Error())
			return
		}
	}

	file, header, err := c.Request.FormFile("avatar")
	if err == nil {
		defer file.Close()

		buf := make([]byte, 512)
		if _, rerr := file.Read(buf); rerr != nil {
			response.InternalError(c)
			return
		}
		mime := http.DetectContentType(buf)
		if mime != "image/jpeg" && mime != "image/png" {
			response.BadRequest(c, "avatar must be a JPEG or PNG image")
			return
		}

		ext := strings.ToLower(filepath.Ext(header.Filename))
		if ext == "" {
			if mime == "image/png" {
				ext = ".png"
			} else {
				ext = ".jpg"
			}
		}

		_ = os.MkdirAll("uploads/avatars", 0755)
		filename := uuid.NewString() + ext
		savePath := "uploads/avatars/" + filename

		if err := c.SaveUploadedFile(header, savePath); err != nil {
			response.InternalError(c)
			return
		}

		if oldUser, err := h.userRepo.FindByID(userID); err == nil && oldUser.AvatarURL != nil {
			oldPath := strings.TrimPrefix(*oldUser.AvatarURL, h.cfg.AppURL+"/")
			_ = os.Remove(oldPath)
		}

		avatarURL := fmt.Sprintf("%s/%s", h.cfg.AppURL, savePath)
		patch.AvatarURL = &avatarURL
	}

	user, err := h.userRepo.Update(userID, patch)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, toUserResponse(user))
}

func (h *Handler) notifyAdminsDoctorRegistered(user *users.User) {
	if h.notifier == nil || h.doctorRepo == nil {
		return
	}
	doc, err := h.doctorRepo.FindByUserID(user.ID)
	if err != nil {
		return
	}
	adminIDs, err := h.userRepo.FindIDsByRole("admin")
	if err != nil || len(adminIDs) == 0 {
		return
	}
	name := strings.TrimSpace(doc.DisplayName)
	if name == "" {
		name = strings.TrimSpace(user.FirstName + " " + user.LastName)
	}
	params := map[string]string{"doctor_name": name}
	data := map[string]interface{}{"doctor_id": doc.ID}
	for _, adminID := range adminIDs {
		h.notifier.Emit(adminID, "doctor_pending_verification", params, data)
	}
}
