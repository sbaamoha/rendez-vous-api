package main

import (
	"context"
	"log"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/sba/rendez-vous-api/internal/config"
	"github.com/sba/rendez-vous-api/internal/database"
	"github.com/sba/rendez-vous-api/internal/features/analytics"
	"github.com/sba/rendez-vous-api/internal/features/appointments"
	"github.com/sba/rendez-vous-api/internal/features/auth"
	"github.com/sba/rendez-vous-api/internal/features/chronicdiseases"
	"github.com/sba/rendez-vous-api/internal/features/clinicpatients"
	"github.com/sba/rendez-vous-api/internal/features/clinics"
	"github.com/sba/rendez-vous-api/internal/features/doctors"
	"github.com/sba/rendez-vous-api/internal/features/documents"
	"github.com/sba/rendez-vous-api/internal/features/doctorverification"
	"github.com/sba/rendez-vous-api/internal/features/familymembers"
	"github.com/sba/rendez-vous-api/internal/features/followups"
	"github.com/sba/rendez-vous-api/internal/features/locations"
	"github.com/sba/rendez-vous-api/internal/features/medicalprofile"
	"github.com/sba/rendez-vous-api/internal/features/medicines"
	"github.com/sba/rendez-vous-api/internal/features/notifications"
	"github.com/sba/rendez-vous-api/internal/features/reviews"
	"github.com/sba/rendez-vous-api/internal/features/secretaries"
	"github.com/sba/rendez-vous-api/internal/features/secretarylogs"
	"github.com/sba/rendez-vous-api/internal/features/specialties"
	"github.com/sba/rendez-vous-api/internal/features/subscriptions"
	"github.com/sba/rendez-vous-api/internal/features/users"
	"github.com/sba/rendez-vous-api/internal/features/vacations"
	"github.com/sba/rendez-vous-api/internal/features/workinghours"
	"github.com/sba/rendez-vous-api/internal/shared/mailer"
	"github.com/sba/rendez-vous-api/internal/shared/middleware"
	"github.com/sba/rendez-vous-api/internal/shared/roles"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("config:", err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal("database:", err)
	}

	if err := db.AutoMigrate(
		&users.User{},
		&auth.EmailVerificationCode{},
		&auth.PasswordResetCode{},
		&auth.PasswordResetToken{},
		&specialties.Specialty{},
		&locations.Wilaya{},
		&locations.Commune{},
		&clinics.Clinic{},
		&clinicpatients.ClinicPatient{},
		&doctors.Doctor{},
		&doctors.DoctorSkill{},
		&doctors.DoctorService{},
		&secretaries.Secretary{},
		&workinghours.WorkingHour{},
		&appointments.Appointment{},
		&appointments.NotificationEvent{},
		&subscriptions.SubscriptionPlan{},
		&subscriptions.DoctorSubscription{},
		&reviews.Review{},
		&vacations.Vacation{},
		&vacations.VacationWatch{},
		&followups.FollowUp{},
		&followups.FollowUpFile{},
		&notifications.DeviceToken{},
		&notifications.Notification{},
		&medicalprofile.MedicalProfile{},
		&familymembers.FamilyMember{},
		&documents.MedicalDocument{},
		&doctorverification.DoctorVerificationDocument{},
		&secretarylogs.SecretaryLog{},
		&medicines.Medicine{},
		&chronicdiseases.ChronicDisease{},
	); err != nil {
		log.Fatal("migrate:", err)
	}

	// ── Repositories ──────────────────────────────────────────────────────────
	userRepo := users.NewRepository(db)
	authRepo := auth.NewRepository(db)
	specialtyRepo := specialties.NewRepository(db)
	locationRepo := locations.NewRepository(db)
	doctorRepo := doctors.NewRepository(db)
	clinicRepo := clinics.NewRepository(db)
	clinicPatientRepo := clinicpatients.NewRepository(db)
	secretaryRepo := secretaries.NewRepository(db)
	whRepo := workinghours.NewRepository(db)
	apptRepo := appointments.NewRepository(db)
	subRepo := subscriptions.NewRepository(db)
	reviewRepo := reviews.NewRepository(db)
	vacationRepo := vacations.NewRepository(db)
	followUpRepo := followups.NewRepository(db)
	notifRepo := notifications.NewRepository(db)
	medicalProfileRepo := medicalprofile.NewRepository(db)
	familyMemberRepo := familymembers.NewRepository(db)
	docRepo := documents.NewRepository(db)
	verificationRepo := doctorverification.NewRepository(db)
	secLogRepo := secretarylogs.NewRepository(db)
	medicineRepo := medicines.NewRepository(db)
	chronicDiseaseRepo := chronicdiseases.NewRepository(db)

	// ── Services ──────────────────────────────────────────────────────────────
	notifSvc := notifications.NewService(notifRepo, &notifications.MockPushProvider{}, userRepo)

	doctorSvc := doctors.NewService(doctorRepo)
	doctorSvc.SetVacationReader(vacationRepo)
	var mailProvider mailer.Provider = &mailer.MockProvider{}
	if cfg.SMTPHost != "" {
		mailProvider = &mailer.SMTPProvider{
			Host:     cfg.SMTPHost,
			Port:     cfg.SMTPPort,
			Username: cfg.SMTPUser,
			Password: cfg.SMTPPassword,
			From:     cfg.SMTPFrom,
		}
	}
	authSvc := auth.NewService(cfg, authRepo, userRepo, doctorSvc, authRepo, mailProvider)
	specialtySvc := specialties.NewService(specialtyRepo)
	locationSvc := locations.NewService(locationRepo)
	clinicSvc := clinics.NewService(clinicRepo)
	clinicPatientSvc := clinicpatients.NewService(clinicPatientRepo)
	clinicHandler := clinics.NewHandler(clinicSvc)
	clinicPatientHandler := clinicpatients.NewHandler(clinicPatientSvc, doctorRepo, secretaryRepo)
	secretarySvc := secretaries.NewService(secretaryRepo, userRepo)
	whSvc := workinghours.NewService(whRepo)
	apptSvc := appointments.NewService(apptRepo, doctorRepo, whRepo, subRepo, vacationRepo, notifSvc, familyMemberRepo, clinicPatientSvc)
	subSvc := subscriptions.NewService(subRepo)
	reviewSvc := reviews.NewService(reviewRepo, apptRepo)
	vacationSvc := vacations.NewService(vacationRepo, apptRepo, doctorRepo, notifSvc)
	followUpSvc := followups.NewService(followUpRepo, apptSvc, notifSvc)
	medicalProfileSvc := medicalprofile.NewService(medicalProfileRepo)
	familyMemberSvc := familymembers.NewService(familyMemberRepo)
	docSvc := documents.NewService(docRepo)
	verificationSvc := doctorverification.NewService(verificationRepo, cfg.AppURL)
	secLogSvc := secretarylogs.NewService(secLogRepo)
	medicineSvc := medicines.NewService(medicineRepo)
	chronicDiseaseSvc := chronicdiseases.NewService(chronicDiseaseRepo)

	// ── Handlers ──────────────────────────────────────────────────────────────
	authHandler := auth.NewHandler(authSvc, cfg, userRepo, notifSvc, doctorRepo, clinicPatientSvc)
	specialtyHandler := specialties.NewHandler(specialtySvc)
	locationHandler := locations.NewHandler(locationSvc)
	doctorHandler := doctors.NewHandler(doctorSvc, clinicSvc, secretarySvc, userRepo, notifSvc, cfg.AppURL)
	whHandler := workinghours.NewHandler(whSvc, doctorRepo)
	apptHandler := appointments.NewHandler(apptSvc, doctorRepo, secretaryRepo, userRepo, clinicPatientSvc, secLogSvc)
	subHandler := subscriptions.NewHandler(subSvc, doctorRepo)
	reviewHandler := reviews.NewHandler(reviewSvc)
	vacationHandler := vacations.NewHandler(vacationSvc, doctorRepo, secretaryRepo, secLogSvc)
	followUpHandler := followups.NewHandler(followUpSvc, doctorRepo, secretaryRepo, secLogSvc, cfg.AppURL)
	secLogHandler := secretarylogs.NewHandler(secLogSvc, doctorRepo)
	notifHandler := notifications.NewHandler(notifSvc)
	medicalProfileHandler := medicalprofile.NewHandler(medicalProfileSvc, doctorRepo, secretaryRepo, apptRepo)
	familyMemberHandler := familymembers.NewHandler(familyMemberSvc)
	docHandler := documents.NewHandler(docSvc, cfg.AppURL, doctorRepo, secretaryRepo, apptRepo)
	verificationHandler := doctorverification.NewHandler(verificationSvc, doctorRepo, secretaryRepo)
	medicineHandler := medicines.NewHandler(medicineSvc)
	chronicDiseaseHandler := chronicdiseases.NewHandler(chronicDiseaseSvc)

	// ── Middleware ────────────────────────────────────────────────────────────
	authMW := middleware.Auth(cfg.JWTSecret)

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())
	r.Use(middleware.RateLimit(120))
	r.Use(cors.New(cors.Config{
		AllowOrigins: strings.Split(cfg.AllowedOrigins, ","),
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
	}))

	// Serve uploaded files
	r.Static("/uploads/documents", "./uploads/documents")
	r.Static("/uploads/avatars", "./uploads/avatars")
	r.Static("/uploads/clinics", "./uploads/clinics")
	r.Static("/uploads/verification-docs", "./uploads/verification-docs")
	r.Static("/uploads/followup-files", "./uploads/followup-files")

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"success": true, "service": "rendez-vous-api"})
	})

	v1 := r.Group("/api/v1")

	// Auth
	auth.RegisterRoutes(v1, authHandler, authMW)

	// Reference data (public)
	specialties.RegisterRoutes(v1, specialtyHandler)
	locations.RegisterRoutes(v1, locationHandler)

	// Public marketplace + reviews
	doctors.RegisterPublicRoutes(v1, doctorHandler)
	reviews.RegisterPublicRoutes(v1, reviewHandler)

	// Public available-slots (nested under /doctors/:id)
	doctorsGroup := v1.Group("/doctors")
	appointments.RegisterPublicRoutes(doctorsGroup, apptHandler)

	// Authenticated routes (any role)
	authed := v1.Group("", authMW)
	notifications.RegisterRoutes(authed, notifHandler)

	// Patient routes
	patient := v1.Group("", authMW, middleware.RequireRole(roles.Patient))
	appointments.RegisterPatientRoutes(patient, apptHandler)
	reviews.RegisterPatientRoutes(patient, reviewHandler)
	vacations.RegisterPatientRoutes(patient, vacationHandler)
	medicalprofile.RegisterRoutes(patient, medicalProfileHandler)
	familymembers.RegisterRoutes(patient, familyMemberHandler)
	documents.RegisterPatientRoutes(patient, docHandler)

	// Doctor console (doctor only)
	console := v1.Group("/doctor-console", authMW, middleware.RequireRole(roles.Doctor))
	doctors.RegisterConsoleRoutes(console, doctorHandler)
	workinghours.RegisterRoutes(console, whHandler)
	subscriptions.RegisterConsoleRoutes(console, subHandler)
	secretarylogs.RegisterRoutes(console, secLogHandler)
	doctorverification.RegisterRoutes(console, verificationHandler)

	// Doctor-console + secretary
	apptConsole := v1.Group("/doctor-console", authMW, middleware.RequireRole(roles.Doctor, roles.Secretary))
	appointments.RegisterConsoleRoutes(apptConsole, apptHandler)
	clinicpatients.RegisterConsoleRoutes(apptConsole, clinicPatientHandler)
	vacations.RegisterRoutes(apptConsole, vacationHandler)
	followups.RegisterRoutes(apptConsole, followUpHandler)
	medicalprofile.RegisterConsoleRoutes(apptConsole, medicalProfileHandler)
	documents.RegisterConsoleRoutes(apptConsole, docHandler)

	// Admin routes
	adminGroup := v1.Group("/admin", authMW, middleware.RequireRole(roles.Admin))
	subscriptions.RegisterAdminRoutes(adminGroup, subHandler)
	doctors.RegisterAdminRoutes(adminGroup, doctorHandler)
	clinics.RegisterAdminRoutes(adminGroup, clinicHandler)
	specialties.RegisterAdminRoutes(adminGroup, specialtyHandler)
	medicines.RegisterRoutes(v1, adminGroup, medicineHandler)
	chronicdiseases.RegisterRoutes(v1, adminGroup, chronicDiseaseHandler)
	analyticsHandler := analytics.NewHandler(db)
	analytics.RegisterRoutes(adminGroup, analyticsHandler)

	// Start reminder scheduler in the background
	go appointments.NewScheduler(apptRepo, notifSvc).Start(context.Background())
	go vacations.NewWatchScheduler(vacationRepo, doctorRepo, notifSvc).Start(context.Background())

	log.Printf("starting on :%s (env=%s)", cfg.Port, cfg.AppEnv)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
