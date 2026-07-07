package medicalprofile

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sba/rendez-vous-api/internal/features/doctors"
	"github.com/sba/rendez-vous-api/internal/features/secretaries"
	"github.com/sba/rendez-vous-api/internal/shared/response"
	"github.com/sba/rendez-vous-api/internal/shared/roles"
)

// ConsentChecker verifies that a doctor has consent from a patient.
// Satisfied by appointments.Repository via duck typing.
type ConsentChecker interface {
	HasConsentGrant(doctorID, patientID uint) (bool, error)
}

type Handler struct {
	svc            *Service
	docRepo        *doctors.Repository
	secRepo        *secretaries.Repository
	consentChecker ConsentChecker
}

func NewHandler(svc *Service, docRepo *doctors.Repository, secRepo *secretaries.Repository, cc ConsentChecker) *Handler {
	return &Handler{svc: svc, docRepo: docRepo, secRepo: secRepo, consentChecker: cc}
}

func (h *Handler) Get(c *gin.Context) {
	patientID := c.MustGet("user_id").(uint)
	profile, err := h.svc.Get(patientID)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, profile)
}

func (h *Handler) Update(c *gin.Context) {
	var req UpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	patientID := c.MustGet("user_id").(uint)
	profile, err := h.svc.Update(patientID, req)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, profile)
}

func (h *Handler) GetForDoctor(c *gin.Context) {
	doctorID, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}

	patientID64, err := strconv.ParseUint(c.Param("patient_id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid patient_id")
		return
	}
	patientID := uint(patientID64)

	ok2, err := h.consentChecker.HasConsentGrant(doctorID, patientID)
	if err != nil {
		response.InternalError(c)
		return
	}
	if !ok2 {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "error": "no consent granted"})
		return
	}

	profile, err := h.svc.Get(patientID)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, profile)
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
	response.InternalError(c)
	return 0, false
}
