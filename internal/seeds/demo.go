package seeds

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sba/rendez-vous-api/internal/features/appointments"
	"github.com/sba/rendez-vous-api/internal/features/clinics"
	"github.com/sba/rendez-vous-api/internal/features/doctors"
	"github.com/sba/rendez-vous-api/internal/features/familymembers"
	"github.com/sba/rendez-vous-api/internal/features/followups"
	"github.com/sba/rendez-vous-api/internal/features/medicalprofile"
	"github.com/sba/rendez-vous-api/internal/features/notifications"
	"github.com/sba/rendez-vous-api/internal/features/reviews"
	"github.com/sba/rendez-vous-api/internal/features/secretaries"
	"github.com/sba/rendez-vous-api/internal/features/specialties"
	"github.com/sba/rendez-vous-api/internal/features/subscriptions"
	"github.com/sba/rendez-vous-api/internal/features/users"
	"github.com/sba/rendez-vous-api/internal/features/vacations"
	"github.com/sba/rendez-vous-api/internal/features/workinghours"
	"github.com/sba/rendez-vous-api/internal/shared/password"
	"gorm.io/gorm"
)

func SeedDemoData(db *gorm.DB) error {
	hash, err := password.Hash("password")
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	now := time.Now().Truncate(24 * time.Hour)

	// ── Users ────────────────────────────────────────────────────────────────

	adminEmail := "admin@rendezvous.dz"
	if _, err := upsertUser(db, hash, users.User{
		UUID: uuid.NewString(), FirstName: "Admin", LastName: "System",
		Email: &adminEmail, Role: "admin",
	}); err != nil {
		return fmt.Errorf("admin user: %w", err)
	}

	doctorEmail := "doctor@rendezvous.dz"
	doctorUser, err := upsertUser(db, hash, users.User{
		UUID: uuid.NewString(), FirstName: "Karim", LastName: "Benali",
		Email: &doctorEmail, Role: "doctor",
	})
	if err != nil {
		return fmt.Errorf("doctor user: %w", err)
	}

	secEmail := "secretary@rendezvous.dz"
	secUser, err := upsertUser(db, hash, users.User{
		UUID: uuid.NewString(), FirstName: "Amina", LastName: "Kaci",
		Email: &secEmail, Role: "secretary",
	})
	if err != nil {
		return fmt.Errorf("secretary user: %w", err)
	}

	patientEmail := "patient@rendezvous.dz"
	patientUser, err := upsertUser(db, hash, users.User{
		UUID: uuid.NewString(), FirstName: "Yacine", LastName: "Hamidi",
		Email: &patientEmail, Role: "patient",
	})
	if err != nil {
		return fmt.Errorf("patient user: %w", err)
	}

	patient2Email := "patient2@rendezvous.dz"
	patient2User, err := upsertUser(db, hash, users.User{
		UUID: uuid.NewString(), FirstName: "Sara", LastName: "Meziani",
		Email: &patient2Email, Role: "patient",
	})
	if err != nil {
		return fmt.Errorf("patient2 user: %w", err)
	}

	// ── Specialty (Cardiologie) ───────────────────────────────────────────────

	var cardio specialties.Specialty
	db.Where("name = ?", "Cardiologie").First(&cardio)

	// ── Wilaya (Alger) ───────────────────────────────────────────────────────

	type wilayaRow struct {
		ID   uint
		Name string
	}
	var alger wilayaRow
	db.Table("wilayas").Where("name LIKE ?", "%Alger%").First(&alger)

	// ── Clinic ───────────────────────────────────────────────────────────────

	addr := "12 Rue Didouche Mourad, Alger Centre"
	phone := "+213 21 63 00 00"
	lat, lng := 36.7372, 3.0865

	clinic := &clinics.Clinic{}
	if err := db.Where("name = ?", "Clinique Benali").First(clinic).Error; err != nil {
		c := &clinics.Clinic{
			Name:      "Clinique Benali",
			Address:   &addr,
			Phone:     &phone,
			Latitude:  &lat,
			Longitude: &lng,
		}
		if alger.ID > 0 {
			c.WilayaID = &alger.ID
		}
		if err := db.Create(c).Error; err != nil {
			return fmt.Errorf("clinic: %w", err)
		}
		clinic = c
	}

	// ── Doctor profile ───────────────────────────────────────────────────────

	price := 2500.0
	avgMin := 20
	bio := "Cardiologue avec 15 ans d'expérience. Spécialisé dans les maladies coronariennes et l'insuffisance cardiaque."

	doctor := &doctors.Doctor{}
	if err := db.Where("user_id = ?", doctorUser.ID).First(doctor).Error; err != nil {
		doctor = &doctors.Doctor{
			UserID:                        doctorUser.ID,
			ClinicID:                      &clinic.ID,
			DisplayName:                   "Dr. Karim Benali",
			Bio:                           &bio,
			AppointmentMode:               "datetime",
			ConsultationPrice:             &price,
			AveragePatientDurationMinutes: &avgMin,
			IsActive:                      true,
			IsVerified:                    true,
		}
		if cardio.ID > 0 {
			doctor.SpecialtyID = &cardio.ID
		}
		if err := db.Create(doctor).Error; err != nil {
			return fmt.Errorf("doctor profile: %w", err)
		}
	} else {
		// Ensure existing doctor is active/verified and has full data
		updates := map[string]interface{}{
			"display_name":                     "Dr. Karim Benali",
			"bio":                              bio,
			"appointment_mode":                 "datetime",
			"consultation_price":               price,
			"average_patient_duration_minutes": avgMin,
			"is_active":                        true,
			"is_verified":                      true,
			"clinic_id":                        clinic.ID,
		}
		if cardio.ID > 0 {
			updates["specialty_id"] = cardio.ID
		}
		db.Model(doctor).Updates(updates)
		db.Where("user_id = ?", doctorUser.ID).First(doctor)
	}

	// ── Secretary ────────────────────────────────────────────────────────────

	var secCount int64
	db.Model(&secretaries.Secretary{}).Where("user_id = ?", secUser.ID).Count(&secCount)
	if secCount == 0 {
		if err := db.Create(&secretaries.Secretary{
			UserID: secUser.ID, DoctorID: doctor.ID, ClinicID: &clinic.ID,
		}).Error; err != nil {
			return fmt.Errorf("secretary: %w", err)
		}
	}

	// ── Working hours (Mon–Fri 08–12 & 14–18, Sat 09–12) ────────────────────

	var whCount int64
	db.Model(&workinghours.WorkingHour{}).Where("doctor_id = ?", doctor.ID).Count(&whCount)
	if whCount == 0 {
		shifts := []workinghours.WorkingHour{
			{DoctorID: doctor.ID, DayOfWeek: 1, StartTime: "08:00", EndTime: "12:00", IsEnabled: true},
			{DoctorID: doctor.ID, DayOfWeek: 1, StartTime: "14:00", EndTime: "18:00", IsEnabled: true},
			{DoctorID: doctor.ID, DayOfWeek: 2, StartTime: "08:00", EndTime: "12:00", IsEnabled: true},
			{DoctorID: doctor.ID, DayOfWeek: 2, StartTime: "14:00", EndTime: "18:00", IsEnabled: true},
			{DoctorID: doctor.ID, DayOfWeek: 3, StartTime: "08:00", EndTime: "12:00", IsEnabled: true},
			{DoctorID: doctor.ID, DayOfWeek: 3, StartTime: "14:00", EndTime: "18:00", IsEnabled: true},
			{DoctorID: doctor.ID, DayOfWeek: 4, StartTime: "08:00", EndTime: "12:00", IsEnabled: true},
			{DoctorID: doctor.ID, DayOfWeek: 4, StartTime: "14:00", EndTime: "18:00", IsEnabled: true},
			{DoctorID: doctor.ID, DayOfWeek: 5, StartTime: "08:00", EndTime: "12:00", IsEnabled: true},
			{DoctorID: doctor.ID, DayOfWeek: 5, StartTime: "14:00", EndTime: "18:00", IsEnabled: true},
			{DoctorID: doctor.ID, DayOfWeek: 6, StartTime: "09:00", EndTime: "12:00", IsEnabled: true},
		}
		if err := db.Create(&shifts).Error; err != nil {
			return fmt.Errorf("working hours: %w", err)
		}
	}

	// ── Active subscription (Pro plan) ───────────────────────────────────────

	var subCount int64
	db.Model(&subscriptions.DoctorSubscription{}).
		Where("doctor_id = ? AND status = ?", doctor.ID, "active").Count(&subCount)
	if subCount == 0 {
		var proPlan subscriptions.SubscriptionPlan
		if db.Where("name = ?", "Pro").First(&proPlan).Error == nil {
			startDate := now.AddDate(0, -1, 0)
			endDate := now.AddDate(0, 1, 0)
			if err := db.Create(&subscriptions.DoctorSubscription{
				DoctorID:  doctor.ID,
				PlanID:    proPlan.ID,
				StartDate: startDate,
				EndDate:   endDate,
				Status:    "active",
			}).Error; err != nil {
				return fmt.Errorf("subscription: %w", err)
			}
		}
	}

	// ── Appointments ─────────────────────────────────────────────────────────
	// We check per (doctor, patient, date, time) to avoid duplicates on re-seed.

	type apptSeed struct {
		patientID uint
		date      time.Time
		timeStr   string
		status    string
		notes     *string
		reason    *string
	}

	t := func(s string) string { return s }
	_ = t

	apptSeeds := []apptSeed{
		// ── Past appointments ─────────────────────────────────────────
		{patientUser.ID, now.AddDate(0, 0, -21), "09:00", appointments.StatusCompleted, sPtr("Douleur thoracique persistante"), nil},
		{patient2User.ID, now.AddDate(0, 0, -14), "10:00", appointments.StatusCompleted, sPtr("Bilan cardiaque annuel"), nil},
		{patientUser.ID, now.AddDate(0, 0, -10), "14:00", appointments.StatusNoShow, sPtr("Suivi tension artérielle"), nil},
		{patient2User.ID, now.AddDate(0, 0, -8), "09:00", appointments.StatusRejected, sPtr("Consultation urgente"), sPtr("Créneau non disponible pour cette date")},
		{patientUser.ID, now.AddDate(0, 0, -5), "11:00", appointments.StatusCancelled, sPtr("Électrocardiogramme"), nil},
		{patient2User.ID, now.AddDate(0, 0, -3), "15:00", appointments.StatusCompleted, sPtr("Résultats analyses sanguines"), nil},
		// ── Upcoming appointments ─────────────────────────────────────
		{patient2User.ID, now.AddDate(0, 0, 1), "09:00", appointments.StatusPending, sPtr("Première consultation"), nil},
		{patientUser.ID, now.AddDate(0, 0, 2), "10:00", appointments.StatusApproved, sPtr("Suivi traitement"), nil},
		{patient2User.ID, now.AddDate(0, 0, 3), "14:00", appointments.StatusApproved, sPtr("Contrôle post-opératoire"), nil},
		{patientUser.ID, now.AddDate(0, 0, 5), "11:00", appointments.StatusRescheduled, sPtr("Consultation générale"), nil},
		{patient2User.ID, now.AddDate(0, 0, 7), "09:00", appointments.StatusPending, sPtr("Deuxième avis"), nil},
	}

	var createdAppts []*appointments.Appointment
	for _, s := range apptSeeds {
		appt := &appointments.Appointment{}
		dateStr := s.date.Format("2006-01-02")
		q := db.Where("doctor_id = ? AND patient_id = ? AND DATE(appointment_date) = ? AND appointment_time = ?",
			doctor.ID, s.patientID, dateStr, s.timeStr).First(appt)
		if q.Error != nil {
			pid := s.patientID
			appt = &appointments.Appointment{
				DoctorID:        doctor.ID,
				PatientID:       &pid,
				Mode:            "datetime",
				Status:          s.status,
				AppointmentDate: s.date,
				AppointmentTime: &s.timeStr,
				Notes:           s.notes,
				RejectionReason: s.reason,
			}
			if err := db.Create(appt).Error; err != nil {
				return fmt.Errorf("appointment (%s %s): %w", dateStr, s.timeStr, err)
			}
		}
		createdAppts = append(createdAppts, appt)
	}

	// Set reschedule data on the rescheduled appointment (index 9)
	if len(createdAppts) > 9 && createdAppts[9].Status == appointments.StatusRescheduled {
		reschedAppt := createdAppts[9]
		if reschedAppt.RescheduleDate == nil {
			reschedDate := now.AddDate(0, 0, 6)
			reschedTime := "14:00"
			db.Model(reschedAppt).Updates(map[string]interface{}{
				"reschedule_date":        reschedDate,
				"reschedule_time":        reschedTime,
				"reschedule_initiated_by": "doctor",
			})
		}
	}

	// Consent shared on the first approved appointment (index 7 - patient1, day+2)
	if len(createdAppts) > 7 && createdAppts[7].ConsentSharedAt == nil {
		consentTime := time.Now().Add(-2 * time.Hour)
		db.Model(createdAppts[7]).Update("consent_shared_at", consentTime)
	}

	// ── Reviews ───────────────────────────────────────────────────────────────

	completedAppts := []*appointments.Appointment{}
	for _, a := range createdAppts {
		if a.Status == appointments.StatusCompleted {
			completedAppts = append(completedAppts, a)
		}
	}

	reviewTexts := []string{
		"Excellent médecin, très professionnel et à l'écoute. Je recommande vivement.",
		"Très bonne consultation, diagnostic précis. Temps d'attente raisonnable.",
		"Médecin compétent, explications claires. Cabinet bien équipé.",
	}
	for i, appt := range completedAppts {
		var revCount int64
		db.Model(&reviews.Review{}).Where("appointment_id = ?", appt.ID).Count(&revCount)
		if revCount == 0 && i < len(reviewTexts) {
			comment := reviewTexts[i]
			rating := uint8(5 - i) // 5, 4, 3
			if rating < 3 {
				rating = 3
			}
			if err := db.Create(&reviews.Review{
				AppointmentID: appt.ID,
				PatientID:     *appt.PatientID,
				DoctorID:      doctor.ID,
				Rating:        rating,
				Comment:       &comment,
			}).Error; err != nil {
				return fmt.Errorf("review: %w", err)
			}
		}
	}

	// ── Follow-ups ────────────────────────────────────────────────────────────

	var fuCount int64
	db.Model(&followups.FollowUp{}).Where("doctor_id = ?", doctor.ID).Count(&fuCount)
	if fuCount == 0 {
		nextFollowUp := now.AddDate(0, 1, 0)
		note1 := "Vérifier la tension artérielle et revoir les résultats d'analyse sanguine."
		note2 := "Contrôle après ajustement du traitement antihypertenseur."
		note3 := "Bilan cardiaque à 6 mois — échographie recommandée."
		note4 := "Suivi annuel standard — patient stable."

		var apptIDForFollowUp *uint
		if len(completedAppts) > 0 {
			apptIDForFollowUp = &completedAppts[0].ID
		}

		fus := []followups.FollowUp{
			{
				DoctorID: doctor.ID, PatientID: patientUser.ID,
				AppointmentID: apptIDForFollowUp,
				Title: "Suivi post-consultation cardiologique", Note: &note1,
				Status: followups.StatusOpen, NextFollowUpDate: &nextFollowUp,
				CreatedBy: doctorUser.ID,
			},
			{
				DoctorID: doctor.ID, PatientID: patient2User.ID,
				Title: "Contrôle traitement hypertension", Note: &note2,
				Status: followups.StatusOpen, NextFollowUpDate: &nextFollowUp,
				CreatedBy: doctorUser.ID,
			},
			{
				DoctorID: doctor.ID, PatientID: patientUser.ID,
				Title: "Bilan à 6 mois", Note: &note3,
				Status: followups.StatusCompleted,
				CreatedBy: doctorUser.ID,
			},
			{
				DoctorID: doctor.ID, PatientID: patient2User.ID,
				Title: "Suivi annuel", Note: &note4,
				Status: followups.StatusCancelled,
				CreatedBy: doctorUser.ID,
			},
		}
		if err := db.Create(&fus).Error; err != nil {
			return fmt.Errorf("follow-ups: %w", err)
		}
	}

	// ── Medical profiles ──────────────────────────────────────────────────────

	var mpCount int64
	db.Model(&medicalprofile.MedicalProfile{}).Where("patient_id = ?", patientUser.ID).Count(&mpCount)
	if mpCount == 0 {
		bt := "A+"
		allergies := "Pénicilline, aspirine"
		chronic := "Hypertension artérielle (depuis 2019)"
		meds := "Amlodipine 5mg (matin), Ramipril 10mg (soir)"
		ecName := "Fatima Hamidi"
		ecPhone := "+213 555 100 200"
		if err := db.Create(&medicalprofile.MedicalProfile{
			PatientID:             patientUser.ID,
			BloodType:             &bt,
			Allergies:             &allergies,
			ChronicConditions:     &chronic,
			CurrentMedications:    &meds,
			EmergencyContactName:  &ecName,
			EmergencyContactPhone: &ecPhone,
		}).Error; err != nil {
			return fmt.Errorf("medical profile patient1: %w", err)
		}
	}

	var mp2Count int64
	db.Model(&medicalprofile.MedicalProfile{}).Where("patient_id = ?", patient2User.ID).Count(&mp2Count)
	if mp2Count == 0 {
		bt := "O+"
		chronic := "Diabète type 2 (depuis 2021)"
		meds := "Metformine 850mg (matin et soir)"
		if err := db.Create(&medicalprofile.MedicalProfile{
			PatientID:         patient2User.ID,
			BloodType:         &bt,
			ChronicConditions: &chronic,
			CurrentMedications: &meds,
		}).Error; err != nil {
			return fmt.Errorf("medical profile patient2: %w", err)
		}
	}

	// ── Family members ────────────────────────────────────────────────────────

	var fmCount int64
	db.Model(&familymembers.FamilyMember{}).Where("patient_id = ?", patientUser.ID).Count(&fmCount)
	if fmCount == 0 {
		dob1 := "2015-04-12"
		dob2 := "1972-08-25"
		g1 := "female"
		g2 := "female"
		note1 := "Allergie aux noix"
		members := []familymembers.FamilyMember{
			{PatientID: patientUser.ID, FullName: "Nour Hamidi", Relation: "child", DateOfBirth: &dob1, Gender: &g1, Notes: &note1},
			{PatientID: patientUser.ID, FullName: "Fatima Hamidi", Relation: "spouse", DateOfBirth: &dob2, Gender: &g2},
		}
		if err := db.Create(&members).Error; err != nil {
			return fmt.Errorf("family members: %w", err)
		}
	}

	// ── Past vacation ─────────────────────────────────────────────────────────

	var vacCount int64
	db.Model(&vacations.Vacation{}).Where("doctor_id = ?", doctor.ID).Count(&vacCount)
	if vacCount == 0 {
		reason := "Congé annuel"
		if err := db.Create(&vacations.Vacation{
			DoctorID:  doctor.ID,
			StartDate: now.AddDate(0, -2, 0),
			EndDate:   now.AddDate(0, -2, 7),
			Reason:    &reason,
			Status:    vacations.StatusActive,
		}).Error; err != nil {
			return fmt.Errorf("vacation: %w", err)
		}
	}

	// ── Notifications ─────────────────────────────────────────────────────────

	var notifCount int64
	db.Model(&notifications.Notification{}).Where("user_id = ?", patientUser.ID).Count(&notifCount)
	if notifCount == 0 {
		notifs := []notifications.Notification{
			{
				UserID: patientUser.ID,
				Type:   "appointment_approved",
				Title:  "Rendez-vous confirmé",
				Body:   "Votre rendez-vous du " + now.AddDate(0, 0, 2).Format("02/01/2006") + " à 10:00 a été confirmé.",
			},
			{
				UserID: patientUser.ID,
				Type:   "appointment_reminder",
				Title:  "Rappel de rendez-vous",
				Body:   "Votre rendez-vous avec Dr. Karim Benali est dans 24 heures.",
			},
			{
				UserID: patientUser.ID,
				Type:   "appointment_rescheduled",
				Title:  "Rendez-vous reprogrammé",
				Body:   "Dr. Benali a proposé un nouveau créneau pour votre rendez-vous.",
			},
		}
		if err := db.Create(&notifs).Error; err != nil {
			return fmt.Errorf("notifications: %w", err)
		}
	}

	var notif2Count int64
	db.Model(&notifications.Notification{}).Where("user_id = ?", patient2User.ID).Count(&notif2Count)
	if notif2Count == 0 {
		notif := notifications.Notification{
			UserID: patient2User.ID,
			Type:   "appointment_approved",
			Title:  "Rendez-vous confirmé",
			Body:   "Votre rendez-vous du " + now.AddDate(0, 0, 3).Format("02/01/2006") + " à 14:00 a été confirmé.",
		}
		if err := db.Create(&notif).Error; err != nil {
			return fmt.Errorf("notification patient2: %w", err)
		}
	}

	return nil
}

func sPtr(s string) *string { return &s }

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
