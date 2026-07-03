package main

import (
	"log"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/sba/rendez-vous-api/internal/config"
	"github.com/sba/rendez-vous-api/internal/database"
	"github.com/sba/rendez-vous-api/internal/features/appointments"
	"github.com/sba/rendez-vous-api/internal/features/auth"
	"github.com/sba/rendez-vous-api/internal/features/clinics"
	"github.com/sba/rendez-vous-api/internal/features/doctors"
	"github.com/sba/rendez-vous-api/internal/features/followups"
	"github.com/sba/rendez-vous-api/internal/features/locations"
	"github.com/sba/rendez-vous-api/internal/features/notifications"
	"github.com/sba/rendez-vous-api/internal/features/reviews"
	"github.com/sba/rendez-vous-api/internal/features/secretaries"
	"github.com/sba/rendez-vous-api/internal/features/specialties"
	"github.com/sba/rendez-vous-api/internal/features/subscriptions"
	"github.com/sba/rendez-vous-api/internal/features/users"
	"github.com/sba/rendez-vous-api/internal/features/vacations"
	"github.com/sba/rendez-vous-api/internal/features/workinghours"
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
		&auth.RefreshToken{},
		&specialties.Specialty{},
		&locations.Wilaya{},
		&locations.Commune{},
		&clinics.Clinic{},
		&doctors.Doctor{},
		&secretaries.Secretary{},
		&workinghours.WorkingHour{},
		&appointments.Appointment{},
		&appointments.NotificationEvent{},
		&subscriptions.SubscriptionPlan{},
		&subscriptions.DoctorSubscription{},
		&reviews.Review{},
		&vacations.Vacation{},
		&followups.FollowUp{},
		&notifications.DeviceToken{},
		&notifications.Notification{},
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
	secretaryRepo := secretaries.NewRepository(db)
	whRepo := workinghours.NewRepository(db)
	apptRepo := appointments.NewRepository(db)
	subRepo := subscriptions.NewRepository(db)
	reviewRepo := reviews.NewRepository(db)
	vacationRepo := vacations.NewRepository(db)
	followUpRepo := followups.NewRepository(db)
	notifRepo := notifications.NewRepository(db)

	// ── Services ──────────────────────────────────────────────────────────────
	notifSvc := notifications.NewService(notifRepo, &notifications.MockPushProvider{})

	authSvc := auth.NewService(cfg, authRepo, userRepo)
	specialtySvc := specialties.NewService(specialtyRepo)
	locationSvc := locations.NewService(locationRepo)
	doctorSvc := doctors.NewService(doctorRepo)
	clinicSvc := clinics.NewService(clinicRepo)
	secretarySvc := secretaries.NewService(secretaryRepo, userRepo)
	whSvc := workinghours.NewService(whRepo)
	apptSvc := appointments.NewService(apptRepo, doctorRepo, whRepo, subRepo, notifSvc)
	subSvc := subscriptions.NewService(subRepo)
	reviewSvc := reviews.NewService(reviewRepo, apptRepo)
	vacationSvc := vacations.NewService(vacationRepo, apptRepo, notifSvc)
	followUpSvc := followups.NewService(followUpRepo, apptSvc, notifSvc)

	// ── Handlers ──────────────────────────────────────────────────────────────
	authHandler := auth.NewHandler(authSvc, cfg, userRepo)
	specialtyHandler := specialties.NewHandler(specialtySvc)
	locationHandler := locations.NewHandler(locationSvc)
	doctorHandler := doctors.NewHandler(doctorSvc, clinicSvc, secretarySvc)
	whHandler := workinghours.NewHandler(whSvc, doctorRepo)
	apptHandler := appointments.NewHandler(apptSvc, doctorRepo, secretaryRepo)
	subHandler := subscriptions.NewHandler(subSvc, doctorRepo)
	reviewHandler := reviews.NewHandler(reviewSvc)
	vacationHandler := vacations.NewHandler(vacationSvc, doctorRepo, secretaryRepo)
	followUpHandler := followups.NewHandler(followUpSvc, doctorRepo, secretaryRepo)
	notifHandler := notifications.NewHandler(notifSvc)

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
		AllowOrigins:     strings.Split(cfg.AllowedOrigins, ","),
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
	}))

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

	// Authenticated routes (any role)
	authed := v1.Group("", authMW)
	notifications.RegisterRoutes(authed, notifHandler)

	// Patient routes
	patient := v1.Group("", authMW, middleware.RequireRole(roles.Patient))
	appointments.RegisterPatientRoutes(patient, apptHandler)
	reviews.RegisterPatientRoutes(patient, reviewHandler)

	// Doctor console (doctor only)
	console := v1.Group("/doctor-console", authMW, middleware.RequireRole(roles.Doctor))
	doctors.RegisterConsoleRoutes(console, doctorHandler)
	workinghours.RegisterRoutes(console, whHandler)
	subscriptions.RegisterConsoleRoutes(console, subHandler)

	// Doctor-console + secretary
	apptConsole := v1.Group("/doctor-console", authMW, middleware.RequireRole(roles.Doctor, roles.Secretary))
	appointments.RegisterConsoleRoutes(apptConsole, apptHandler)
	vacations.RegisterRoutes(apptConsole, vacationHandler)
	followups.RegisterRoutes(apptConsole, followUpHandler)

	// Admin routes
	admin := v1.Group("/admin", authMW, middleware.RequireRole(roles.Admin))
	subscriptions.RegisterAdminRoutes(admin, subHandler)

	log.Printf("starting on :%s (env=%s)", cfg.Port, cfg.AppEnv)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
