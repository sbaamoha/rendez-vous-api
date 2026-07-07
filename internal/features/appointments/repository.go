package appointments

import (
	"time"

	"gorm.io/gorm"
)


// AppointmentStore is the interface used by the Service (enables mock injection in tests).
type AppointmentStore interface {
	Create(a *Appointment) error
	FindByID(id uint) (*Appointment, error)
	Save(a *Appointment) error
	CountActiveForDate(doctorID uint, date string) (int64, error)
	ExistsConflict(doctorID uint, date, timeStr string) (bool, error)
	PatientAlreadyBooked(patientID, doctorID uint, date string, familyMemberID *uint) (bool, error)
	CreateEvent(e *NotificationEvent) error
	FindByIDWithDetails(id uint) (*appointmentRow, error)
	FindByPatientID(patientID uint, f ListFilters) ([]appointmentRow, error)
	FindByDoctorID(doctorID uint, f ListFilters) ([]appointmentRow, error)
	FindBookedTimesForDate(doctorID uint, date string) ([]string, error)
	StatsForDoctor(doctorID uint, ref time.Time, period string) (*StatsRow, error)
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// ── Write ops ─────────────────────────────────────────────────────────────

func (r *Repository) Create(a *Appointment) error  { return r.db.Create(a).Error }
func (r *Repository) Save(a *Appointment) error    { return r.db.Save(a).Error }
func (r *Repository) CreateEvent(e *NotificationEvent) error { return r.db.Create(e).Error }

func (r *Repository) FindByID(id uint) (*Appointment, error) {
	var a Appointment
	if err := r.db.First(&a, id).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

// ── Validation queries ─────────────────────────────────────────────────────

func (r *Repository) CountActiveForDate(doctorID uint, date string) (int64, error) {
	var count int64
	err := r.db.Model(&Appointment{}).
		Where("doctor_id = ? AND DATE(appointment_date) = ? AND status IN ?",
			doctorID, date, ActiveStatuses).
		Count(&count).Error
	return count, err
}

func (r *Repository) ExistsConflict(doctorID uint, date, timeStr string) (bool, error) {
	var count int64
	err := r.db.Model(&Appointment{}).
		Where("doctor_id = ? AND DATE(appointment_date) = ? AND appointment_time = ? AND status IN ?",
			doctorID, date, timeStr, ActiveStatuses).
		Count(&count).Error
	return count > 0, err
}

func (r *Repository) PatientAlreadyBooked(patientID, doctorID uint, date string, familyMemberID *uint) (bool, error) {
	q := r.db.Model(&Appointment{}).
		Where("patient_id = ? AND doctor_id = ? AND DATE(appointment_date) = ? AND status IN ?",
			patientID, doctorID, date, ActiveStatuses)
	if familyMemberID == nil {
		q = q.Where("family_member_id IS NULL")
	} else {
		q = q.Where("family_member_id = ?", *familyMemberID)
	}
	var count int64
	err := q.Count(&count).Error
	return count > 0, err
}

// ── List queries (joined) ──────────────────────────────────────────────────

// appointmentRow is the flat projection returned by joined queries.
type appointmentRow struct {
	ID                    uint       `gorm:"column:id"`
	DoctorID              uint       `gorm:"column:doctor_id"`
	PatientID             *uint      `gorm:"column:patient_id"`
	ClinicPatientID       *uint      `gorm:"column:clinic_patient_id"`
	Mode                  string     `gorm:"column:mode"`
	Status                string     `gorm:"column:status"`
	AppointmentDate       time.Time  `gorm:"column:appointment_date"`
	AppointmentTime       *string    `gorm:"column:appointment_time"`
	QueueNumber           *int       `gorm:"column:queue_number"`
	EstimatedArrivalTime  *string    `gorm:"column:estimated_arrival_time"`
	Notes                 *string    `gorm:"column:notes"`
	RejectionReason       *string    `gorm:"column:rejection_reason"`
	RescheduleDate        *time.Time `gorm:"column:reschedule_date"`
	RescheduleTime        *string    `gorm:"column:reschedule_time"`
	RescheduleInitiatedBy *string    `gorm:"column:reschedule_initiated_by"`
	ConsentSharedAt       *time.Time `gorm:"column:consent_shared_at"`
	CreatedAt             time.Time  `gorm:"column:created_at"`
	UpdatedAt             time.Time  `gorm:"column:updated_at"`
	PatientFirstName      string     `gorm:"column:patient_first_name"`
	PatientLastName       string     `gorm:"column:patient_last_name"`
	PatientPhone          *string    `gorm:"column:patient_phone"`
	PatientEmail          *string    `gorm:"column:patient_email"`
	DoctorDisplayName     string     `gorm:"column:doctor_display_name"`
	DoctorFirstName       string     `gorm:"column:doctor_first_name"`
	DoctorLastName        string     `gorm:"column:doctor_last_name"`
	DoctorAvatarURL       *string    `gorm:"column:doctor_avatar_url"`
	FamilyMemberID        *uint      `gorm:"column:family_member_id"`
	FamilyMemberName      *string    `gorm:"column:family_member_name"`
	FamilyMemberRelation  *string    `gorm:"column:family_member_relation"`
}

const joinedApptSelect = `
    a.id, a.doctor_id, a.patient_id, a.clinic_patient_id, a.family_member_id, a.mode, a.status,
    a.appointment_date, a.appointment_time, a.queue_number,
    a.estimated_arrival_time, a.notes, a.rejection_reason,
    a.reschedule_date, a.reschedule_time,
    a.reschedule_initiated_by, a.consent_shared_at,
    a.created_at, a.updated_at,
    COALESCE(pu.first_name, cp.first_name) AS patient_first_name,
    COALESCE(pu.last_name, cp.last_name)   AS patient_last_name,
    COALESCE(pu.phone, cp.phone)           AS patient_phone,
    COALESCE(pu.email, cp.email)           AS patient_email,
    d.display_name AS doctor_display_name,
    du.first_name  AS doctor_first_name, du.last_name AS doctor_last_name,
    du.avatar_url  AS doctor_avatar_url,
    fm.full_name   AS family_member_name, fm.relation AS family_member_relation
`

func (r *Repository) joinedBase() *gorm.DB {
	return r.db.Table("appointments a").
		Select(joinedApptSelect).
		Joins("LEFT JOIN users pu ON pu.id = a.patient_id AND pu.deleted_at IS NULL").
		Joins("LEFT JOIN clinic_patients cp ON cp.id = a.clinic_patient_id AND cp.deleted_at IS NULL").
		Joins("JOIN doctors d  ON d.id  = a.doctor_id  AND d.deleted_at  IS NULL").
		Joins("JOIN users du ON du.id = d.user_id  AND du.deleted_at IS NULL").
		Joins("LEFT JOIN family_members fm ON fm.id = a.family_member_id AND fm.deleted_at IS NULL").
		Where("a.deleted_at IS NULL")
}

func (r *Repository) FindByIDWithDetails(id uint) (*appointmentRow, error) {
	var row appointmentRow
	err := r.joinedBase().Where("a.id = ?", id).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

func (r *Repository) FindByPatientID(patientID uint, f ListFilters) ([]appointmentRow, error) {
	q := r.joinedBase().Where("a.patient_id = ?", patientID)
	q = applyFilters(q, f)
	var rows []appointmentRow
	err := q.Order("a.appointment_date DESC, a.created_at DESC").Scan(&rows).Error
	return rows, err
}

func (r *Repository) FindByDoctorID(doctorID uint, f ListFilters) ([]appointmentRow, error) {
	q := r.joinedBase().Where("a.doctor_id = ?", doctorID)
	q = applyFilters(q, f)
	var rows []appointmentRow
	err := q.Order("a.appointment_date ASC, a.appointment_time ASC, a.queue_number ASC").Scan(&rows).Error
	return rows, err
}

// FindByIDForReview returns the fields needed by the reviews service to validate the appointment.
func (r *Repository) FindByIDForReview(id uint) (patientID uint, doctorID uint, status string, err error) {
	a, err := r.FindByID(id)
	if err != nil {
		return 0, 0, "", err
	}
	if a.PatientID == nil {
		return 0, a.DoctorID, a.Status, gorm.ErrRecordNotFound
	}
	return *a.PatientID, a.DoctorID, a.Status, nil
}

// FindActiveInRange returns minimal appointment data for the vacation impact check.
func (r *Repository) FindActiveInRange(doctorID uint, startDate, endDate string) ([]VacationApptRow, error) {
	type row struct {
		ID              uint
		PatientID       *uint
		ClinicPatientID *uint
		Date            string
		Status          string
	}
	var rows []row
	err := r.db.Model(&Appointment{}).
		Select("id, patient_id, clinic_patient_id, DATE_FORMAT(appointment_date, '%Y-%m-%d') AS date, status").
		Where("doctor_id = ? AND DATE(appointment_date) >= ? AND DATE(appointment_date) <= ? AND status IN ?",
			doctorID, startDate, endDate, ActiveStatuses).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]VacationApptRow, len(rows))
	for i, r := range rows {
		out[i] = VacationApptRow{ID: r.ID, PatientID: r.PatientID, ClinicPatientID: r.ClinicPatientID, Date: r.Date, Status: r.Status}
	}
	return out, nil
}

// CancelInRange cancels all active appointments in the date range and returns affected patient IDs.
func (r *Repository) CancelInRange(doctorID uint, startDate, endDate, reason string) ([]uint, error) {
	type row struct {
		ID        uint
		PatientID *uint
	}
	var rows []row
	if err := r.db.Model(&Appointment{}).
		Select("id, patient_id").
		Where("doctor_id = ? AND DATE(appointment_date) >= ? AND DATE(appointment_date) <= ? AND status IN ?",
			doctorID, startDate, endDate, ActiveStatuses).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	ids := make([]uint, len(rows))
	patientIDs := make([]uint, 0, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
		if row.PatientID != nil {
			patientIDs = append(patientIDs, *row.PatientID)
		}
	}
	if err := r.db.Model(&Appointment{}).
		Where("id IN ?", ids).
		Updates(map[string]interface{}{
			"status":           StatusCancelled,
			"rejection_reason": reason,
		}).Error; err != nil {
		return nil, err
	}
	return patientIDs, nil
}

func (r *Repository) FindBookedTimesForDate(doctorID uint, date string) ([]string, error) {
	type row struct {
		AppointmentTime string `gorm:"column:appointment_time"`
	}
	var rows []row
	err := r.db.Model(&Appointment{}).
		Select("appointment_time").
		Where("doctor_id = ? AND DATE(appointment_date) = ? AND status IN ? AND appointment_time IS NOT NULL",
			doctorID, date, ActiveStatuses).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]string, len(rows))
	for i, row := range rows {
		out[i] = row.AppointmentTime
	}
	return out, nil
}

func (r *Repository) StatsForDoctor(doctorID uint, ref time.Time, period string) (*StatsRow, error) {
	day := ref.Format("2006-01-02")
	weekday := int(ref.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	weekStart := ref.AddDate(0, 0, -(weekday - 1)).Format("2006-01-02")
	weekEnd := ref.AddDate(0, 0, 7-weekday).Format("2006-01-02")

	var stats StatsRow
	if period == "week" {
		err := r.db.Raw(`
			SELECT
				COALESCE(SUM(CASE WHEN DATE(appointment_date) >= ? AND DATE(appointment_date) <= ? AND status IN ('pending','approved','rescheduled') THEN 1 ELSE 0 END),0) AS today_total,
				COALESCE(SUM(CASE WHEN DATE(appointment_date) >= ? AND DATE(appointment_date) <= ? AND status = 'pending' THEN 1 ELSE 0 END),0) AS today_pending,
				COALESCE(SUM(CASE WHEN DATE(appointment_date) >= ? AND DATE(appointment_date) <= ? AND status = 'approved' THEN 1 ELSE 0 END),0) AS today_approved,
				COALESCE(SUM(CASE WHEN DATE(appointment_date) >= ? AND DATE(appointment_date) <= ? AND status IN ('pending','approved','rescheduled') THEN 1 ELSE 0 END),0) AS this_week_total,
				COALESCE(SUM(CASE WHEN status = 'completed' THEN 1 ELSE 0 END),0) AS total_completed
			FROM appointments
			WHERE doctor_id = ? AND deleted_at IS NULL
		`, weekStart, weekEnd, weekStart, weekEnd, weekStart, weekEnd, weekStart, weekEnd, doctorID).Scan(&stats).Error
		return &stats, err
	}

	err := r.db.Raw(`
		SELECT
			COALESCE(SUM(CASE WHEN DATE(appointment_date) = ? AND status IN ('pending','approved','rescheduled') THEN 1 ELSE 0 END),0) AS today_total,
			COALESCE(SUM(CASE WHEN DATE(appointment_date) = ? AND status = 'pending' THEN 1 ELSE 0 END),0) AS today_pending,
			COALESCE(SUM(CASE WHEN DATE(appointment_date) = ? AND status = 'approved' THEN 1 ELSE 0 END),0) AS today_approved,
			COALESCE(SUM(CASE WHEN DATE(appointment_date) >= ? AND DATE(appointment_date) <= ? AND status IN ('pending','approved','rescheduled') THEN 1 ELSE 0 END),0) AS this_week_total,
			COALESCE(SUM(CASE WHEN status = 'completed' THEN 1 ELSE 0 END),0) AS total_completed
		FROM appointments
		WHERE doctor_id = ? AND deleted_at IS NULL
	`, day, day, day, weekStart, weekEnd, doctorID).Scan(&stats).Error
	return &stats, err
}

// HasConsentGrant returns true if the patient has shared consent with the doctor
// on at least one appointment (consent_shared_at IS NOT NULL).
func (r *Repository) HasConsentGrant(doctorID, patientID uint) (bool, error) {
	var count int64
	err := r.db.Model(&Appointment{}).
		Where("doctor_id = ? AND patient_id = ? AND consent_shared_at IS NOT NULL AND deleted_at IS NULL",
			doctorID, patientID).
		Count(&count).Error
	return count > 0, err
}

// FindApprovedForReminderCheck returns approved appointments starting within the next 50 hours.
// Used exclusively by the reminder scheduler — not part of AppointmentStore interface.
func (r *Repository) FindApprovedForReminderCheck() ([]Appointment, error) {
	var appts []Appointment
	cutoff := time.Now().Add(50 * time.Hour)
	err := r.db.
		Where("status = ? AND patient_id IS NOT NULL AND appointment_date <= ? AND deleted_at IS NULL", StatusApproved, cutoff).
		Find(&appts).Error
	return appts, err
}

// MarkReminderSent stamps the given reminder column with the current time.
// col must be one of: reminder_48h_sent_at, reminder_24h_sent_at, reminder_3h_sent_at.
func (r *Repository) MarkReminderSent(id uint, col string) error {
	return r.db.Model(&Appointment{}).Where("id = ?", id).Update(col, time.Now()).Error
}

func applyFilters(q *gorm.DB, f ListFilters) *gorm.DB {
	if f.Status != "" {
		q = q.Where("a.status = ?", f.Status)
	}
	if f.Date != "" {
		q = q.Where("DATE(a.appointment_date) = ?", f.Date)
	}
	if f.Mode != "" {
		q = q.Where("a.mode = ?", f.Mode)
	}
	page, limit := f.Page, f.Limit
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return q.Offset((page - 1) * limit).Limit(limit)
}
