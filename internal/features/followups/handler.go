package followups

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
	svc     *Service
	docRepo *doctors.Repository
	secRepo *secretaries.Repository
}

func NewHandler(svc *Service, docRepo *doctors.Repository, secRepo *secretaries.Repository) *Handler {
	return &Handler{svc: svc, docRepo: docRepo, secRepo: secRepo}
}

func (h *Handler) resolveDoctorID(c *gin.Context) (doctorID uint, callerUserID uint, ok bool) {
	userID := c.MustGet("user_id").(uint)
	role := c.MustGet("user_role").(string)
	switch role {
	case roles.Doctor:
		doc, err := h.docRepo.FindByUserID(userID)
		if err != nil {
			response.NotFound(c, "doctor profile not found")
			return 0, 0, false
		}
		return doc.ID, userID, true
	case roles.Secretary:
		sec, err := h.secRepo.FindByUserID(userID)
		if err != nil {
			response.NotFound(c, "secretary profile not found")
			return 0, 0, false
		}
		return sec.DoctorID, userID, true
	}
	response.Forbidden(c, "forbidden")
	return 0, 0, false
}

func parseFollowUpID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.BadRequest(c, "invalid follow-up id")
		return 0, false
	}
	return uint(id), true
}

func mapErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		response.NotFound(c, err.Error())
	case errors.Is(err, ErrForbidden):
		response.Forbidden(c, err.Error())
	case errors.Is(err, ErrInvalidTransition), errors.Is(err, ErrInvalidDate):
		response.BadRequest(c, err.Error())
	default:
		response.BadRequest(c, err.Error())
	}
}

func (h *Handler) List(c *gin.Context) {
	doctorID, _, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	items, total, err := h.svc.List(doctorID, page, limit)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Paginated(c, items, total, page, limit)
}

func (h *Handler) Get(c *gin.Context) {
	doctorID, _, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	id, ok := parseFollowUpID(c)
	if !ok {
		return
	}
	f, err := h.svc.Get(id, doctorID)
	if err != nil {
		mapErr(c, err)
		return
	}
	response.OK(c, f)
}

func (h *Handler) Create(c *gin.Context) {
	doctorID, callerUserID, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	var req CreateFollowUpReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	f, err := h.svc.Create(doctorID, callerUserID, req)
	if err != nil {
		mapErr(c, err)
		return
	}
	response.Created(c, f)
}

func (h *Handler) Update(c *gin.Context) {
	doctorID, _, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	id, ok := parseFollowUpID(c)
	if !ok {
		return
	}
	var req UpdateFollowUpReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	f, err := h.svc.Update(id, doctorID, req)
	if err != nil {
		mapErr(c, err)
		return
	}
	response.OK(c, f)
}

func (h *Handler) ReserveAppointment(c *gin.Context) {
	doctorID, _, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	id, ok := parseFollowUpID(c)
	if !ok {
		return
	}
	var req ReserveAppointmentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	f, err := h.svc.ReserveAppointment(id, doctorID, req)
	if err != nil {
		mapErr(c, err)
		return
	}
	response.OK(c, f)
}

func (h *Handler) Complete(c *gin.Context) {
	doctorID, _, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	id, ok := parseFollowUpID(c)
	if !ok {
		return
	}
	f, err := h.svc.Complete(id, doctorID)
	if err != nil {
		mapErr(c, err)
		return
	}
	response.OK(c, f)
}

func (h *Handler) Cancel(c *gin.Context) {
	doctorID, _, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	id, ok := parseFollowUpID(c)
	if !ok {
		return
	}
	f, err := h.svc.Cancel(id, doctorID)
	if err != nil {
		mapErr(c, err)
		return
	}
	response.OK(c, f)
}
