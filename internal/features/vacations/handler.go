package vacations

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sba/rendez-vous-api/internal/features/doctors"
	"github.com/sba/rendez-vous-api/internal/features/secretaries"
	"github.com/sba/rendez-vous-api/internal/shared/response"
	"github.com/sba/rendez-vous-api/internal/shared/roles"
	"github.com/sba/rendez-vous-api/internal/shared/secaudit"
)

type Handler struct {
	svc      *Service
	docRepo  *doctors.Repository
	secRepo  *secretaries.Repository
	secAudit secaudit.Logger
}

func NewHandler(svc *Service, docRepo *doctors.Repository, secRepo *secretaries.Repository, secAudit secaudit.Logger) *Handler {
	return &Handler{svc: svc, docRepo: docRepo, secRepo: secRepo, secAudit: secAudit}
}

func (h *Handler) resolveDoctorID(c *gin.Context) (uint, bool) {
	userID := c.MustGet("user_id").(uint)
	role := c.MustGet("user_role").(string)
	switch role {
	case roles.Doctor:
		doc, err := h.docRepo.FindByUserID(userID)
		if err != nil {
			response.InternalError(c)
			return 0, false
		}
		return doc.ID, true
	case roles.Secretary:
		sec, err := h.secRepo.FindByUserID(userID)
		if err != nil {
			response.InternalError(c)
			return 0, false
		}
		return sec.DoctorID, true
	}
	response.Forbidden(c, "forbidden")
	return 0, false
}

func (h *Handler) List(c *gin.Context) {
	doctorID, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	items, err := h.svc.List(doctorID)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, items)
}

func (h *Handler) Preview(c *gin.Context) {
	doctorID, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	var req CreateVacationReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	preview, err := h.svc.Preview(doctorID, req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, preview)
}

func (h *Handler) Create(c *gin.Context) {
	doctorID, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	var req CreateVacationReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	vac, err := h.svc.Create(doctorID, req)
	if err != nil {
		if errors.Is(err, ErrOverlapExists) || errors.Is(err, ErrInvalidDateRange) || errors.Is(err, ErrInvalidDate) {
			response.BadRequest(c, err.Error())
			return
		}
		response.InternalError(c)
		return
	}
	h.auditIfSecretary(c, doctorID, "vacation.created", "vacation", vac.ID,
		req.StartDate+" – "+req.EndDate)
	response.Created(c, vac)
}

func (h *Handler) Cancel(c *gin.Context) {
	doctorID, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	vac, err := h.svc.Cancel(uint(id), doctorID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, ErrForbidden) {
			response.Forbidden(c, err.Error())
			return
		}
		if errors.Is(err, ErrAlreadyCancelled) {
			response.BadRequest(c, err.Error())
			return
		}
		response.InternalError(c)
		return
	}
	h.auditIfSecretary(c, doctorID, "vacation.cancelled", "vacation", uint(id), "")
	response.OK(c, vac)
}

func (h *Handler) auditIfSecretary(c *gin.Context, doctorID uint, action, entityType string, entityID uint, detail string) {
	if c.MustGet("user_role").(string) == roles.Secretary {
		h.secAudit.Log(c.MustGet("user_id").(uint), doctorID, action, entityType, entityID, detail)
	}
}
