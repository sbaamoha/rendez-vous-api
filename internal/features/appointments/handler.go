package appointments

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
	svc       *Service
	docRepo   *doctors.Repository
	secRepo   *secretaries.Repository
}

func NewHandler(svc *Service, docRepo *doctors.Repository, secRepo *secretaries.Repository) *Handler {
	return &Handler{svc: svc, docRepo: docRepo, secRepo: secRepo}
}

// resolveDoctorID returns the doctor's ID for the current caller.
// Doctors: look up by user_id in doctors table.
// Secretaries: look up their secretary row to find the assigned doctor_id.
func (h *Handler) resolveDoctorID(c *gin.Context) (uint, bool) {
	userID := c.MustGet("user_id").(uint)
	role := c.MustGet("user_role").(string)

	switch role {
	case roles.Doctor:
		doc, err := h.docRepo.FindByUserID(userID)
		if err != nil {
			response.NotFound(c, "doctor profile not found")
			return 0, false
		}
		return doc.ID, true
	case roles.Secretary:
		sec, err := h.secRepo.FindByUserID(userID)
		if err != nil {
			response.NotFound(c, "secretary profile not found")
			return 0, false
		}
		return sec.DoctorID, true
	}
	response.Forbidden(c, "forbidden")
	return 0, false
}

func parseApptID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.BadRequest(c, "invalid appointment id")
		return 0, false
	}
	return uint(id), true
}

func mapSvcErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		response.NotFound(c, err.Error())
	case errors.Is(err, ErrForbidden):
		response.Forbidden(c, "forbidden")
	case errors.Is(err, ErrInvalidTransition):
		response.BadRequest(c, err.Error())
	case errors.Is(err, ErrDoctorNotActive),
		errors.Is(err, ErrInvalidDate),
		errors.Is(err, ErrInvalidTime),
		errors.Is(err, ErrTimeRequired),
		errors.Is(err, ErrTimeNotAllowed),
		errors.Is(err, ErrNotWorkingDay),
		errors.Is(err, ErrTimeOutsideShift),
		errors.Is(err, ErrSlotConflict),
		errors.Is(err, ErrCapacityReached),
		errors.Is(err, ErrAlreadyBooked):
		response.BadRequest(c, err.Error())
	default:
		response.InternalError(c)
	}
}

// ── Patient routes ────────────────────────────────────────────────────────

func (h *Handler) RequestAppointment(c *gin.Context) {
	var req RequestAppointmentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	patientID := c.MustGet("user_id").(uint)
	appt, err := h.svc.Request(patientID, req)
	if err != nil {
		mapSvcErr(c, err)
		return
	}
	response.Created(c, appt)
}

func (h *Handler) MyAppointments(c *gin.Context) {
	patientID := c.MustGet("user_id").(uint)
	f := ListFilters{
		Status: c.Query("status"),
		Date:   c.Query("date"),
		Mode:   c.Query("mode"),
	}
	f.Page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	f.Limit, _ = strconv.Atoi(c.DefaultQuery("limit", "20"))

	list, err := h.svc.ListForPatient(patientID, f)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, list)
}

func (h *Handler) GetAppointment(c *gin.Context) {
	id, ok := parseApptID(c)
	if !ok {
		return
	}
	callerID := c.MustGet("user_id").(uint)
	callerRole := c.MustGet("user_role").(string)
	appt, err := h.svc.GetByID(id, callerID, callerRole)
	if err != nil {
		mapSvcErr(c, err)
		return
	}
	response.OK(c, appt)
}

func (h *Handler) CancelByPatient(c *gin.Context) {
	id, ok := parseApptID(c)
	if !ok {
		return
	}
	callerID := c.MustGet("user_id").(uint)
	appt, err := h.svc.Cancel(id, callerID, roles.Patient)
	if err != nil {
		mapSvcErr(c, err)
		return
	}
	response.OK(c, appt)
}

func (h *Handler) AcceptReschedule(c *gin.Context) {
	id, ok := parseApptID(c)
	if !ok {
		return
	}
	patientID := c.MustGet("user_id").(uint)
	appt, err := h.svc.AcceptReschedule(id, patientID)
	if err != nil {
		mapSvcErr(c, err)
		return
	}
	response.OK(c, appt)
}

func (h *Handler) RejectReschedule(c *gin.Context) {
	id, ok := parseApptID(c)
	if !ok {
		return
	}
	patientID := c.MustGet("user_id").(uint)
	appt, err := h.svc.RejectReschedule(id, patientID)
	if err != nil {
		mapSvcErr(c, err)
		return
	}
	response.OK(c, appt)
}

// ── Doctor-console routes ─────────────────────────────────────────────────

func (h *Handler) ListConsoleAppointments(c *gin.Context) {
	doctorID, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	f := ListFilters{
		Status: c.Query("status"),
		Date:   c.Query("date"),
		Mode:   c.Query("mode"),
	}
	f.Page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	f.Limit, _ = strconv.Atoi(c.DefaultQuery("limit", "20"))

	list, err := h.svc.ListForDoctor(doctorID, f)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, list)
}

func (h *Handler) GetConsoleAppointment(c *gin.Context) {
	doctorID, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	id, ok := parseApptID(c)
	if !ok {
		return
	}
	appt, err := h.svc.GetByID(id, doctorID, roles.Doctor)
	if err != nil {
		mapSvcErr(c, err)
		return
	}
	// Ensure this appointment belongs to the resolved doctor.
	if appt.DoctorID != doctorID {
		response.Forbidden(c, "forbidden")
		return
	}
	response.OK(c, appt)
}

func (h *Handler) Approve(c *gin.Context) {
	doctorID, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	id, ok := parseApptID(c)
	if !ok {
		return
	}
	appt, err := h.svc.Approve(id, doctorID)
	if err != nil {
		mapSvcErr(c, err)
		return
	}
	response.OK(c, appt)
}

func (h *Handler) Reject(c *gin.Context) {
	doctorID, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	id, ok := parseApptID(c)
	if !ok {
		return
	}
	var req RejectReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	appt, err := h.svc.Reject(id, doctorID, req.Reason)
	if err != nil {
		mapSvcErr(c, err)
		return
	}
	response.OK(c, appt)
}

func (h *Handler) Reschedule(c *gin.Context) {
	doctorID, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	id, ok := parseApptID(c)
	if !ok {
		return
	}
	var req RescheduleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	appt, err := h.svc.Reschedule(id, doctorID, req)
	if err != nil {
		mapSvcErr(c, err)
		return
	}
	response.OK(c, appt)
}

func (h *Handler) Complete(c *gin.Context) {
	doctorID, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	id, ok := parseApptID(c)
	if !ok {
		return
	}
	appt, err := h.svc.Complete(id, doctorID)
	if err != nil {
		mapSvcErr(c, err)
		return
	}
	response.OK(c, appt)
}

func (h *Handler) NoShow(c *gin.Context) {
	doctorID, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	id, ok := parseApptID(c)
	if !ok {
		return
	}
	appt, err := h.svc.NoShow(id, doctorID)
	if err != nil {
		mapSvcErr(c, err)
		return
	}
	response.OK(c, appt)
}

func (h *Handler) CancelByDoctor(c *gin.Context) {
	doctorID, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	id, ok := parseApptID(c)
	if !ok {
		return
	}
	appt, err := h.svc.Cancel(id, doctorID, roles.Doctor)
	if err != nil {
		mapSvcErr(c, err)
		return
	}
	response.OK(c, appt)
}

func (h *Handler) SendReady(c *gin.Context) {
	doctorID, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	id, ok := parseApptID(c)
	if !ok {
		return
	}
	if err := h.svc.SendReady(id, doctorID); err != nil {
		mapSvcErr(c, err)
		return
	}
	response.OK(c, gin.H{"message": "notification queued"})
}
