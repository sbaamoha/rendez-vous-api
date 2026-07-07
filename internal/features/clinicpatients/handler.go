package clinicpatients

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sba/rendez-vous-api/internal/features/doctors"
	"github.com/sba/rendez-vous-api/internal/features/secretaries"
	"github.com/sba/rendez-vous-api/internal/shared/response"
	"github.com/sba/rendez-vous-api/internal/shared/roles"
)

type Handler struct {
	svc          *Service
	doctorRepo   *doctors.Repository
	secretaryRepo *secretaries.Repository
}

func NewHandler(svc *Service, doctorRepo *doctors.Repository, secretaryRepo *secretaries.Repository) *Handler {
	return &Handler{svc: svc, doctorRepo: doctorRepo, secretaryRepo: secretaryRepo}
}

func (h *Handler) resolveClinicID(c *gin.Context) (uint, bool) {
	userID := c.MustGet("user_id").(uint)
	role := c.MustGet("user_role").(string)

	switch role {
	case roles.Doctor:
		doc, err := h.doctorRepo.FindByUserID(userID)
		if err != nil {
			response.InternalError(c)
			return 0, false
		}
		if doc.ClinicID == nil {
			response.BadRequest(c, ErrNoClinic.Error())
			return 0, false
		}
		return *doc.ClinicID, true
	case roles.Secretary:
		sec, err := h.secretaryRepo.FindByUserID(userID)
		if err != nil {
			response.InternalError(c)
			return 0, false
		}
		doc, err := h.doctorRepo.FindByID(sec.DoctorID)
		if err != nil {
			response.InternalError(c)
			return 0, false
		}
		if doc.ClinicID == nil {
			response.BadRequest(c, ErrNoClinic.Error())
			return 0, false
		}
		return *doc.ClinicID, true
	default:
		response.Forbidden(c, "forbidden")
		return 0, false
	}
}

func (h *Handler) List(c *gin.Context) {
	clinicID, ok := h.resolveClinicID(c)
	if !ok {
		return
	}
	search := c.Query("search")
	if search == "" {
		search = c.Query("name")
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	list, total, err := h.svc.List(clinicID, search, page, limit)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Paginated(c, list, total, page, limit)
}

func (h *Handler) Get(c *gin.Context) {
	clinicID, ok := h.resolveClinicID(c)
	if !ok {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.BadRequest(c, "invalid clinic patient id")
		return
	}
	item, err := h.svc.GetByID(clinicID, uint(id))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.NotFound(c, "clinic patient not found")
		} else {
			response.InternalError(c)
		}
		return
	}
	response.OK(c, item)
}

func (h *Handler) Create(c *gin.Context) {
	clinicID, ok := h.resolveClinicID(c)
	if !ok {
		return
	}
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	userID := c.MustGet("user_id").(uint)
	item, err := h.svc.Create(clinicID, userID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrPhoneRequired), errors.Is(err, ErrDuplicatePhone):
			response.BadRequest(c, err.Error())
		default:
			response.InternalError(c)
		}
		return
	}
	response.Created(c, item)
}

func (h *Handler) Update(c *gin.Context) {
	clinicID, ok := h.resolveClinicID(c)
	if !ok {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.BadRequest(c, "invalid clinic patient id")
		return
	}
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	item, err := h.svc.Update(clinicID, uint(id), req)
	if err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			response.NotFound(c, "clinic patient not found")
		case errors.Is(err, ErrPhoneRequired), errors.Is(err, ErrDuplicatePhone):
			response.BadRequest(c, err.Error())
		default:
			response.InternalError(c)
		}
		return
	}
	response.OK(c, item)
}
