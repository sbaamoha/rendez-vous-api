package seeds

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sba/rendez-vous-api/internal/features/appointments"
	"github.com/sba/rendez-vous-api/internal/features/clinics"
	"github.com/sba/rendez-vous-api/internal/features/doctors"
	"github.com/sba/rendez-vous-api/internal/features/followups"
	"github.com/sba/rendez-vous-api/internal/features/reviews"
	"github.com/sba/rendez-vous-api/internal/features/secretaries"
	"github.com/sba/rendez-vous-api/internal/features/users"
	"github.com/sba/rendez-vous-api/internal/shared/password"
	"gorm.io/gorm"
)

func SeedDemoData(db *gorm.DB) error {
	hash, err := password.Hash("password")
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	// ── Users ────────────────────────────────────────────────────────────────
	adminEmail := "admin@rendezvous.dz"
	adminUser, err := upsertUser(db, hash, users.User{
		UUID:      uuid.NewString(),
		FirstName: "Admin",
		LastName:  "System",
		Email:     &adminEmail,
		Role:      "admin",
	})
	if err != nil {
		return fmt.Errorf("admin user: %w", err)
	}
	_ = adminUser

	doctorEmail := "doctor@rendezvous.dz"
	doctorUser, err := upsertUser(db, hash, users.User{
		UUID:      uuid.NewString(),
		FirstName: "Karim",
		LastName:  "Benali",
		Email:     &doctorEmail,
		Role:      "doctor",
	})
	if err != nil {
		return fmt.Errorf("doctor user: %w", err)
	}

	secEmail := "secretary@rendezvous.dz"
	secUser, err := upsertUser(db, hash, users.User{
		UUID:      uuid.NewString(),
		FirstName: "Amina",
		LastName:  "Kaci",
		Email:     &secEmail,
		Role:      "secretary",
	})
	if err != nil {
		return fmt.Errorf("secretary user: %w", err)
	}

	patientEmail := "patient@rendezvous.dz"
	patientUser, err := upsertUser(db, hash, users.User{
		UUID:      uuid.NewString(),
		FirstName: "Yacine",
		LastName:  "Hamidi",
		Email:     &patientEmail,
		Role:      "patient",
	})
	if err != nil {
		return fmt.Errorf("patient user: %w", err)
	}

	// ── Clinic ───────────────────────────────────────────────────────────────
	addr := "12 Rue Didouche Mourad, Alger"
	phone := "+213 21 000 000"
	clinic := &clinics.Clinic{}
	if err := db.Where("name = ?", "Clinique Benali").First(clinic).Error; err != nil {
		if err := db.Create(&clinics.Clinic{
			Name:    "Clinique Benali",
			Address: &addr,
			Phone:   &phone,
		}).Error; err != nil {
			return fmt.Errorf("clinic: %w", err)
		}
		db.Where("name = ?", "Clinique Benali").First(clinic)
	}

	// ── Doctor profile ───────────────────────────────────────────────────────
	doctor := &doctors.Doctor{}
	if err := db.Where("user_id = ?", doctorUser.ID).First(doctor).Error; err != nil {
		price := 2000.0
		avgMin := 15
		if err := db.Create(&doctors.Doctor{
			UserID:                        doctorUser.ID,
			ClinicID:                      &clinic.ID,
			DisplayName:                   "Dr. Karim Benali",
			AppointmentMode:               "datetime",
			ConsultationPrice:             &price,
			AveragePatientDurationMinutes: &avgMin,
			IsActive:                      true,
			IsVerified:                    true,
		}).Error; err != nil {
			return fmt.Errorf("doctor profile: %w", err)
		}
		db.Where("user_id = ?", doctorUser.ID).First(doctor)
	}

	// ── Secretary ────────────────────────────────────────────────────────────
	var secCount int64
	db.Model(&secretaries.Secretary{}).Where("user_id = ?", secUser.ID).Count(&secCount)
	if secCount == 0 {
		if err := db.Create(&secretaries.Secretary{
			UserID:   secUser.ID,
			DoctorID: doctor.ID,
			ClinicID: &clinic.ID,
		}).Error; err != nil {
			return fmt.Errorf("secretary: %w", err)
		}
	}

	// ── Appointments ─────────────────────────────────────────────────────────
	apptDate := time.Now().AddDate(0, 0, -7).Truncate(24 * time.Hour)
	apptTime := "10:00"

	appt := &appointments.Appointment{}
	if err := db.Where("doctor_id = ? AND patient_id = ? AND status = ?", doctor.ID, patientUser.ID, appointments.StatusCompleted).First(appt).Error; err != nil {
		if err := db.Create(&appointments.Appointment{
			DoctorID:        doctor.ID,
			PatientID:       patientUser.ID,
			Mode:            "datetime",
			Status:          appointments.StatusCompleted,
			AppointmentDate: apptDate,
			AppointmentTime: &apptTime,
		}).Error; err != nil {
			return fmt.Errorf("appointment: %w", err)
		}
		db.Where("doctor_id = ? AND patient_id = ? AND status = ?", doctor.ID, patientUser.ID, appointments.StatusCompleted).First(appt)
	}

	pendingDate := time.Now().AddDate(0, 0, 3).Truncate(24 * time.Hour)
	pendingTime := "14:00"
	var pendCount int64
	db.Model(&appointments.Appointment{}).Where("doctor_id = ? AND patient_id = ? AND status = ?", doctor.ID, patientUser.ID, appointments.StatusPending).Count(&pendCount)
	if pendCount == 0 {
		db.Create(&appointments.Appointment{
			DoctorID:        doctor.ID,
			PatientID:       patientUser.ID,
			Mode:            "datetime",
			Status:          appointments.StatusPending,
			AppointmentDate: pendingDate,
			AppointmentTime: &pendingTime,
		})
	}

	// ── Review ───────────────────────────────────────────────────────────────
	var revCount int64
	db.Model(&reviews.Review{}).Where("appointment_id = ?", appt.ID).Count(&revCount)
	if revCount == 0 && appt.ID != 0 {
		comment := "Très bon médecin, consultation rapide et professionnelle."
		if err := db.Create(&reviews.Review{
			AppointmentID: appt.ID,
			PatientID:     patientUser.ID,
			DoctorID:      doctor.ID,
			Rating:        5,
			Comment:       &comment,
		}).Error; err != nil {
			return fmt.Errorf("review: %w", err)
		}
	}

	// ── Follow-up ────────────────────────────────────────────────────────────
	var fuCount int64
	db.Model(&followups.FollowUp{}).Where("doctor_id = ? AND patient_id = ?", doctor.ID, patientUser.ID).Count(&fuCount)
	if fuCount == 0 {
		nextDate := time.Now().AddDate(0, 1, 0)
		note := "Vérifier la tension artérielle et les résultats d'analyse."
		if err := db.Create(&followups.FollowUp{
			DoctorID:         doctor.ID,
			PatientID:        patientUser.ID,
			AppointmentID:    &appt.ID,
			Title:            "Suivi post-consultation",
			Note:             &note,
			Status:           followups.StatusOpen,
			NextFollowUpDate: &nextDate,
			CreatedBy:        doctorUser.ID,
		}).Error; err != nil {
			return fmt.Errorf("follow-up: %w", err)
		}
	}

	return nil
}

func upsertUser(db *gorm.DB, hash string, u users.User) (*users.User, error) {
	existing := &users.User{}
	if err := db.Where("email = ?", u.Email).First(existing).Error; err == nil {
		return existing, nil
	}
	u.PasswordHash = hash
	if err := db.Create(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}
