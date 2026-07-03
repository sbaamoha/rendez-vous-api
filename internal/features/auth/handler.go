package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sba/rendez-vous-api/internal/config"
	"github.com/sba/rendez-vous-api/internal/features/users"
	"github.com/sba/rendez-vous-api/internal/shared/response"
)

type Handler struct {
	svc      *Service
	cfg      *config.Config
	userRepo users.Store
}

func NewHandler(svc *Service, cfg *config.Config, userRepo users.Store) *Handler {
	return &Handler{svc: svc, cfg: cfg, userRepo: userRepo}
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

	response.Created(c, toUserResponse(user))
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	user, accessToken, refreshToken, err := h.svc.Login(req)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCredentials), errors.Is(err, ErrEmailOrPhoneRequired):
			response.Unauthorized(c, err.Error())
		default:
			response.InternalError(c)
		}
		return
	}

	h.setTokenCookies(c, accessToken, refreshToken)
	response.OK(c, toUserResponse(user))
}

func (h *Handler) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		response.Unauthorized(c, "missing refresh token")
		return
	}

	accessToken, err := h.svc.Refresh(refreshToken)
	if err != nil {
		h.clearTokenCookies(c)
		response.Unauthorized(c, err.Error())
		return
	}

	h.setAccessTokenCookie(c, accessToken)
	response.OK(c, gin.H{"message": "token refreshed"})
}

func (h *Handler) Logout(c *gin.Context) {
	refreshToken, _ := c.Cookie("refresh_token")
	if refreshToken != "" {
		_ = h.svc.Logout(refreshToken)
	}
	h.clearTokenCookies(c)
	response.OK(c, gin.H{"message": "logged out"})
}

func (h *Handler) Me(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	user, err := h.userRepo.FindByID(userID)
	if err != nil {
		response.NotFound(c, "user not found")
		return
	}
	response.OK(c, toUserResponse(user))
}

func (h *Handler) setTokenCookies(c *gin.Context, accessToken, refreshToken string) {
	c.SetSameSite(parseSameSite(h.cfg.CookieSameSite))
	c.SetCookie("access_token", accessToken, h.cfg.AccessTokenTTL*60, "/", "", h.cfg.CookieSecure, true)
	c.SetCookie("refresh_token", refreshToken, h.cfg.RefreshTokenTTL*24*60*60, "/", "", h.cfg.CookieSecure, true)
}

func (h *Handler) setAccessTokenCookie(c *gin.Context, accessToken string) {
	c.SetSameSite(parseSameSite(h.cfg.CookieSameSite))
	c.SetCookie("access_token", accessToken, h.cfg.AccessTokenTTL*60, "/", "", h.cfg.CookieSecure, true)
}

func (h *Handler) clearTokenCookies(c *gin.Context) {
	c.SetSameSite(parseSameSite(h.cfg.CookieSameSite))
	c.SetCookie("access_token", "", -1, "/", "", h.cfg.CookieSecure, true)
	c.SetCookie("refresh_token", "", -1, "/", "", h.cfg.CookieSecure, true)
}

func parseSameSite(s string) http.SameSite {
	switch strings.ToLower(s) {
	case "strict":
		return http.SameSiteStrictMode
	case "none":
		return http.SameSiteNoneMode
	default:
		return http.SameSiteLaxMode
	}
}
