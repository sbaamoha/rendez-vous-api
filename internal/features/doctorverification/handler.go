package doctorverification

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
	"github.com/sba/rendez-vous-api/internal/features/doctors"
	"github.com/sba/rendez-vous-api/internal/features/secretaries"
	"github.com/sba/rendez-vous-api/internal/shared/response"
	"github.com/sba/rendez-vous-api/internal/shared/roles"
)

const (
	maxUploadSize = 10 << 20 // 10 MB
	uploadsDir    = "uploads/verification-docs"
)

var allowedMimes = map[string]bool{
	"application/pdf": true,
	"image/jpeg":      true,
	"image/png":       true,
}

type Handler struct {
	svc     *Service
	docRepo *doctors.Repository
	secRepo *secretaries.Repository
}

func NewHandler(svc *Service, docRepo *doctors.Repository, secRepo *secretaries.Repository) *Handler {
	return &Handler{svc: svc, docRepo: docRepo, secRepo: secRepo}
}

func (h *Handler) List(c *gin.Context) {
	doctorID, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	docs, err := h.svc.List(doctorID)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, docs)
}

func (h *Handler) Upload(c *gin.Context) {
	doctorID, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}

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

	docType := c.PostForm("doc_type")
	if docType == "" {
		response.BadRequest(c, "doc_type is required")
		return
	}

	name := c.PostForm("name")
	if name == "" {
		name = header.Filename
	}

	if err := os.MkdirAll(uploadsDir, 0755); err != nil {
		response.InternalError(c)
		return
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	filename := uuid.NewString() + ext
	savePath := uploadsDir + "/" + filename

	if err := c.SaveUploadedFile(header, savePath); err != nil {
		response.InternalError(c)
		return
	}

	doc, err := h.svc.Upload(doctorID, name, docType, savePath, mime, header.Size)
	if err != nil {
		response.InternalError(c)
		return
	}
	response.Created(c, doc)
}

func (h *Handler) Delete(c *gin.Context) {
	doctorID, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}

	if err := h.svc.Delete(doctorID, uint(id)); err != nil {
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
	c.Status(http.StatusNoContent)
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
