package doctors

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sba/rendez-vous-api/internal/features/clinics"
	"github.com/sba/rendez-vous-api/internal/features/secretaries"
	"github.com/sba/rendez-vous-api/internal/shared/response"
	"gorm.io/gorm"
)

type Handler struct {
	svc          *Service
	clinicSvc    *clinics.Service
	secretarySvc *secretaries.Service
}

func NewHandler(svc *Service, clinicSvc *clinics.Service, secretarySvc *secretaries.Service) *Handler {
	return &Handler{svc: svc, clinicSvc: clinicSvc, secretarySvc: secretarySvc}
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
	response.OK(c, doc)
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
