package documents

import (
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sba/rendez-vous-api/internal/features/doctors"
	"github.com/sba/rendez-vous-api/internal/features/secretaries"
	"github.com/sba/rendez-vous-api/internal/shared/response"
	"github.com/sba/rendez-vous-api/internal/shared/roles"
)

const (
	maxUploadSize = 10 << 20 // 10 MB
	uploadsDir    = "uploads/documents"
)

var allowedMimes = map[string]bool{
	"application/pdf": true,
	"image/jpeg":      true,
	"image/jpg":       true,
	"image/png":       true,
}

// ConsentChecker verifies that a doctor has consent from a patient.
// Satisfied by appointments.Repository via duck typing.
type ConsentChecker interface {
	HasConsentGrant(doctorID, patientID uint) (bool, error)
}

type Handler struct {
	svc            *Service
	appURL         string
	docRepo        *doctors.Repository
	secRepo        *secretaries.Repository
	consentChecker ConsentChecker
}

func NewHandler(svc *Service, appURL string, docRepo *doctors.Repository, secRepo *secretaries.Repository, cc ConsentChecker) *Handler {
	return &Handler{svc: svc, appURL: appURL, docRepo: docRepo, secRepo: secRepo, consentChecker: cc}
}

func (h *Handler) List(c *gin.Context) {
	patientID := c.MustGet("user_id").(uint)
	docs, err := h.svc.ListForPatient(patientID)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, toResponseList(docs, h.appURL))
}

func (h *Handler) Upload(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadSize)

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.BadRequest(c, "file is required")
		return
	}
	defer file.Close()

	if header.Size > maxUploadSize {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"success": false, "error": "file too large (max 10MB)"})
		return
	}

	buf := make([]byte, 512)
	if _, err := file.Read(buf); err != nil {
		response.InternalError(c)
		return
	}
	mime := http.DetectContentType(buf)
	if !allowedMimes[mime] {
		response.BadRequest(c, fmt.Sprintf("unsupported file type: %s", mime))
		return
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	filename := uuid.NewString() + ext
	savePath := uploadsDir + "/" + filename

	name := c.PostForm("name")
	if name == "" {
		name = header.Filename
	}

	if err := c.SaveUploadedFile(header, savePath); err != nil {
		response.InternalError(c)
		return
	}

	patientID := c.MustGet("user_id").(uint)
	doc := &MedicalDocument{
		PatientID: patientID,
		Name:      name,
		FilePath:  savePath,
		MimeType:  mime,
		SizeBytes: header.Size,
	}
	if err := h.svc.Create(doc); err != nil {
		response.InternalError(c)
		return
	}
	response.Created(c, toResponse(*doc, h.appURL))
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	patientID := c.MustGet("user_id").(uint)
	if err := h.svc.Delete(patientID, uint(id)); err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			response.NotFound(c, err.Error())
		case errors.Is(err, ErrForbidden):
			c.JSON(http.StatusForbidden, gin.H{"success": false, "error": err.Error()})
		default:
			response.InternalError(c)
		}
		return
	}
	response.OK(c, gin.H{"message": "Document deleted"})
}

func (h *Handler) ListForDoctor(c *gin.Context) {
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

	docs, err := h.svc.ListForDoctor(doctorID, patientID, h.consentChecker)
	if err != nil {
		if errors.Is(err, ErrForbidden) {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "error": "no consent granted"})
			return
		}
		response.InternalError(c)
		return
	}
	response.OK(c, toResponseList(docs, h.appURL))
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
