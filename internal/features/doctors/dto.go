package doctors

type Filters struct {
	Name            string
	SpecialtyID     uint
	WilayaID        uint
	CommuneID       uint
	AppointmentMode string
	Page            int
	Limit           int
}

type UpdateProfileRequest struct {
	DisplayName                   string   `json:"display_name" binding:"omitempty,max=255"`
	Bio                           *string  `json:"bio"`
	ConsultationPrice             *float64 `json:"consultation_price" binding:"omitempty,min=0"`
	AppointmentMode               string   `json:"appointment_mode" binding:"omitempty,oneof=datetime queue"`
	QueueCapacity                 *int     `json:"queue_capacity" binding:"omitempty,min=1"`
	AveragePatientDurationMinutes *int     `json:"average_patient_duration_minutes" binding:"omitempty,min=1"`
	SpecialtyID                   *uint    `json:"specialty_id"`
}

type SpecialtyRef struct {
	ID     uint   `json:"id"`
	Name   string `json:"name"`
	NameAr string `json:"name_ar"`
}

type ClinicRef struct {
	ID                  uint     `json:"id"`
	Name                string   `json:"name"`
	Address             *string  `json:"address,omitempty"`
	Phone               *string  `json:"phone,omitempty"`
	PhotoURL            *string  `json:"photo_url,omitempty"`
	WilayaID            *uint    `json:"wilaya_id,omitempty"`
	WilayaName          *string  `json:"wilaya_name,omitempty"`
	CommuneID           *uint    `json:"commune_id,omitempty"`
	CommuneName         *string  `json:"commune_name,omitempty"`
	Latitude            *float64 `json:"latitude,omitempty"`
	Longitude           *float64 `json:"longitude,omitempty"`
	AverageRating       *float64 `json:"average_rating,omitempty"`
	ReviewCount         *int     `json:"review_count,omitempty"`
}

type ServiceRef struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type DoctorPublicResponse struct {
	ID                            uint          `json:"id"`
	DisplayName                   string        `json:"display_name"`
	FirstName                     string        `json:"first_name"`
	LastName                      string        `json:"last_name"`
	AvatarURL                     *string       `json:"avatar_url,omitempty"`
	Bio                           *string       `json:"bio,omitempty"`
	ConsultationPrice             *float64      `json:"consultation_price,omitempty"`
	AppointmentMode               string        `json:"appointment_mode"`
	QueueCapacity                 *int          `json:"queue_capacity,omitempty"`
	AveragePatientDurationMinutes *int          `json:"average_patient_duration_minutes,omitempty"`
	AverageRating                 *float64      `json:"average_rating,omitempty"`
	ReviewCount                   *int          `json:"review_count,omitempty"`
	IsOnVacation                  bool          `json:"is_on_vacation"`
	VacationUntil                 *string       `json:"vacation_until,omitempty"`
	Skills                        []string      `json:"skills,omitempty"`
	Services                      []ServiceRef  `json:"services,omitempty"`
	Specialty                     *SpecialtyRef `json:"specialty"`
	Clinic                        *ClinicRef    `json:"clinic,omitempty"`
}

type DoctorConsoleResponse struct {
	ID                            uint          `json:"id"`
	UserID                        uint          `json:"user_id"`
	DisplayName                   string        `json:"display_name"`
	Bio                           *string       `json:"bio,omitempty"`
	ConsultationPrice             *float64      `json:"consultation_price,omitempty"`
	AppointmentMode               string        `json:"appointment_mode"`
	QueueCapacity                 *int          `json:"queue_capacity,omitempty"`
	AveragePatientDurationMinutes *int          `json:"average_patient_duration_minutes,omitempty"`
	SpecialtyID                   *uint         `json:"specialty_id,omitempty"`
	ClinicID                      *uint         `json:"clinic_id,omitempty"`
	IsActive                      bool          `json:"is_active"`
	IsVerified                    bool          `json:"is_verified"`
	Specialty                     *SpecialtyRef `json:"specialty,omitempty"`
	Clinic                        *ClinicRef    `json:"clinic,omitempty"`
}

type AdminDoctorDetailResponse struct {
	DoctorConsoleResponse
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	Email     *string `json:"email,omitempty"`
	Phone     *string `json:"phone,omitempty"`
}
