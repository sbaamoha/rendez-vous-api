package followups

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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
	appURL   string
}

func NewHandler(svc *Service, docRepo *doctors.Repository, secRepo *secretaries.Repository, secAudit secaudit.Logger, appURL string) *Handler {
	return &Handler{svc: svc, docRepo: docRepo, secRepo: secRepo, secAudit: secAudit, appURL: appURL}
}

func (h *Handler) resolveDoctorID(c *gin.Context) (doctorID uint, callerUserID uint, ok bool) {
	userID := c.MustGet("user_id").(uint)
	role := c.MustGet("user_role").(string)
	switch role {
	case roles.Doctor:
		doc, err := h.docRepo.FindByUserID(userID)
		if err != nil {
			response.InternalError(c)
			return 0, 0, false
		}
		return doc.ID, userID, true
	case roles.Secretary:
		sec, err := h.secRepo.FindByUserID(userID)
		if err != nil {
			response.InternalError(c)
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
		response.InternalError(c)
	}
}

func (h *Handler) List(c *gin.Context) {
	doctorID, _, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	dueDate := c.Query("due_date")
	if dueDate == "" {
		dueDate = c.Query("date")
	}
	filters := ListFilters{
		Status:  c.Query("status"),
		DueDate: dueDate,
	}
	items, total, err := h.svc.List(doctorID, filters, page, limit)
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
	h.auditIfSecretary(c, doctorID, "followup.created", "followup", f.ID, f.Title)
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
	h.auditIfSecretary(c, doctorID, "followup.updated", "followup", id, "")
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
	h.auditIfSecretary(c, doctorID, "followup.reserved", "followup", id, req.Date)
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
	h.auditIfSecretary(c, doctorID, "followup.completed", "followup", id, "")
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
	h.auditIfSecretary(c, doctorID, "followup.cancelled", "followup", id, "")
	response.OK(c, f)
}

func (h *Handler) auditIfSecretary(c *gin.Context, doctorID uint, action, entityType string, entityID uint, detail string) {
	if c.MustGet("user_role").(string) == roles.Secretary {
		h.secAudit.Log(c.MustGet("user_id").(uint), doctorID, action, entityType, entityID, detail)
	}
}

// ── Follow-up file handlers ────────────────────────────────────────────────

func (h *Handler) ListFiles(c *gin.Context) {
	doctorID, _, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	id, ok := parseFollowUpID(c)
	if !ok {
		return
	}
	// Verify follow-up belongs to this doctor
	if _, err := h.svc.Get(id, doctorID); err != nil {
		mapErr(c, err)
		return
	}
	files, err := h.svc.GetFiles(id)
	if err != nil {
		response.InternalError(c)
		return
	}
	for i := range files {
		files[i].FileURL = fmt.Sprintf("%s/%s", h.appURL, files[i].FilePath)
	}
	response.OK(c, files)
}

func (h *Handler) UploadFile(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 20<<20)

	doctorID, _, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	id, ok := parseFollowUpID(c)
	if !ok {
		return
	}
	// Verify follow-up belongs to this doctor
	if _, err := h.svc.Get(id, doctorID); err != nil {
		mapErr(c, err)
		return
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.BadRequest(c, "file is required")
		return
	}
	defer file.Close()

	buf := make([]byte, 512)
	n, _ := file.Read(buf)
	mime := http.DetectContentType(buf[:n])

	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".bin"
	}

	_ = os.MkdirAll("uploads/followup-files", 0755)
	saveName := uuid.NewString() + ext
	savePath := "uploads/followup-files/" + saveName

	if err := c.SaveUploadedFile(header, savePath); err != nil {
		response.InternalError(c)
		return
	}

	fuf := &FollowUpFile{
		FollowUpID: id,
		Name:       header.Filename,
		FilePath:   savePath,
		MimeType:   mime,
		SizeBytes:  header.Size,
	}
	if err := h.svc.StoreFile(fuf); err != nil {
		_ = os.Remove(savePath)
		response.InternalError(c)
		return
	}
	fuf.FileURL = fmt.Sprintf("%s/%s", h.appURL, savePath)
	response.Created(c, fuf)
}

func (h *Handler) DeleteFile(c *gin.Context) {
	doctorID, _, ok := h.resolveDoctorID(c)
	if !ok {
		return
	}
	id, ok := parseFollowUpID(c)
	if !ok {
		return
	}
	fileIDStr := c.Param("file_id")
	fileID, err := strconv.ParseUint(fileIDStr, 10, 64)
	if err != nil || fileID == 0 {
		response.BadRequest(c, "invalid file id")
		return
	}

	// Verify follow-up belongs to this doctor
	if _, err := h.svc.Get(id, doctorID); err != nil {
		mapErr(c, err)
		return
	}

	deleted, err := h.svc.DeleteFile(uint(fileID))
	if err != nil {
		response.NotFound(c, "file not found")
		return
	}
	_ = os.Remove(deleted.FilePath)
	response.OK(c, gin.H{"message": "file deleted"})
}
