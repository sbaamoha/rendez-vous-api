package appointments

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sba/rendez-vous-api/internal/features/clinicpatients"
	"github.com/sba/rendez-vous-api/internal/features/doctors"
	"github.com/sba/rendez-vous-api/internal/features/secretaries"
	"github.com/sba/rendez-vous-api/internal/features/users"
	"github.com/sba/rendez-vous-api/internal/shared/response"
	"github.com/sba/rendez-vous-api/internal/shared/roles"
	"github.com/sba/rendez-vous-api/internal/shared/secaudit"
)

type Handler struct {
	svc             *Service
	docRepo         *doctors.Repository
	secRepo         *secretaries.Repository
	userRepo        *users.Repository
	clinicPatientSvc *clinicpatients.Service
	secAudit        secaudit.Logger
}

func NewHandler(svc *Service, docRepo *doctors.Repository, secRepo *secretaries.Repository, userRepo *users.Repository, clinicPatientSvc *clinicpatients.Service, secAudit secaudit.Logger) *Handler {
	return &Handler{svc: svc, docRepo: docRepo, secRepo: secRepo, userRepo: userRepo, clinicPatientSvc: clinicPatientSvc, secAudit: secAudit}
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
		errors.Is(err, ErrInvalidPeriod),
		errors.Is(err, ErrInvalidTime),
		errors.Is(err, ErrTimeRequired),
		errors.Is(err, ErrTimeNotAllowed),
		errors.Is(err, ErrNotWorkingDay),
		errors.Is(err, ErrTimeOutsideShift),
		errors.Is(err, ErrSlotConflict),
		errors.Is(err, ErrCapacityReached),
		errors.Is(err, ErrAlreadyBooked),
		errors.Is(err, ErrInvalidFamilyMember),
		errors.Is(err, ErrOnVacation),
		errors.Is(err, ErrInvalidPatientTarget),
		errors.Is(err, clinicpatients.ErrNoClinic),
		errors.Is(err, clinicpatients.ErrPhoneRequired),
		errors.Is(err, clinicpatients.ErrDuplicatePhone),
		errors.Is(err, clinicpatients.ErrNotFound):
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
	h.auditIfSecretary(c, doctorID, "appointment.approved", "appointment", id, "")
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
	h.auditIfSecretary(c, doctorID, "appointment.rejected", "appointment", id, req.Reason)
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
	detail := req.Date
	if req.Time != nil && *req.Time != "" {
		detail = fmt.Sprintf("%s %s", req.Date, *req.Time)
	}
	h.auditIfSecretary(c, doctorID, "appointment.rescheduled", "appointment", id, detail)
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
	h.auditIfSecretary(c, doctorID, "appointment.completed", "appointment", id, "")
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
	h.auditIfSecretary(c, doctorID, "appointment.no_show", "appointment", id, "")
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
	h.auditIfSecretary(c, doctorID, "appointment.cancelled", "appointment", id, "")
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
	h.auditIfSecretary(c, doctorID, "appointment.send_ready", "appointment", id, "")
	response.OK(c, gin.H{"message": "notification queued"})
}

func (h *Handler) PatientRequestReschedule(c *gin.Context) {
	id, ok := parseApptID(c)
	if !ok {
		return
	}
	patientID := c.MustGet("user_id").(uint)
	var req RescheduleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	appt, err := h.svc.PatientRequestReschedule(id, patientID, req)
	if err != nil {
		mapSvcErr(c, err)
		return
	}
	response.OK(c, appt)
}

func (h *Handler) ShareConsent(c *gin.Context) {
	id, ok := parseApptID(c)
	if !ok {
		return
	}
	patientID := c.MustGet("user_id").(uint)
	appt, err := h.svc.ShareConsent(id, patientID)
	if err != nil {
		mapSvcErr(c, err)
		return
	}
	response.OK(c, appt)
}

func (h *Handler) RevokeConsent(c *gin.Context) {
	id, ok := parseApptID(c)
	if !ok {
		return
	}
	patientID := c.MustGet("user_id").(uint)
	appt, err := h.svc.RevokeConsent(id, patientID)
	if err != nil {
		mapSvcErr(c, err)
		return
	}
	response.OK(c, appt)
}

func (h *Handler) GetConsoleStats(c *gin.Context) {
	doctorID, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	stats, err := h.svc.GetStats(doctorID, c.Query("date"), c.Query("period"))
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, stats)
}

func (h *Handler) resolveClinicID(c *gin.Context) (uint, bool) {
	userID := c.MustGet("user_id").(uint)
	role := c.MustGet("user_role").(string)

	switch role {
	case roles.Doctor:
		doc, err := h.docRepo.FindByUserID(userID)
		if err != nil {
			response.InternalError(c)
			return 0, false
		}
		if doc.ClinicID == nil {
			response.BadRequest(c, clinicpatients.ErrNoClinic.Error())
			return 0, false
		}
		return *doc.ClinicID, true
	case roles.Secretary:
		sec, err := h.secRepo.FindByUserID(userID)
		if err != nil {
			response.InternalError(c)
			return 0, false
		}
		doc, err := h.docRepo.FindByID(sec.DoctorID)
		if err != nil {
			response.InternalError(c)
			return 0, false
		}
		if doc.ClinicID == nil {
			response.BadRequest(c, clinicpatients.ErrNoClinic.Error())
			return 0, false
		}
		return *doc.ClinicID, true
	default:
		response.Forbidden(c, "forbidden")
		return 0, false
	}
}

func (h *Handler) CreateManual(c *gin.Context) {
	doctorID, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	var req ManualCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	callerUserID := c.MustGet("user_id").(uint)
	appt, err := h.svc.CreateManual(doctorID, callerUserID, req)
	if err != nil {
		mapSvcErr(c, err)
		return
	}
	h.auditIfSecretary(c, doctorID, "appointment.created", "appointment", appt.ID, "manual")
	response.Created(c, appt)
}

func (h *Handler) SearchPatients(c *gin.Context) {
	name := c.Query("name")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	patients, totalRegistered, err := h.userRepo.SearchPatients(name, page, limit)
	if err != nil {
		response.InternalError(c)
		return
	}

	results := make([]PatientSearchResult, 0, len(patients))
	for _, u := range patients {
		results = append(results, PatientSearchResult{
			Source:    "registered",
			ID:        u.ID,
			FirstName: u.FirstName,
			LastName:  u.LastName,
			Email:     u.Email,
			Phone:     u.Phone,
		})
	}

	var total int64 = totalRegistered
	if h.clinicPatientSvc != nil {
		if clinicID, ok := h.resolveClinicID(c); ok {
			offline, offlineTotal, err := h.clinicPatientSvc.List(clinicID, name, page, limit)
			if err != nil {
				response.InternalError(c)
				return
			}
			for _, cp := range offline {
				results = append(results, PatientSearchResult{
					Source:    "offline",
					ID:        cp.ID,
					FirstName: cp.FirstName,
					LastName:  cp.LastName,
					Email:     cp.Email,
					Phone:     cp.Phone,
					Linked:    cp.Linked,
				})
			}
			total += offlineTotal
		}
	}

	response.Paginated(c, results, total, page, limit)
}

func (h *Handler) PublicAvailableSlots(c *gin.Context) {
	docID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || docID == 0 {
		response.BadRequest(c, "invalid doctor id")
		return
	}
	date := c.Query("date")
	if date == "" {
		response.BadRequest(c, "date query param required")
		return
	}
	resp, err := h.svc.AvailableSlots(uint(docID), date)
	if err != nil {
		mapSvcErr(c, err)
		return
	}
	response.OK(c, resp)
}

func (h *Handler) PublicDayAvailability(c *gin.Context) {
	docID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || docID == 0 {
		response.BadRequest(c, "invalid doctor id")
		return
	}
	from := c.Query("from")
	if from == "" {
		response.BadRequest(c, "from query param required (YYYY-MM-DD)")
		return
	}
	days := 7
	if d := c.Query("days"); d != "" {
		if n, err := strconv.Atoi(d); err == nil && n > 0 {
			days = n
		}
	}
	resp, err := h.svc.AvailableDays(uint(docID), from, days)
	if err != nil {
		mapSvcErr(c, err)
		return
	}
	response.OK(c, resp)
}

// auditIfSecretary logs the action only when the current caller is a secretary.
func (h *Handler) auditIfSecretary(c *gin.Context, doctorID uint, action, entityType string, entityID uint, detail string) {
	if c.MustGet("user_role").(string) == roles.Secretary {
		h.secAudit.Log(c.MustGet("user_id").(uint), doctorID, action, entityType, entityID, detail)
	}
}
