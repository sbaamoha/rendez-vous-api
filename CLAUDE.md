# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

`rendez-vous-api` is a Go REST API (Gin + GORM + MySQL 8) for a medical appointment platform. It supports a mobile app and a React doctor web app. All routes are prefixed `/api/v1`.

## Commands

```bash
make dev          # hot-reload via air
make build        # go build -o ./tmp/main ./cmd/api/
make run          # go run ./cmd/api/
make test         # go test ./...
make tidy         # go mod tidy
make db-up        # docker compose up -d db   (MySQL only)
make db-down      # docker compose down
make swag         # regenerate Swagger docs
```

Run a single test:
```bash
go test ./internal/features/auth/... -run TestRegister_Success -v
```

## Architecture

Feature-based: each domain owns its handler → service → repository stack. Shared infrastructure lives in `internal/shared/`.

```
cmd/api/main.go                    ← wiring: config, DB, repos, services, handlers, router
internal/
  config/config.go                 ← env-driven config (godotenv)
  database/db.go                   ← GORM MySQL connection
  features/
    auth/                          ← Register, Login, Refresh, Logout, Me
      model.go                     ← RefreshToken
      repository.go                ← TokenStore interface + Repository impl
      service.go                   ← uses TokenStore + users.Store interfaces
      handler.go, routes.go, dto.go
    users/                         ← User model + Store interface + Repository
    doctors/                       ← Public marketplace + doctor-console aggregator
      model.go                     ← Doctor (appointment_mode: datetime|queue) + DoctorLookup interface
      repository.go                ← marketplace join query + CRUD (FindByID added for appointments)
      service.go                   ← ListPublic, GetOrCreate, UpdateProfile, SetClinicID
      handler.go                   ← all /doctors and /doctor-console/* handlers
      routes.go, dto.go
    clinics/                       ← Clinic model + Upsert service
    specialties/                   ← Specialty list (public)
    locations/                     ← Wilaya + Commune list (public)
    secretaries/                   ← Secretary model + service (create user + profile)
      repository.go                ← FindByUserID added for appointment handler
    subscriptions/                 ← SubscriptionPlan + DoctorSubscription
      repository.go                ← IsActive(doctorID) satisfies appointments.SubscriptionChecker
    reviews/                       ← Patient review after completed appointment (anonymous public)
    vacations/                     ← Doctor vacation blocks + auto-cancel appointments
    followups/                     ← Doctor follow-up tracking + reserve-appointment
    notifications/                 ← DeviceToken + Notification records + MockPushProvider
    workinghours/                  ← Weekly shift schedule per doctor
      model.go                     ← WorkingHour (day 0-6, HH:MM start/end, is_enabled)
      repository.go                ← Store interface + ShiftLookup interface + Repository
      service.go                   ← Replace (validate+atomic upsert), Get
    appointments/                  ← Patient booking + doctor-console appointment management
      model.go                     ← Appointment (7 statuses) + NotificationEvent
      repository.go                ← AppointmentStore interface + Repository (joined queries)
      service.go                   ← Request (full validation), status transitions, SendReady
      handler.go                   ← resolveDoctorID (doctor+secretary support)
      routes.go, dto.go
  shared/
    middleware/                    ← Auth (JWT cookie) + RequireRole + RateLimit (120 req/min sliding window)
    notifier/                      ← Emitter interface + NoOp (implemented by notifications.Service)
    jwtutil/                       ← Sign + Parse HS256 tokens
    password/                      ← bcrypt Hash + Verify
    response/                      ← Uniform JSON helpers (OK, Created, BadRequest …)
    roles/                         ← Role constants (patient, doctor, secretary, admin)
```

Each feature follows: `model.go`, `repository.go`, `service.go`, `handler.go`, `dto.go`, `routes.go`.

## Dependency Rules

- `shared` packages must not import feature packages.
- Feature packages may import `shared` and `users` (core entity).
- `doctors/handler.go` imports `clinics` and `secretaries` services — no cycle because neither imports `doctors`.
- `appointments/service.go` imports `doctors.DoctorLookup`, `workinghours.ShiftLookup`, and defines its own `SubscriptionChecker` interface — so the subscriptions package is never imported by appointments (duck typing).
- `vacations/service.go` imports `appointments` (for `VacationApptRow`) and calls `FindActiveInRange`/`CancelInRange` on appointments.Repository.
- `followups/service.go` imports `appointments` to call `Service.Request` (same validation engine, no cycle since appointments never imports followups).
- `notifications.Service` implements `notifier.Emitter` (defined in `shared/notifier`) — injected into appointments, vacations, and followups services.
- `reviews.AppointmentChecker` interface calls `appointments.Repository.FindByIDForReview` via duck typing.
- Marketplace query filters for active subscriptions using a raw SQL subquery — no package import needed.
- Services depend on **interfaces**, enabling mock injection in tests.

## Auth Design

- Access token (15 min) + refresh token (7 days) — both in **httpOnly cookies**.
- Refresh tokens stored in `refresh_tokens` table for revocation on logout.
- `POST /api/v1/auth/refresh` issues new access token (no rotation).
- `POST /api/v1/auth/logout` deletes DB record and clears both cookies.
- Frontend uses `axios` with `withCredentials: true` — no manual token handling.

## Middleware Usage

```go
// Protect a route
r.GET("/endpoint", middleware.Auth(cfg.JWTSecret), handler)

// Restrict to specific roles (must come after Auth)
r.POST("/admin-only", authMW, middleware.RequireRole(roles.Admin), handler)

// Doctor-only group
console := v1.Group("/doctor-console", authMW, middleware.RequireRole(roles.Doctor))

// Doctor+Secretary group (for appointment console)
apptConsole := v1.Group("/doctor-console", authMW, middleware.RequireRole(roles.Doctor, roles.Secretary))
```

Context keys set by Auth middleware: `"user_id"` (uint), `"user_role"` (string).

## Working Hours Design

- Stored as `WorkingHour` rows: `doctor_id`, `day_of_week` (0=Sun…6=Sat), `start_time` / `end_time` ("HH:MM"), `is_enabled`.
- `PUT /doctor-console/working-hours` atomically replaces all shifts (delete + insert in one transaction).
- Validation: `end_time > start_time`, no overlapping shifts on the same day (checked per-day after sorting by start_time).
- `ShiftLookup` interface (`FindEnabledForDay`) used by the appointments service to check working hours at booking time.

## Appointment Design

### Modes (copied from `doctor.appointment_mode`)
- **datetime**: patient provides `date` + `time`; backend checks time-in-shift and no same-slot conflict.
- **queue**: patient provides `date` only; backend assigns `queue_number` (count active + 1) and estimates arrival from first shift start + `(queue_number-1) × average_patient_duration_minutes`.

### Statuses
`pending` → `approved` / `rejected` / `rescheduled`  
`approved` → `completed` / `no_show` / `cancelled` (or `rescheduled` by doctor)  
`rescheduled` → patient accepts (`approved`) or rejects (`cancelled`)  
Terminal: `rejected`, `completed`, `cancelled`, `no_show`

### `resolveDoctorID` pattern (handler)
Doctor role → `doctorRepo.FindByUserID(userID).ID`  
Secretary role → `secRepo.FindByUserID(userID).DoctorID`  
Used so secretaries share all doctor-console appointment routes.

### `send-ready`
Creates a `NotificationEvent` record (`type="ready"`). Actual push/SMS delivery is deferred to a future phase.

## Doctor Console Pattern

All `/doctor-console/*` routes are handled by `doctors.Handler`. It auto-creates a doctor profile on first access (`GetOrCreate`). The handler holds references to `clinics.Service` and `secretaries.Service`.

## Cookie Config (env)

| Var | Default | Notes |
|-----|---------|-------|
| `COOKIE_SECURE` | `false` | Set `true` in production (HTTPS) |
| `COOKIE_SAME_SITE` | `lax` | `lax` / `strict` / `none` |
| `ALLOWED_ORIGINS` | `http://localhost:3000,...` | Comma-separated list for CORS |

## API Endpoints

### Phase 1 — Auth + Reference Data

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/api/v1/auth/register` | No | Register (patient or doctor) |
| POST | `/api/v1/auth/login` | No | Login, sets cookies |
| POST | `/api/v1/auth/refresh` | No | Refresh access token cookie |
| POST | `/api/v1/auth/logout` | No | Clear cookies + revoke token |
| GET | `/api/v1/me` | Yes | Current user |
| GET | `/api/v1/specialties` | No | List all specialties |
| GET | `/api/v1/wilayas` | No | List all wilayas |
| GET | `/api/v1/communes?wilaya_id=` | No | Communes for a wilaya |

### Phase 2 — Doctor Marketplace + Console

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/api/v1/doctors` | No | Public marketplace (active + verified only) |
| GET | `/api/v1/doctors/:id` | No | Single doctor public profile |
| GET | `/api/v1/doctor-console/profile` | Doctor | Own profile (auto-created on first call) |
| PUT | `/api/v1/doctor-console/profile` | Doctor | Update profile fields |
| PUT | `/api/v1/doctor-console/clinic` | Doctor | Upsert clinic |
| GET | `/api/v1/doctor-console/secretaries` | Doctor | List own secretaries |
| POST | `/api/v1/doctor-console/secretaries` | Doctor | Create secretary |
| DELETE | `/api/v1/doctor-console/secretaries/:id` | Doctor | Remove secretary |

### Phase 3 — Working Hours + Appointments

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/api/v1/doctor-console/working-hours` | Doctor | Get all shifts |
| PUT | `/api/v1/doctor-console/working-hours` | Doctor | Replace all shifts |
| POST | `/api/v1/appointments/request` | Patient | Book appointment |
| GET | `/api/v1/appointments/my` | Patient | My appointments (filters: status, date, mode, page, limit) |
| GET | `/api/v1/appointments/:id` | Patient | Appointment detail |
| POST | `/api/v1/appointments/:id/cancel` | Patient | Cancel appointment |
| POST | `/api/v1/appointments/:id/accept-reschedule` | Patient | Accept doctor's reschedule |
| POST | `/api/v1/appointments/:id/reject-reschedule` | Patient | Reject doctor's reschedule → cancelled |
| GET | `/api/v1/doctor-console/appointments` | Doctor/Secretary | List (filters: status, date, mode, page, limit) |
| GET | `/api/v1/doctor-console/appointments/:id` | Doctor/Secretary | Detail |
| POST | `/api/v1/doctor-console/appointments/:id/approve` | Doctor/Secretary | Approve |
| POST | `/api/v1/doctor-console/appointments/:id/reject` | Doctor/Secretary | Reject (body: `reason`) |
| POST | `/api/v1/doctor-console/appointments/:id/reschedule` | Doctor/Secretary | Propose reschedule |
| POST | `/api/v1/doctor-console/appointments/:id/complete` | Doctor/Secretary | Mark completed |
| POST | `/api/v1/doctor-console/appointments/:id/no-show` | Doctor/Secretary | Mark no-show |
| POST | `/api/v1/doctor-console/appointments/:id/cancel` | Doctor/Secretary | Cancel |
| POST | `/api/v1/doctor-console/appointments/:id/send-ready` | Doctor/Secretary | Notify patient ready |

### Marketplace Filters (`GET /api/v1/doctors`)
`?name=&specialty_id=&wilaya_id=&commune_id=&appointment_mode=datetime|queue&page=1&limit=20`

Public response never includes user email, phone, or internal flags (`is_active`, `is_verified`).

## Testing

Tests live beside the code they test. Services use interface-based mocks (no DB required).

```
internal/shared/jwtutil/jwt_test.go                ← token sign/parse/expiry
internal/shared/password/password_test.go          ← hash + verify
internal/features/auth/service_test.go             ← register, login, logout, refresh
internal/features/workinghours/service_test.go     ← shift validation, overlap detection
internal/features/appointments/service_test.go     ← booking rules, status transitions
```

Add new service tests by implementing the relevant store interface in the test file.

### Phase 4 — Follow-ups, Vacations, Reviews, Subscriptions, Notifications

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/api/v1/doctor-console/follow-ups` | Doctor/Secretary | List follow-ups |
| GET | `/api/v1/doctor-console/follow-ups/:id` | Doctor/Secretary | Follow-up detail |
| POST | `/api/v1/doctor-console/follow-ups` | Doctor/Secretary | Create follow-up |
| PUT | `/api/v1/doctor-console/follow-ups/:id` | Doctor/Secretary | Update follow-up |
| POST | `/api/v1/doctor-console/follow-ups/:id/reserve-appointment` | Doctor/Secretary | Book appointment via same engine |
| POST | `/api/v1/doctor-console/follow-ups/:id/complete` | Doctor/Secretary | Mark completed |
| POST | `/api/v1/doctor-console/follow-ups/:id/cancel` | Doctor/Secretary | Cancel |
| GET | `/api/v1/doctor-console/vacations` | Doctor/Secretary | List vacations |
| POST | `/api/v1/doctor-console/vacations/preview` | Doctor/Secretary | Preview affected appointments |
| POST | `/api/v1/doctor-console/vacations` | Doctor/Secretary | Create vacation (auto-cancels appointments) |
| POST | `/api/v1/doctor-console/vacations/:id/cancel` | Doctor/Secretary | Cancel vacation |
| POST | `/api/v1/appointments/:id/review` | Patient | Review completed appointment (1 per appointment) |
| GET | `/api/v1/doctors/:id/reviews` | Public | Anonymous reviews for a doctor |
| GET | `/api/v1/doctor-console/subscription` | Doctor | Current active subscription |
| GET | `/api/v1/admin/subscription-plans` | Admin | List all plans |
| POST | `/api/v1/admin/subscription-plans` | Admin | Create plan |
| PUT | `/api/v1/admin/subscription-plans/:id` | Admin | Update plan |
| POST | `/api/v1/admin/doctors/:id/subscription` | Admin | Assign subscription to doctor |
| POST | `/api/v1/notifications/device-token` | Authed | Register push token |
| GET | `/api/v1/notifications` | Authed | List notifications (paginated) |
| POST | `/api/v1/notifications/:id/read` | Authed | Mark one as read |
| POST | `/api/v1/notifications/read-all` | Authed | Mark all as read |

## Phase 4 Notes

- **Subscription gate**: marketplace only shows doctors with active subscriptions (subquery on `doctor_subscriptions`). Appointment booking also blocked if no active subscription. Both checks happen without importing the subscriptions package.
- **Notifications**: `notifications.Service` implements `notifier.Emitter`. Emit calls are fire-and-forget goroutines — never block a request. `MockPushProvider` logs instead of sending.
- **Rate limiting**: 120 req/min per IP using a sliding window (no external dep). Cleanup goroutine runs every 5 min.
- **Pagination**: New endpoints use `response.Paginated(c, items, total, page, limit)` returning `{"success":true,"data":{"items":[...],"total":N,"page":1,"limit":20}}`.
- **Vacation cancellation**: appointments are cancelled permanently — cancelling the vacation does NOT restore them.
- **Follow-up reservation**: calls `appointments.Service.Request` with the follow-up's patient as the booking subject — full validation (shifts, capacity, conflicts) applies.
