# Rendez-vous API — Complete Reference

Medical appointment platform API for Algeria. Supports a patient mobile app and a doctor/secretary web console.

---

## Base URL

```
http://localhost:8090/api/v1
```

All endpoints are prefixed with `/api/v1`.

---

## Authentication

The API uses **httpOnly cookies** — no Bearer tokens in headers.

| Cookie          | TTL    | Purpose                               |
| --------------- | ------ | ------------------------------------- |
| `access_token`  | 7 days | Authenticates every protected request |
| `refresh_token` | 7 days | Used to refresh the access token      |

**Frontend setup (Axios):**

```js
axios.defaults.withCredentials = true;
```

No manual token storage. Cookies are set/cleared by the server.

---

## Standard Response Envelope

Every response uses the same JSON envelope.

**Success:**

```json
{ "success": true, "data": { ... } }
```

**Paginated success:**

```json
{
  "success": true,
  "data": {
    "items": [...],
    "total": 120,
    "page": 1,
    "limit": 20
  }
}
```

**Error:**

```json
{ "success": false, "error": "message describing what went wrong" }
```

**HTTP Status codes used:**

| Code | Meaning                        |
| ---- | ------------------------------ |
| 200  | OK                             |
| 201  | Created                        |
| 400  | Bad request / validation error |
| 401  | Unauthenticated                |
| 403  | Forbidden (wrong role)         |
| 404  | Not found                      |
| 409  | Conflict (duplicate)           |
| 500  | Internal server error          |

---

## Roles

| Role        | Who                                             |
| ----------- | ----------------------------------------------- |
| `patient`   | Books and manages own appointments              |
| `doctor`    | Full console access for own profile             |
| `secretary` | Shares appointment console with assigned doctor |
| `admin`     | Manages subscription plans                      |

---

## Rate Limiting

120 requests per minute per IP (sliding window). Exceeding returns `429 Too Many Requests`.

---

## 1. Auth

### POST `/auth/register`

Create a new account. At least one of `email` or `phone` is required.

**Body:**

```json
{
  "first_name": "Yacine",
  "last_name": "Hamidi",
  "email": "yacine@example.com",
  "phone": "+213555123456",
  "password": "secret123",
  "role": "patient"
}
```

| Field        | Required           | Rules                 |
| ------------ | ------------------ | --------------------- |
| `first_name` | Yes                | 2–100 chars           |
| `last_name`  | Yes                | 2–100 chars           |
| `email`      | One of email/phone | valid email           |
| `phone`      | One of email/phone | 9–20 chars            |
| `password`   | Yes                | min 8 chars           |
| `role`       | Yes                | `patient` or `doctor` |

**Response 201:**

```json
{
  "success": true,
  "data": {
    "id": 4,
    "uuid": "550e8400-e29b-41d4-a716-446655440000",
    "first_name": "Yacine",
    "last_name": "Hamidi",
    "email": "yacine@example.com",
    "phone": null,
    "role": "patient"
  }
}
```

**Errors:** `400` validation, `409` email/phone already exists.

---

### POST `/auth/login`

Login with email or phone + password. Sets `access_token` and `refresh_token` cookies.

**Body:**

```json
{
  "email": "yacine@example.com",
  "password": "secret123"
}
```

or with phone:

```json
{
  "phone": "+213555123456",
  "password": "secret123"
}
```

**Response 200:** Same user object as register.

**Errors:** `401` invalid credentials.

---

### POST `/auth/refresh`

Issues a new `access_token` cookie using the existing `refresh_token` cookie. Call this when a request returns `401`.

No body required.

**Response 200:**

```json
{ "success": true, "data": { "message": "token refreshed" } }
```

**Errors:** `401` missing or invalid refresh token (clears cookies).

---

### POST `/auth/logout`

Revokes the refresh token and clears both cookies.

No body required.

**Response 200:**

```json
{ "success": true, "data": { "message": "logged out" } }
```

---

### GET `/me`

🔒 Requires: any authenticated user.

Returns the current user's profile.

**Response 200:** User object (same shape as register).

---

## 2. Reference Data (Public)

### GET `/specialties`

Returns all medical specialties.

**Response 200:**

```json
{
  "success": true,
  "data": [
    { "id": 1, "name": "Generaliste", "name_ar": "طب عام" },
    { "id": 2, "name": "Cardiologie", "name_ar": "امراض القلب" }
  ]
}
```

---

### GET `/wilayas`

Returns all 58 Algerian wilayas.

**Response 200:**

```json
{
  "success": true,
  "data": [
    { "id": 1, "name": "Adrar", "name_ar": "أدرار", "code": "01" },
    { "id": 16, "name": "Alger", "name_ar": "الجزائر", "code": "16" }
  ]
}
```

---

### GET `/communes?wilaya_id=16`

Returns communes for a given wilaya.

**Query params:**

| Param       | Required | Description          |
| ----------- | -------- | -------------------- |
| `wilaya_id` | Yes      | Wilaya ID (not code) |

**Response 200:**

```json
{
  "success": true,
  "data": [
    { "id": 101, "name": "Alger", "name_ar": "الجزائر", "wilaya_id": 16 },
    {
      "id": 102,
      "name": "Bab El Oued",
      "name_ar": "باب الواد",
      "wilaya_id": 16
    }
  ]
}
```

---

## 3. Marketplace (Public)

### GET `/doctors`

Paginated list of active, verified doctors with an active subscription.

**Query params:**

| Param              | Type   | Description                               |
| ------------------ | ------ | ----------------------------------------- |
| `name`             | string | Search by display name or first/last name |
| `specialty_id`     | uint   | Filter by specialty                       |
| `wilaya_id`        | uint   | Filter by clinic wilaya                   |
| `commune_id`       | uint   | Filter by clinic commune                  |
| `appointment_mode` | string | `datetime` or `queue`                     |
| `page`             | int    | Default: 1                                |
| `limit`            | int    | Default: 20, max: 100                     |

**Response 200 (paginated):**

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": 1,
        "display_name": "Dr. Karim Benali",
        "first_name": "Karim",
        "last_name": "Benali",
        "bio": "Cardiologue avec 15 ans d'expérience.",
        "consultation_price": 2000.0,
        "appointment_mode": "datetime",
        "queue_capacity": null,
        "average_patient_duration_minutes": 15,
        "specialty": { "id": 2, "name": "Cardiologie" },
        "clinic": {
          "id": 1,
          "name": "Clinique Benali",
          "address": "12 Rue Didouche Mourad",
          "wilaya_id": 16,
          "wilaya_name": "Alger",
          "commune_id": 101,
          "commune_name": "Alger",
          "latitude": 36.7372,
          "longitude": 3.0865
        }
      }
    ],
    "total": 45,
    "page": 1,
    "limit": 20
  }
}
```

> **Note:** Public responses never include `is_active`, `is_verified`, email, or phone.

---

### GET `/doctors/:id`

Single doctor public profile. Same response shape as one item from the list.

**Errors:** `404` not found.

---

### GET `/doctors/:id/reviews`

Anonymous public reviews for a doctor.

**Query params:** `page`, `limit`

**Response 200 (paginated):**

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": 1,
        "rating": 5,
        "clinic_rating": 4,
        "comment": "Très bon médecin.",
        "created_at": "2026-06-15T10:30:00Z"
      }
    ],
    "total": 12,
    "page": 1,
    "limit": 20
  }
}
```

> Reviews are anonymous — no patient info is returned.

---

## 4. Doctor Console — Profile

All `/doctor-console/*` routes require `role=doctor` unless noted. A doctor profile is auto-created on first access.

### GET `/doctor-console/profile`

🔒 Requires: `doctor`

Returns the doctor's own full profile.

**Response 200:**

```json
{
  "success": true,
  "data": {
    "id": 1,
    "user_id": 2,
    "display_name": "Dr. Karim Benali",
    "bio": null,
    "consultation_price": 2000.0,
    "appointment_mode": "datetime",
    "queue_capacity": null,
    "average_patient_duration_minutes": 15,
    "specialty_id": 2,
    "clinic_id": 1,
    "is_active": true,
    "is_verified": true,
    "specialty": { "id": 2, "name": "Cardiologie" },
    "clinic": {
      "id": 1,
      "name": "Clinique Benali",
      "address": "12 Rue Didouche Mourad",
      "wilaya_id": 16,
      "commune_id": 101
    }
  }
}
```

---

### PUT `/doctor-console/profile`

🔒 Requires: `doctor`

Update profile fields. All fields are optional.

**Body:**

```json
{
  "display_name": "Dr. Karim Benali",
  "bio": "Spécialiste en cardiologie.",
  "consultation_price": 2500.0,
  "appointment_mode": "datetime",
  "queue_capacity": null,
  "average_patient_duration_minutes": 20,
  "specialty_id": 2
}
```

| Field                              | Rules                           |
| ---------------------------------- | ------------------------------- |
| `display_name`                     | max 255 chars                   |
| `consultation_price`               | min 0                           |
| `appointment_mode`                 | `datetime` or `queue`           |
| `queue_capacity`                   | min 1 (required for queue mode) |
| `average_patient_duration_minutes` | min 1                           |

**Response 200:** Updated doctor profile (same shape as GET profile).

---

### PUT `/doctor-console/clinic`

🔒 Requires: `doctor`

Create or update the doctor's clinic (upsert).

**Body:**

```json
{
  "name": "Clinique Benali",
  "address": "12 Rue Didouche Mourad, Alger",
  "phone": "+213 21 000 000",
  "wilaya_id": 16,
  "commune_id": 101,
  "latitude": 36.7372,
  "longitude": 3.0865
}
```

| Field      | Required          |
| ---------- | ----------------- |
| `name`     | Yes (2–255 chars) |
| all others | No                |

**Response 200:** Clinic object (includes `photo_url` when set).

---

### PUT `/doctor-console/clinic/photo`

🔒 Requires: `doctor`

Upload a photo for the doctor's clinic. Accepts **`multipart/form-data`**. The doctor must have a clinic linked first (call `PUT /doctor-console/clinic` beforehand).

| Field   | Type | Required | Rules                 |
| ------- | ---- | -------- | --------------------- |
| `photo` | file | Yes      | JPEG or PNG, max 5 MB |

**Response 200:** Updated clinic object with `photo_url` set.

**Errors:** `400` no clinic linked, unsupported file type.

---

## 5. Doctor Console — Secretaries

### GET `/doctor-console/secretaries`

🔒 Requires: `doctor`

List the doctor's secretaries.

**Response 200:**

```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "user_id": 3,
      "doctor_id": 1,
      "first_name": "Amina",
      "last_name": "Kaci",
      "email": "secretary@rendezvous.dz",
      "phone": null
    }
  ]
}
```

---

### POST `/doctor-console/secretaries`

🔒 Requires: `doctor`

Create a new secretary user and link to the doctor.

**Body:**

```json
{
  "first_name": "Amina",
  "last_name": "Kaci",
  "email": "amina@clinic.dz",
  "phone": "+213555999888",
  "password": "secret123"
}
```

**Response 201:** Secretary list item object.

**Errors:** `409` email/phone already exists.

---

### DELETE `/doctor-console/secretaries/:id`

🔒 Requires: `doctor`

Remove a secretary (soft-deletes the user).

**Response 200:**

```json
{ "success": true, "data": { "message": "secretary removed" } }
```

**Errors:** `404` not found or not owned by this doctor.

---

## 6. Working Hours

### GET `/doctor-console/working-hours`

🔒 Requires: `doctor`

Get the doctor's weekly shift schedule.

**Response 200:**

```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "day_of_week": 0,
      "start_time": "08:00",
      "end_time": "12:00",
      "is_enabled": false
    },
    {
      "id": 2,
      "day_of_week": 1,
      "start_time": "08:00",
      "end_time": "17:00",
      "is_enabled": true
    },
    {
      "id": 3,
      "day_of_week": 6,
      "start_time": "09:00",
      "end_time": "12:00",
      "is_enabled": true
    }
  ]
}
```

`day_of_week`: 0 = Sunday, 1 = Monday, ..., 6 = Saturday.

---

### PUT `/doctor-console/working-hours`

🔒 Requires: `doctor`

Atomically replace all shifts (deletes old + inserts new in one transaction).

**Body:**

```json
{
  "shifts": [
    {
      "day_of_week": 1,
      "start_time": "08:00",
      "end_time": "12:00",
      "is_enabled": true
    },
    {
      "day_of_week": 1,
      "start_time": "14:00",
      "end_time": "18:00",
      "is_enabled": true
    },
    {
      "day_of_week": 6,
      "start_time": "09:00",
      "end_time": "12:00",
      "is_enabled": true
    }
  ]
}
```

**Validation rules:**

- `end_time` must be after `start_time`
- No overlapping shifts on the same day
- Multiple shifts per day are allowed (split schedule)

**Response 200:** Array of shift objects.

**Errors:** `400` validation (overlap or bad time range).

---

## 7. Appointments — Patient

### POST `/appointments/request`

🔒 Requires: `patient`

Book an appointment. Behaviour depends on the doctor's `appointment_mode`.

**Body:**

```json
{
  "doctor_id": 1,
  "date": "2026-08-15",
  "time": "10:00",
  "notes": "Douleur thoracique."
}
```

| Field       | Required               | Notes                          |
| ----------- | ---------------------- | ------------------------------ |
| `doctor_id` | Yes                    |                                |
| `date`      | Yes                    | `YYYY-MM-DD`                   |
| `time`      | **datetime mode only** | `HH:MM`, ignored in queue mode |
| `notes`     | No                     |                                |

**Validation performed by the server:**

- Doctor must be active, verified, and have an active subscription
- Date must not be in a vacation block
- `datetime` mode: time must fall within a working shift; no other active appointment at the same slot
- `queue` mode: within queue capacity limit

**Response 201:**

```json
{
  "success": true,
  "data": {
    "id": 10,
    "doctor_id": 1,
    "patient_id": 4,
    "mode": "datetime",
    "status": "pending",
    "appointment_date": "2026-08-15",
    "appointment_time": "10:00",
    "queue_number": null,
    "estimated_arrival_time": null,
    "notes": "Douleur thoracique.",
    "rejection_reason": null,
    "reschedule_date": null,
    "reschedule_time": null,
    "reschedule_initiated_by": null,
    "consent_shared_at": null,
    "created_at": "2026-07-03T08:00:00Z",
    "doctor": {
      "id": 1,
      "display_name": "Dr. Karim Benali",
      "first_name": "Karim",
      "last_name": "Benali"
    },
    "patient": {
      "first_name": "Yacine",
      "last_name": "Hamidi",
      "phone": null,
      "email": "yacine@example.com"
    }
  }
}
```

**Queue mode response** also includes:

```json
{
  "queue_number": 3,
  "estimated_arrival_time": "09:30"
}
```

**Errors:** `400` validation/conflict, `404` doctor not found.

---

### GET `/appointments/my`

🔒 Requires: `patient`

List the patient's own appointments (paginated).

**Query params:**

| Param    | Description                                                                           |
| -------- | ------------------------------------------------------------------------------------- |
| `status` | `pending`, `approved`, `rejected`, `rescheduled`, `completed`, `cancelled`, `no_show` |
| `date`   | `YYYY-MM-DD` — filter by appointment date                                             |
| `mode`   | `datetime` or `queue`                                                                 |
| `page`   | Default: 1                                                                            |
| `limit`  | Default: 20                                                                           |

**Response 200 (paginated):** Array of appointment objects.

---

### GET `/appointments/:id`

🔒 Requires: `patient`

Get a single appointment (must belong to the patient).

**Response 200:** Appointment object.

**Errors:** `404`.

---

### POST `/appointments/:id/cancel`

🔒 Requires: `patient`

Cancel a pending or approved appointment.

No body required.

**Response 200:** Updated appointment object with `status: "cancelled"`.

**Errors:** `400` if appointment is in a terminal status (rejected/completed/cancelled/no_show).

---

### POST `/appointments/:id/accept-reschedule`

🔒 Requires: `patient`

Accept a doctor's reschedule proposal. Moves status from `rescheduled` → `approved`.

No body required.

**Response 200:** Updated appointment object.

---

### POST `/appointments/:id/reject-reschedule`

🔒 Requires: `patient`

Reject a doctor's reschedule proposal. Moves status from `rescheduled` → `cancelled`.

No body required.

**Response 200:** Updated appointment object.

---

### POST `/appointments/:id/review`

🔒 Requires: `patient`

Leave a review for a completed appointment. One review per appointment.

**Body:**

```json
{
  "rating": 5,
  "clinic_rating": 4,
  "comment": "Excellent médecin, très professionnel."
}
```

| Field           | Required | Rules                          |
| --------------- | -------- | ------------------------------ |
| `rating`        | Yes      | 1–5 (rates the doctor)         |
| `clinic_rating` | No       | 1–5 (rates the clinic/cabinet) |
| `comment`       | No       |                                |

**Response 201:** Review object (includes `clinic_rating` when provided).

**Errors:** `400` appointment not completed or already reviewed, `403` not patient's appointment.

---

## 8. Appointments — Doctor / Secretary Console

All routes below: 🔒 Requires `doctor` **or** `secretary`. Secretaries automatically operate on their assigned doctor's data.

### GET `/doctor-console/appointments`

List appointments for the doctor (paginated).

**Query params:** `status`, `date`, `mode`, `page`, `limit` (same as patient list)

**Response 200 (paginated):** Array of appointment objects (includes patient contact details).

---

### GET `/doctor-console/appointments/:id`

Get appointment detail.

**Response 200:** Appointment object.

**Errors:** `404` or not belonging to this doctor.

---

### POST `/doctor-console/appointments/:id/approve`

Approve a pending appointment. `pending` → `approved`.

No body required.

**Response 200:** Updated appointment.

---

### POST `/doctor-console/appointments/:id/reject`

Reject a pending appointment. `pending` → `rejected`.

**Body:**

```json
{ "reason": "Créneaux complets pour cette période." }
```

**Response 200:** Updated appointment.

---

### POST `/doctor-console/appointments/:id/reschedule`

Propose a new date/time. `pending` or `approved` → `rescheduled`. Patient must accept or reject.

**Body:**

```json
{
  "date": "2026-08-20",
  "time": "14:00"
}
```

`time` is required for `datetime` mode, omitted for `queue` mode.

**Response 200:** Updated appointment with `reschedule_date` and `reschedule_time` set.

---

### POST `/doctor-console/appointments/:id/complete`

Mark appointment as completed. `approved` → `completed`.

No body required.

**Response 200:** Updated appointment.

---

### POST `/doctor-console/appointments/:id/no-show`

Mark patient as no-show. `approved` → `no_show`.

No body required.

**Response 200:** Updated appointment.

---

### POST `/doctor-console/appointments/:id/cancel`

Cancel an appointment from the doctor's side.

No body required.

**Response 200:** Updated appointment with `status: "cancelled"`.

---

### POST `/doctor-console/appointments/:id/send-ready`

Notify the patient that the doctor is ready for them. Creates a push notification event.

No body required.

**Response 200:**

```json
{ "success": true, "data": { "message": "notification sent" } }
```

---

## 9. Appointment Status Flow

```
                    ┌─────────────────────────────────┐
                    │            pending               │
                    └────┬──────────────┬─────────────┘
                         │              │
              ┌──────────▼──────┐  ┌───▼──────┐
              │    approved     │  │ rejected  │ (terminal)
              └──┬──────┬───────┘  └──────────┘
                 │      │
        ┌────────▼──┐  ┌▼─────────────┐
        │ completed │  │ rescheduled  │◄──── (doctor proposes)
        │ (terminal)│  └──┬───────────┘
        └───────────┘     │
                      patient:
                   ┌──────┴───────┐
                   │              │
              ┌────▼───┐    ┌─────▼────┐
              │approved│    │cancelled │ (terminal)
              └────────┘    └──────────┘

  Any active status → cancelled (patient or doctor)
  approved → no_show (terminal)
```

**Terminal statuses** (cannot transition further): `rejected`, `completed`, `cancelled`, `no_show`

---

## 10. Working Hours & Queue Scheduling

**datetime mode:**

- Patient picks a date + time
- Server validates the time falls within a working shift
- No two active appointments at the same `(doctor, date, time)` slot

**queue mode:**

- Patient picks a date only
- Server assigns `queue_number` = (count of active appointments on that day) + 1
- `estimated_arrival_time` = first shift start time + (queue_number − 1) × `average_patient_duration_minutes`

---

## 11. Vacations

### GET `/doctor-console/vacations`

🔒 Requires: `doctor` or `secretary`

List all vacations for the doctor.

**Response 200:**

```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "doctor_id": 1,
      "start_date": "2026-08-01",
      "end_date": "2026-08-14",
      "reason": "Congé annuel",
      "status": "active",
      "created_at": "2026-07-01T10:00:00Z"
    }
  ]
}
```

---

### POST `/doctor-console/vacations/preview`

🔒 Requires: `doctor` or `secretary`

Preview which appointments will be cancelled before actually creating the vacation.

**Body:**

```json
{
  "start_date": "2026-08-01",
  "end_date": "2026-08-14",
  "reason": "Congé annuel"
}
```

**Response 200:**

```json
{
  "success": true,
  "data": {
    "affected_count": 3,
    "appointments": [
      { "id": 10, "patient_id": 4, "date": "2026-08-05", "status": "pending" },
      { "id": 11, "patient_id": 5, "date": "2026-08-07", "status": "approved" }
    ]
  }
}
```

---

### POST `/doctor-console/vacations`

🔒 Requires: `doctor` or `secretary`

Create a vacation block. All active appointments in the range are immediately cancelled and patients are notified.

**Body:** Same as preview.

**Response 201:** Vacation object.

> ⚠️ Cancellation is permanent. Cancelling the vacation later does NOT restore cancelled appointments.

---

### POST `/doctor-console/vacations/:id/cancel`

🔒 Requires: `doctor` or `secretary`

Cancel an active vacation block. Does NOT restore appointments.

**Response 200:** Updated vacation with `status: "cancelled"`.

---

## 12. Follow-ups

### GET `/doctor-console/follow-ups`

🔒 Requires: `doctor` or `secretary`

List follow-ups (paginated).

**Query params:** `page`, `limit`, `status` (`open`, `reserved`, `completed`, `cancelled`)

**Response 200 (paginated):**

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": 1,
        "doctor_id": 1,
        "patient_id": 4,
        "appointment_id": 10,
        "reserved_appointment_id": null,
        "title": "Suivi post-consultation",
        "note": "Vérifier la tension artérielle.",
        "status": "open",
        "next_follow_up_date": "2026-08-03",
        "created_by": 2,
        "created_at": "2026-07-03T09:00:00Z",
        "updated_at": "2026-07-03T09:00:00Z"
      }
    ],
    "total": 5,
    "page": 1,
    "limit": 20
  }
}
```

---

### GET `/doctor-console/follow-ups/:id`

🔒 Requires: `doctor` or `secretary`

Get a single follow-up.

**Response 200:** Follow-up object.

---

### POST `/doctor-console/follow-ups`

🔒 Requires: `doctor` or `secretary`

Create a follow-up for a patient.

**Body:**

```json
{
  "patient_id": 4,
  "appointment_id": 10,
  "title": "Suivi post-consultation",
  "note": "Vérifier la tension artérielle.",
  "next_follow_up_date": "2026-08-03"
}
```

| Field                 | Required                         |
| --------------------- | -------------------------------- |
| `patient_id`          | Yes                              |
| `appointment_id`      | No (links to source appointment) |
| `title`               | Yes (min 2 chars)                |
| `note`                | No                               |
| `next_follow_up_date` | No (`YYYY-MM-DD`)                |

**Response 201:** Follow-up object.

---

### PUT `/doctor-console/follow-ups/:id`

🔒 Requires: `doctor` or `secretary`

Update a follow-up. All fields optional.

**Body:**

```json
{
  "title": "Updated title",
  "note": "New note",
  "next_follow_up_date": "2026-09-01"
}
```

Pass `"next_follow_up_date": ""` (empty string) to clear the date.

**Response 200:** Updated follow-up object.

---

### POST `/doctor-console/follow-ups/:id/reserve-appointment`

🔒 Requires: `doctor` or `secretary`

Book an appointment for the follow-up patient using the full validation engine (shifts, capacity, conflicts). Sets status to `reserved` and links `reserved_appointment_id`.

**Body:**

```json
{
  "date": "2026-08-03",
  "time": "10:00"
}
```

`time` only for datetime mode.

**Response 200:** Updated follow-up object with `reserved_appointment_id` set.

---

### POST `/doctor-console/follow-ups/:id/complete`

🔒 Requires: `doctor` or `secretary`

Mark follow-up as completed.

**Response 200:** Updated follow-up with `status: "completed"`.

---

### POST `/doctor-console/follow-ups/:id/cancel`

🔒 Requires: `doctor` or `secretary`

Cancel a follow-up.

**Response 200:** Updated follow-up with `status: "cancelled"`.

---

## 13. Subscriptions

### GET `/doctor-console/subscription`

🔒 Requires: `doctor`

Get the doctor's current active subscription.

**Response 200:**

```json
{
  "success": true,
  "data": {
    "id": 1,
    "doctor_id": 1,
    "plan_id": 2,
    "start_date": "2026-07-01",
    "end_date": "2026-07-31",
    "status": "active"
  }
}
```

**Errors:** `404` no active subscription.

---

### GET `/admin/subscription-plans`

🔒 Requires: `admin`

List all subscription plans.

**Response 200:**

```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "name": "Free Trial",
      "price": 0,
      "duration_days": 14,
      "features": "{\"max_appointments\":10}",
      "is_active": true
    }
  ]
}
```

---

### POST `/admin/subscription-plans`

🔒 Requires: `admin`

**Body:**

```json
{
  "name": "Pro",
  "price": 5000,
  "duration_days": 30,
  "features": "{\"analytics\":true,\"priority_support\":true}"
}
```

**Response 201:** Plan object.

---

### PUT `/admin/subscription-plans/:id`

🔒 Requires: `admin`

Update a plan. All fields optional.

**Body:**

```json
{
  "price": 4500,
  "is_active": false
}
```

**Response 200:** Updated plan object.

---

### POST `/admin/doctors/:id/subscription`

🔒 Requires: `admin`

Assign a subscription to a doctor.

**Body:**

```json
{
  "plan_id": 2,
  "start_date": "2026-07-01"
}
```

`end_date` is calculated automatically from the plan's `duration_days`.

**Response 201:** Subscription object.

---

## 14. Notifications

### POST `/notifications/device-token`

🔒 Requires: any authenticated user

Register a push notification device token.

**Body:**

```json
{
  "token": "ExponentPushToken[xxx]",
  "platform": "ios"
}
```

`platform`: `ios`, `android`, or `web`.

**Response 201:**

```json
{ "success": true, "data": { "message": "token registered" } }
```

---

### GET `/notifications`

🔒 Requires: any authenticated user

List the user's notifications (paginated, newest first).

**Query params:** `page`, `limit`

**Response 200 (paginated):**

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": 5,
        "type": "appointment_approved",
        "title": "Rendez-vous confirmé",
        "body": "Votre rendez-vous du 2026-08-15 à 10:00 a été confirmé.",
        "data": "{\"appointment_id\":10}",
        "read_at": null,
        "created_at": "2026-07-03T09:30:00Z"
      }
    ],
    "total": 8,
    "page": 1,
    "limit": 20
  }
}
```

---

### POST `/notifications/:id/read`

🔒 Requires: any authenticated user

Mark a single notification as read.

**Response 200:**

```json
{ "success": true, "data": { "message": "marked as read" } }
```

---

### POST `/notifications/read-all`

🔒 Requires: any authenticated user

Mark all the user's notifications as read.

**Response 200:**

```json
{ "success": true, "data": { "message": "all marked as read" } }
```

---

## 15. Notification Event Types

These are the `type` values that appear in notification records:

| Type                             | Triggered when                               |
| -------------------------------- | -------------------------------------------- |
| `appointment_requested`          | Patient books an appointment                 |
| `appointment_approved`           | Doctor approves                              |
| `appointment_rejected`           | Doctor rejects                               |
| `appointment_rescheduled`        | Doctor proposes reschedule                   |
| `appointment_cancelled`          | Either side cancels                          |
| `appointment_ready`              | Doctor sends "ready" signal                  |
| `reschedule_requested`           | Patient requests a reschedule                |
| `vacation_appointment_cancelled` | Vacation created, appointment auto-cancelled |
| `follow_up_created`              | Doctor creates a follow-up                   |
| `follow_up_reserved`             | Follow-up appointment is booked              |

---

## 16. Subscription Gate

- Doctors without an active subscription do **not** appear in the marketplace (`GET /doctors`)
- Patients cannot book with a doctor who has no active subscription (`POST /appointments/request` → `400`)
- The subscription check in both cases uses a raw subquery — the subscriptions package is never a direct dependency

---

## 17. Demo Accounts (development only)

Seeded by `make seed` when `APP_ENV=development`. All passwords: `password`

| Email                     | Role      |
| ------------------------- | --------- |
| `admin@rendezvous.dz`     | admin     |
| `doctor@rendezvous.dz`    | doctor    |
| `secretary@rendezvous.dz` | secretary |
| `patient@rendezvous.dz`   | patient   |

---

## 18. Error Reference

| Scenario                     | HTTP | `error` field                                 |
| ---------------------------- | ---- | --------------------------------------------- |
| Missing required field       | 400  | validation message                            |
| Email/phone already exists   | 409  | `email already exists`                        |
| Wrong credentials            | 401  | `invalid credentials`                         |
| Missing/expired access token | 401  | `missing or expired token`                    |
| Wrong role for route         | 403  | `forbidden`                                   |
| Resource not found           | 404  | `... not found`                               |
| Appointment slot conflict    | 400  | `time slot already booked`                    |
| Outside working hours        | 400  | `time not within working hours`               |
| Doctor has no subscription   | 400  | `doctor has no active subscription`           |
| Doctor on vacation           | 400  | `doctor is on vacation on this date`          |
| Queue full                   | 400  | `queue is full for this date`                 |
| Already reviewed             | 400  | `you have already reviewed this appointment`  |
| Appointment not completed    | 400  | `you can only review a completed appointment` |

---

## 19. CORS & Cookies

The API is configured for cross-origin requests from the frontend.

**Allowed origins** (set in `.env`):

```
ALLOWED_ORIGINS=http://localhost:3000,http://localhost:8081
```

**Cookie settings:**

| Env var            | Default | Production          |
| ------------------ | ------- | ------------------- |
| `COOKIE_SECURE`    | `false` | `true` (HTTPS only) |
| `COOKIE_SAME_SITE` | `lax`   | `lax` or `strict`   |

The web app must use `credentials: 'include'` (Axios: `withCredentials: true`). The mobile app must use a cookie-capable HTTP client (e.g., `axios` with a cookie jar, or `fetch` with `credentials: 'include'` on a web view).

---

## 20. Health Check

### GET `/health`

No auth required.

**Response 200:**

```json
{ "success": true, "service": "rendez-vous-api" }
```

---

## 21. Patient — Medical Profile

### GET `/patient/medical-profile`

🔒 Requires: `patient`

Returns the patient's medical profile. Never returns `404` — if no profile has been saved yet, returns an empty object.

**Response 200:**

```json
{
  "success": true,
  "data": {
    "id": 1,
    "patient_id": 4,
    "blood_type": "A+",
    "allergies": "Penicillin",
    "chronic_conditions": "Hypertension",
    "current_medications": "Amlodipine 5mg",
    "emergency_contact_name": "Fatima Hamidi",
    "emergency_contact_phone": "+213555000111",
    "created_at": "2026-07-01T10:00:00Z",
    "updated_at": "2026-07-03T08:00:00Z"
  }
}
```

If no profile exists yet: `"data": {}`.

---

### PUT `/patient/medical-profile`

🔒 Requires: `patient`

Create or update the medical profile (upsert). All fields are optional — omitted fields are left unchanged.

**Body:**

```json
{
  "blood_type": "A+",
  "allergies": "Penicillin, Aspirin",
  "chronic_conditions": "Hypertension",
  "current_medications": "Amlodipine 5mg",
  "emergency_contact_name": "Fatima Hamidi",
  "emergency_contact_phone": "+213555000111"
}
```

| Field                     | Required | Notes                  |
| ------------------------- | -------- | ---------------------- |
| `blood_type`              | No       | e.g. `A+`, `O-`, `AB+` |
| `allergies`               | No       | Free text              |
| `chronic_conditions`      | No       | Free text              |
| `current_medications`     | No       | Free text              |
| `emergency_contact_name`  | No       | max 255 chars          |
| `emergency_contact_phone` | No       | max 20 chars           |

**Response 200:** Updated medical profile object.

---

## 22. Patient — Family Members

### GET `/patient/family-members`

🔒 Requires: `patient`

List the patient's saved family members.

**Response 200:**

```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "patient_id": 4,
      "full_name": "Karim Hamidi",
      "relation": "son",
      "date_of_birth": "2015-03-10",
      "gender": "male",
      "notes": null,
      "created_at": "2026-07-01T10:00:00Z",
      "updated_at": "2026-07-01T10:00:00Z"
    }
  ]
}
```

---

### POST `/patient/family-members`

🔒 Requires: `patient`

Add a new family member.

**Body:**

```json
{
  "full_name": "Karim Hamidi",
  "relation": "son",
  "date_of_birth": "2015-03-10",
  "gender": "male",
  "notes": "Has a nut allergy"
}
```

| Field           | Required | Notes                            |
| --------------- | -------- | -------------------------------- |
| `full_name`     | Yes      | min 2 chars                      |
| `relation`      | Yes      | e.g. `spouse`, `child`, `parent` |
| `date_of_birth` | No       | `YYYY-MM-DD`                     |
| `gender`        | No       | `male`, `female`, or `other`     |
| `notes`         | No       | Free text                        |

**Response 201:** Created family member object.

---

### DELETE `/patient/family-members/:id`

🔒 Requires: `patient`

Remove a family member (soft-delete).

**Response 200:**

```json
{ "success": true, "data": { "message": "family member removed" } }
```

**Errors:** `404` not found or not owned by this patient.

---

## 23. Available Slots (Public)

### GET `/doctors/:id/available-slots?date=YYYY-MM-DD`

Public — no authentication required.

Returns available appointment slots for a doctor on a given date. Behaviour depends on the doctor's `appointment_mode`.

**Query params:**

| Param  | Required | Description         |
| ------ | -------- | ------------------- |
| `date` | Yes      | `YYYY-MM-DD` format |

**Response 200 — `datetime` mode:**

```json
{
  "success": true,
  "data": {
    "mode": "datetime",
    "date": "2026-08-15",
    "available_slots": [
      "09:00",
      "09:30",
      "10:00",
      "10:30",
      "11:00",
      "14:00",
      "14:30"
    ]
  }
}
```

Slots are generated from the doctor's working shifts at intervals of `average_patient_duration_minutes` (default: 30 min). Already-booked slots are excluded.

**Response 200 — `queue` mode:**

```json
{
  "success": true,
  "data": {
    "mode": "queue",
    "date": "2026-08-15",
    "queue_info": {
      "capacity": 20,
      "current_count": 7,
      "available": true
    }
  }
}
```

`capacity: null` means unlimited queue.

**Errors:** `400` invalid date or doctor not active/verified, `404` doctor not found.

---

## 24. Patient — Request Reschedule

### POST `/appointments/:id/request-reschedule`

🔒 Requires: `patient`

Patient proposes a new date/time for their appointment (postpone). Allowed when status is `pending` or `approved`. Sets status to `rescheduled` with `reschedule_initiated_by: "patient"`.

The doctor can then accept it using the existing `POST /doctor-console/appointments/:id/approve` endpoint (which will adopt the proposed dates), or propose a counter-date using the `reschedule` endpoint.

**Body:**

```json
{
  "date": "2026-08-20",
  "time": "11:00"
}
```

| Field  | Required           | Notes                        |
| ------ | ------------------ | ---------------------------- |
| `date` | Yes                | `YYYY-MM-DD`                 |
| `time` | datetime mode only | `HH:MM`; omit for queue mode |

**Response 200:** Updated appointment object with `status: "rescheduled"` and `reschedule_initiated_by: "patient"`.

**Errors:** `400` invalid transition (already rescheduled/terminal), `403` not patient's appointment.

---

## 25. Patient — Share Consent

### POST `/appointments/:id/share-consent`

🔒 Requires: `patient`

Patient grants the doctor access to their medical profile for this appointment. Sets `consent_shared_at` on the appointment record.

No body required.

**Response 200:** Updated appointment object with `consent_shared_at` timestamp set.

**Errors:** `400` appointment is in a terminal status, `403` not patient's appointment.

---

## 26. Patient — Revoke Consent

### POST `/appointments/:id/revoke-consent`

🔒 Requires: `patient`

Revoke previously granted medical-record access for this appointment. Clears `consent_shared_at`, preventing the doctor from viewing the patient's profile and documents until consent is re-granted.

No body required.

**Response 200:** Updated appointment object with `consent_shared_at: null`.

**Errors:** `400` consent was never granted, `403` not patient's appointment.

---

## Doctor Console — Stats

### GET `/doctor-console/stats`

🔒 Requires: `doctor` or `secretary`

Returns aggregate appointment counts for the dashboard. All counts exclude cancelled/terminal appointments unless noted.

**Response 200:**

```json
{
  "success": true,
  "data": {
    "today_total": 8,
    "today_pending": 3,
    "today_approved": 5,
    "this_week_total": 34,
    "total_completed": 210
  }
}
```

| Field             | Description                                                  |
| ----------------- | ------------------------------------------------------------ |
| `today_total`     | Active appointments (pending + approved + rescheduled) today |
| `today_pending`   | Pending appointments today                                   |
| `today_approved`  | Approved appointments today                                  |
| `this_week_total` | Active appointments this calendar week (Mon–Sun)             |
| `total_completed` | All-time completed appointments                              |

---

## 27. Update Own Profile

### PUT `/me`

🔒 Requires: any authenticated user

Update the current user's profile. Accepts **`multipart/form-data`**. All fields are optional — send only the fields you want to change.

| Field        | Type   | Required | Rules                 |
| ------------ | ------ | -------- | --------------------- |
| `first_name` | string | No       | 2–100 chars           |
| `last_name`  | string | No       | 2–100 chars           |
| `email`      | string | No       | valid email           |
| `phone`      | string | No       | 9–20 chars            |
| `avatar`     | file   | No       | JPEG or PNG, max 5 MB |

**Response 200:** Updated user object. Includes `avatar_url` when set.

```json
{
  "success": true,
  "data": {
    "id": 4,
    "uuid": "...",
    "first_name": "Yacine",
    "last_name": "Hamidi",
    "email": "yacine@example.com",
    "role": "patient",
    "avatar_url": "http://192.168.1.250:8090/uploads/avatars/uuid.jpg"
  }
}
```

**Errors:** `400` unsupported file type, `409` email or phone already in use by another account.

---

## 28. Forgot Password

`POST /auth/forgot-password`

🔓 No auth required

Send a 6-digit reset code to the user's email. Rate-limited to one code per 60 seconds per email.

**Body:**

```json
{ "email": "user@example.com" }
```

**Response 200:**

```json
{ "success": true, "data": { "message": "Reset code sent" } }
```

**Errors:** `404` email not found, `429` rate limit exceeded.

---

## 29. Verify Reset Code

`POST /auth/verify-reset-code`

🔓 No auth required

Verify the 6-digit code received by email. Returns a short-lived (15-min) reset token.

**Body:**

```json
{ "email": "user@example.com", "code": "123456" }
```

**Response 200:**

```json
{ "success": true, "data": { "reset_token": "a3f9..." } }
```

**Errors:** `400` wrong or expired code.

---

## 30. Reset Password

`POST /auth/reset-password`

🔓 No auth required

Set a new password using the token from the previous step.

**Body:**

```json
{
  "reset_token": "a3f9...",
  "password": "newSecurePass1"
}
```

| Field         | Required | Rules       |
| ------------- | -------- | ----------- |
| `reset_token` | Yes      |             |
| `password`    | Yes      | min 8 chars |

**Response 200:**

```json
{ "success": true, "data": { "message": "Password updated" } }
```

**Errors:** `400` weak password, `401` invalid or expired token.

---

## 31. List Patient Medical Documents

`GET /patient/documents`

🔒 Requires: `patient` role

Returns all uploaded medical documents for the authenticated patient.

**Response 200:**

```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "name": "Radiographie thoracique",
      "file_url": "http://192.168.1.250:8090/uploads/documents/abc.pdf",
      "mime_type": "application/pdf",
      "size_bytes": 204800,
      "created_at": "2025-03-15T10:00:00Z"
    }
  ]
}
```

---

## 32. Upload Patient Medical Document

`POST /patient/documents`

🔒 Requires: `patient` role

Upload a medical document. Accepts `multipart/form-data`.

| Field  | Required | Notes                              |
| ------ | -------- | ---------------------------------- |
| `file` | Yes      | PDF, JPEG, PNG — max 10 MB         |
| `name` | No       | Display name; defaults to filename |

**Response 201:** Single document object (same shape as list item).

**Errors:** `400` unsupported file type, `413` file too large.

---

## 33. Delete Patient Medical Document

`DELETE /patient/documents/:id`

🔒 Requires: `patient` role. Must own the document.

**Response 200:**

```json
{ "success": true, "data": { "message": "Document deleted" } }
```

**Errors:** `403` not owner, `404` not found.

---

## 34. Doctor — View Patient Medical Profile (Consent Required)

`GET /doctor-console/patients/:patient_id/medical-profile`

🔒 Requires: `doctor` or `secretary` role + patient consent

Returns the patient's medical profile. Only available if the patient has called `POST /appointments/:id/share-consent` for at least one appointment with this doctor.

**Response 200:**

```json
{
  "success": true,
  "data": {
    "blood_type": "A+",
    "allergies": "Pénicilline",
    "chronic_conditions": "Hypertension",
    "current_medications": "Amlodipine 5mg",
    "emergency_contact_name": "Ahmed Benali",
    "emergency_contact_phone": "+213555000001"
  }
}
```

**Errors:** `403` no consent granted.

---

## 35. Doctor — View Patient Documents (Consent Required)

`GET /doctor-console/patients/:patient_id/documents`

🔒 Requires: `doctor` or `secretary` role + patient consent

Returns the patient's document list. Same shape as `GET /patient/documents`.

**Errors:** `403` no consent granted.

---

## Consent Visibility in Appointment Detail

The appointment response includes a `consent_granted` boolean so the frontend can show/hide the "View medical record" button:

```json
{
  "id": 12,
  "status": "approved",
  "consent_granted": true,
  ...
}
```

---

## 36. Change Password

`POST /auth/change-password`

🔒 Requires: any authenticated user

Change the current user's password. The current password must be correct.

**Body:**

```json
{
  "current_password": "oldSecret123",
  "new_password": "newSecret456"
}
```

| Field              | Required | Rules       |
| ------------------ | -------- | ----------- |
| `current_password` | Yes      |             |
| `new_password`     | Yes      | min 8 chars |

**Response 200:**

```json
{ "success": true, "data": { "message": "password updated" } }
```

**Errors:** `400` wrong current password or weak new password.

---

## 37. Admin — Doctor Management

All routes: 🔒 Requires `admin` role.

### PUT `/admin/doctors/:id/verify`

Approve a doctor's registration. Sets `is_verified = true` and `is_active = true`.

No body required.

**Response 200:** Updated doctor object.

**Errors:** `404` doctor not found.

---

### PUT `/admin/doctors/:id/reject`

Reject a doctor registration. Sets `is_verified = false` and `is_active = false` (removes from marketplace).

No body required.

**Response 200:** Updated doctor object.

---

### PUT `/admin/doctors/:id/activate`

Enable or disable a doctor account without changing verification status.

**Body:**

```json
{ "is_active": false }
```

**Response 200:** Updated doctor object.

---

## 38. Admin — Analytics

### GET `/admin/analytics`

🔒 Requires: `admin`

Returns platform-wide statistics.

**Response 200:**

```json
{
  "success": true,
  "data": {
    "users": {
      "total": 320,
      "patients": 280,
      "doctors": 35,
      "secretaries": 5
    },
    "doctors": {
      "total": 35,
      "active": 28,
      "verified": 30,
      "pending": 5
    },
    "appointments": {
      "total": 1540,
      "pending": 12,
      "approved": 45,
      "completed": 1320,
      "terminal": 163
    },
    "active_subscriptions": 28,
    "specialties": 22
  }
}
```

`terminal` includes cancelled, no_show, and rejected appointments.

---

## 39. Admin — Specialties

### POST `/admin/specialties`

🔒 Requires: `admin`

Create a new specialty.

**Body:**

```json
{
  "name": "Dermatologie",
  "name_ar": "الأمراض الجلدية",
  "description": "Spécialiste des maladies de la peau."
}
```

| Field         | Required | Rules         |
| ------------- | -------- | ------------- |
| `name`        | Yes      | 2–255 chars   |
| `name_ar`     | No       | max 255 chars |
| `description` | No       | free text     |

**Response 201:** Created specialty object.

---

### PUT `/admin/specialties/:id`

🔒 Requires: `admin`

Update a specialty. All fields optional.

**Body:**

```json
{
  "name": "Dermatologie",
  "name_ar": "الأمراض الجلدية"
}
```

**Response 200:** Updated specialty object.

**Errors:** `404` specialty not found.

---

## 40. Doctor Console — Manual Appointment Creation

### POST `/doctor-console/appointments/create`

🔒 Requires: `doctor` or `secretary`

Create an appointment directly for a patient (walk-in, phone booking, etc.). The appointment is created with status `approved` immediately — no pending/approval flow.

Working hours and slot conflict rules still apply. Subscription and active/verified checks are skipped since the doctor is already on console.

**Body:**

```json
{
  "patient_id": 4,
  "date": "2026-08-15",
  "time": "10:00",
  "notes": "Walk-in patient"
}
```

| Field        | Required               | Notes                          |
| ------------ | ---------------------- | ------------------------------ |
| `patient_id` | Yes                    | Must be an existing patient ID |
| `date`       | Yes                    | `YYYY-MM-DD`                   |
| `time`       | datetime mode only     | `HH:MM`                        |
| `notes`      | No                     |                                |

**Response 201:** Appointment object with `status: "approved"`.

**Errors:** `400` no working hours, slot conflict, queue full.

---

## 41. Doctor Console — Patient Search

### GET `/doctor-console/patients`

🔒 Requires: `doctor` or `secretary`

Search for registered patients by name. Used to find a patient when creating manual appointments or follow-ups.

**Query params:**

| Param   | Description                                    |
| ------- | ---------------------------------------------- |
| `name`  | Search by first name, last name, or full name  |
| `page`  | Default: 1                                     |
| `limit` | Default: 20, max: 100                          |

**Response 200 (paginated):**

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": 4,
        "first_name": "Yacine",
        "last_name": "Hamidi",
        "email": "yacine@example.com",
        "phone": "+213555123456"
      }
    ],
    "total": 1,
    "page": 1,
    "limit": 20
  }
}
```

---

## 42. Secretary Activity Log

Doctors can audit every mutating action their secretary performed on their behalf.

### GET `/doctor-console/secretary-logs`

🔒 Requires: `doctor`

Returns a paginated audit trail of secretary actions, newest first.

**Query params:**

| Param                | Description                                          |
| -------------------- | ---------------------------------------------------- |
| `secretary_user_id`  | Filter by a specific secretary's user ID             |
| `action`             | e.g. `appointment.approved`, `vacation.created`      |
| `entity_type`        | `appointment`, `vacation`, or `followup`             |
| `page`               | Default: 1                                           |
| `limit`              | Default: 20, max: 100                                |

**Response 200 (paginated):**

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": 1,
        "secretary_user_id": 3,
        "doctor_id": 1,
        "action": "appointment.approved",
        "entity_type": "appointment",
        "entity_id": 10,
        "detail": "",
        "created_at": "2026-07-05T14:22:00Z"
      }
    ],
    "total": 42,
    "page": 1,
    "limit": 20
  }
}
```

**Logged actions:**

| Action                    | Triggered by                                          |
| ------------------------- | ----------------------------------------------------- |
| `appointment.created`     | Secretary creates a manual (walk-in) booking          |
| `appointment.approved`    | Secretary approves a pending appointment              |
| `appointment.rejected`    | Secretary rejects — `detail` = reason                 |
| `appointment.rescheduled` | Secretary proposes reschedule — `detail` = date/time  |
| `appointment.completed`   | Secretary marks appointment completed                 |
| `appointment.no_show`     | Secretary marks patient as no-show                   |
| `appointment.cancelled`   | Secretary cancels an appointment                     |
| `appointment.send_ready`  | Secretary sends "ready" signal to patient             |
| `vacation.created`        | Secretary creates a vacation — `detail` = date range  |
| `vacation.cancelled`      | Secretary cancels a vacation block                   |
| `followup.created`        | Secretary creates a follow-up — `detail` = title      |
| `followup.updated`        | Secretary updates a follow-up                        |
| `followup.reserved`       | Secretary reserves a follow-up appointment           |
| `followup.completed`      | Secretary marks follow-up completed                  |
| `followup.cancelled`      | Secretary cancels a follow-up                        |

> Entries are written asynchronously (goroutine) and never block the originating request.

---
