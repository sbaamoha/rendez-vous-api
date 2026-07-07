package doctors

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sba/rendez-vous-api/internal/features/clinics"
	"github.com/sba/rendez-vous-api/internal/features/secretaries"
	"github.com/sba/rendez-vous-api/internal/features/users"
	"github.com/sba/rendez-vous-api/internal/shared/notifier"
	"github.com/sba/rendez-vous-api/internal/shared/password"
	"github.com/sba/rendez-vous-api/internal/shared/response"
	"gorm.io/gorm"
)

type Handler struct {
	svc          *Service
	clinicSvc    *clinics.Service
	secretarySvc *secretaries.Service
	userRepo     users.Store
	notifier     notifier.Emitter
	appURL       string
}

func NewHandler(svc *Service, clinicSvc *clinics.Service, secretarySvc *secretaries.Service, userRepo users.Store, notifier notifier.Emitter, appURL string) *Handler {
	return &Handler{svc: svc, clinicSvc: clinicSvc, secretarySvc: secretarySvc, userRepo: userRepo, notifier: notifier, appURL: appURL}
}

// ── Public marketplace ──────────────────────────────────────────────────────

func (h *Handler) List(c *gin.Context) {
	f := Filters{
		Name:            c.Query("name"),
		AppointmentMode: c.Query("appointment_mode"),
	}
	if v, err := strconv.ParseUint(c.Query("specialty_id"), 10, 64); err == nil {
		f.SpecialtyID = uint(v)
	}
	if v, err := strconv.ParseUint(c.Query("wilaya_id"), 10, 64); err == nil {
		f.WilayaID = uint(v)
	}
	if v, err := strconv.ParseUint(c.Query("commune_id"), 10, 64); err == nil {
		f.CommuneID = uint(v)
	}
	if v, err := strconv.Atoi(c.DefaultQuery("page", "1")); err == nil {
		f.Page = v
	}
	if v, err := strconv.Atoi(c.DefaultQuery("limit", "20")); err == nil {
		f.Limit = v
	}

	list, err := h.svc.ListPublic(f)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, list)
}

func (h *Handler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.BadRequest(c, "invalid doctor id")
		return
	}

	doc, err := h.svc.GetPublicByID(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, "doctor not found")
		} else {
			response.InternalError(c)
		}
		return
	}

	go func() {
		_ = h.svc.IncrementProfileVisits(uint(id))
	}()

	response.OK(c, doc)
}

func (h *Handler) MostVisited(c *gin.Context) {
	limit := 10
	if v, err := strconv.Atoi(c.DefaultQuery("limit", "10")); err == nil && v > 0 {
		limit = v
	}
	if limit > 50 {
		limit = 50
	}
	list, err := h.svc.MostVisited(limit)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, list)
}

func (h *Handler) HighestRated(c *gin.Context) {
	limit := 10
	if v, err := strconv.Atoi(c.DefaultQuery("limit", "10")); err == nil && v > 0 {
		limit = v
	}
	if limit > 50 {
		limit = 50
	}
	list, err := h.svc.HighestRated(limit)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, list)
}

// ── Doctor console ──────────────────────────────────────────────────────────

func (h *Handler) GetProfile(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	// Auto-create profile if first login
	if _, err := h.svc.GetOrCreate(userID); err != nil {
		response.InternalError(c)
		return
	}

	row, err := h.svc.GetProfileWithDetails(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, "profile not found")
		} else {
			response.InternalError(c)
		}
		return
	}
	response.OK(c, toConsoleResponse(*row))
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	doc, err := h.svc.UpdateProfile(userID, req)
	if err != nil {
		response.InternalError(c)
		return
	}

	// Return updated profile with joined details
	row, err := h.svc.GetProfileWithDetails(doc.UserID)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, toConsoleResponse(*row))
}

func (h *Handler) GetCatalog(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	doc, err := h.svc.GetOrCreate(userID)
	if err != nil {
		response.InternalError(c)
		return
	}
	catalog, err := h.svc.GetCatalog(doc.ID)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, catalog)
}

func (h *Handler) UpdateCatalog(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	doc, err := h.svc.GetOrCreate(userID)
	if err != nil {
		response.InternalError(c)
		return
	}
	var req UpdateCatalogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	catalog, err := h.svc.UpdateCatalog(doc.ID, req)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, catalog)
}

func (h *Handler) UpdateClinic(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	var req clinics.UpsertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	doc, err := h.svc.GetOrCreate(userID)
	if err != nil {
		response.InternalError(c)
		return
	}

	clinic, err := h.clinicSvc.Upsert(doc.ClinicID, req)
	if err != nil {
		response.InternalError(c)
		return
	}

	// Link clinic to doctor if it was just created
	if doc.ClinicID == nil {
		if err := h.svc.SetClinicID(userID, clinic.ID); err != nil {
			response.InternalError(c)
			return
		}
	}

	response.OK(c, clinics.ToResponse(clinic))
}

func (h *Handler) ListSecretaries(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	doc, err := h.svc.GetOrCreate(userID)
	if err != nil {
		response.InternalError(c)
		return
	}

	list, err := h.secretarySvc.List(doc.ID)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, list)
}

func (h *Handler) AddSecretary(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	var req secretaries.CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	doc, err := h.svc.GetOrCreate(userID)
	if err != nil {
		response.InternalError(c)
		return
	}

	item, err := h.secretarySvc.Create(doc.ID, doc.ClinicID, req)
	if err != nil {
		switch {
		case errors.Is(err, secretaries.ErrEmailOrPhoneRequired):
			response.BadRequest(c, err.Error())
		case errors.Is(err, secretaries.ErrEmailAlreadyExists),
			errors.Is(err, secretaries.ErrPhoneAlreadyExists):
			response.Conflict(c, err.Error())
		default:
			response.InternalError(c)
		}
		return
	}
	response.Created(c, item)
}

func (h *Handler) RemoveSecretary(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	secID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || secID == 0 {
		response.BadRequest(c, "invalid secretary id")
		return
	}

	doc, err := h.svc.GetOrCreate(userID)
	if err != nil {
		response.InternalError(c)
		return
	}

	if err := h.secretarySvc.Delete(uint(secID), doc.ID); err != nil {
		if errors.Is(err, secretaries.ErrNotFound) {
			response.NotFound(c, "secretary not found")
		} else {
			response.InternalError(c)
		}
		return
	}
	response.OK(c, gin.H{"message": "secretary removed"})
}

// ── Admin routes ────────────────────────────────────────────────────────────

func (h *Handler) AdminListDoctors(c *gin.Context) {
	page := 1
	limit := 50
	if v, err := strconv.Atoi(c.DefaultQuery("page", "1")); err == nil && v > 0 {
		page = v
	}
	if v, err := strconv.Atoi(c.DefaultQuery("limit", "50")); err == nil && v > 0 {
		limit = v
	}

	list, total, err := h.svc.AdminListDoctors(page, limit)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Paginated(c, list, total, page, limit)
}

func (h *Handler) AdminGetDoctor(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.BadRequest(c, "invalid doctor id")
		return
	}
	row, err := h.svc.AdminGetDetail(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, "doctor not found")
		} else {
			response.InternalError(c)
		}
		return
	}
	user, err := h.userRepo.FindByID(row.UserID)
	if err != nil {
		response.InternalError(c)
		return
	}
	base := toConsoleResponse(*row)
	response.OK(c, AdminDoctorDetailResponse{
		DoctorConsoleResponse: base,
		FirstName:             user.FirstName,
		LastName:              user.LastName,
		Email:                 user.Email,
		Phone:                 user.Phone,
	})
}

func (h *Handler) AdminNotifyUploadDocuments(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.BadRequest(c, "invalid doctor id")
		return
	}
	doc, err := h.svc.AdminGetByID(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, "doctor not found")
		} else {
			response.InternalError(c)
		}
		return
	}
	if h.notifier != nil {
		h.notifier.Emit(doc.UserID, "verification_documents_required", nil, map[string]interface{}{
			"doctor_id": doc.ID,
		})
	}
	response.OK(c, gin.H{"message": "notification sent"})
}

func (h *Handler) AdminVerifyDoctor(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.BadRequest(c, "invalid doctor id")
		return
	}
	doc, err := h.svc.AdminVerify(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, "doctor not found")
		} else {
			response.InternalError(c)
		}
		return
	}
	response.OK(c, doc)
}

func (h *Handler) AdminRejectDoctor(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.BadRequest(c, "invalid doctor id")
		return
	}
	doc, err := h.svc.AdminReject(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, "doctor not found")
		} else {
			response.InternalError(c)
		}
		return
	}
	response.OK(c, doc)
}

type activateReq struct {
	IsActive bool `json:"is_active"`
}

func (h *Handler) AdminActivateDoctor(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.BadRequest(c, "invalid doctor id")
		return
	}
	var req activateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	doc, err := h.svc.AdminSetActive(uint(id), req.IsActive)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, "doctor not found")
		} else {
			response.InternalError(c)
		}
		return
	}
	response.OK(c, doc)
}

type AdminCreateDoctorReq struct {
	FirstName string  `json:"first_name" binding:"required"`
	LastName  string  `json:"last_name" binding:"required"`
	Email     string  `json:"email" binding:"required,email"`
	Password  string  `json:"password" binding:"required,min=8"`
	Phone     *string `json:"phone"`
}

func (h *Handler) AdminCreateDoctor(c *gin.Context) {
	var req AdminCreateDoctorReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// Check email uniqueness
	if _, err := h.userRepo.FindByEmail(req.Email); err == nil {
		response.Conflict(c, "email already in use")
		return
	}

	hash, err := password.Hash(req.Password)
	if err != nil {
		response.InternalError(c)
		return
	}

	user := &users.User{
		UUID:            uuid.NewString(),
		FirstName:       req.FirstName,
		LastName:        req.LastName,
		Email:           &req.Email,
		Phone:           req.Phone,
		PasswordHash:    hash,
		Role:            "doctor",
		IsEmailVerified: true,
	}
	if err := h.userRepo.Create(user); err != nil {
		response.InternalError(c)
		return
	}

	// Provision doctor profile
	if err := h.svc.Provision(user.ID, user.FirstName, user.LastName); err != nil {
		response.InternalError(c)
		return
	}

	doc, err := h.svc.AdminGetByUserID(user.ID)
	if err != nil {
		response.InternalError(c)
		return
	}

	response.Created(c, gin.H{
		"id":         user.ID,
		"doctor_id":  doc.ID,
		"first_name": user.FirstName,
		"last_name":  user.LastName,
		"email":      *user.Email,
		"role":       user.Role,
	})
}

func (h *Handler) AdminToggleVerify(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.BadRequest(c, "invalid doctor id")
		return
	}
	doc, err := h.svc.AdminGetByID(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, "doctor not found")
		} else {
			response.InternalError(c)
		}
		return
	}
	doc.IsVerified = !doc.IsVerified
	if err := h.svc.AdminSave(doc); err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, doc)
}

func (h *Handler) AdminToggleActive(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.BadRequest(c, "invalid doctor id")
		return
	}
	doc, err := h.svc.AdminGetByID(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, "doctor not found")
		} else {
			response.InternalError(c)
		}
		return
	}
	doc.IsActive = !doc.IsActive
	if err := h.svc.AdminSave(doc); err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, doc)
}

func (h *Handler) UploadClinicPhoto(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 5<<20)

	userID := c.MustGet("user_id").(uint)
	doc, err := h.svc.GetOrCreate(userID)
	if err != nil {
		response.InternalError(c)
		return
	}
	if doc.ClinicID == nil {
		response.BadRequest(c, "no clinic linked to your profile")
		return
	}

	file, header, err := c.Request.FormFile("photo")
	if err != nil {
		response.BadRequest(c, "photo is required")
		return
	}
	defer file.Close()

	buf := make([]byte, 512)
	if _, rerr := file.Read(buf); rerr != nil {
		response.InternalError(c)
		return
	}
	mime := http.DetectContentType(buf)
	if mime != "image/jpeg" && mime != "image/png" {
		response.BadRequest(c, "photo must be a JPEG or PNG image")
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

	_ = os.MkdirAll("uploads/clinics", 0755)
	filename := uuid.NewString() + ext
	savePath := "uploads/clinics/" + filename

	if err := c.SaveUploadedFile(header, savePath); err != nil {
		response.InternalError(c)
		return
	}

	photoURL := fmt.Sprintf("%s/%s", h.appURL, savePath)
	clinic, err := h.clinicSvc.UpdatePhoto(*doc.ClinicID, photoURL)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, clinics.ToResponse(clinic))
}
