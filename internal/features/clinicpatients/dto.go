package clinicpatients

type CreateRequest struct {
	FirstName   string  `json:"first_name" binding:"required"`
	LastName    string  `json:"last_name" binding:"required"`
	Phone       string  `json:"phone" binding:"required"`
	Email       *string `json:"email"`
	DateOfBirth *string `json:"date_of_birth"`
	Notes       *string `json:"notes"`
}

type UpdateRequest struct {
	FirstName   string  `json:"first_name" binding:"required"`
	LastName    string  `json:"last_name" binding:"required"`
	Phone       string  `json:"phone" binding:"required"`
	Email       *string `json:"email"`
	DateOfBirth *string `json:"date_of_birth"`
	Notes       *string `json:"notes"`
}

type OfflinePatientInline struct {
	FirstName   string  `json:"first_name" binding:"required"`
	LastName    string  `json:"last_name" binding:"required"`
	Phone       string  `json:"phone" binding:"required"`
	Email       *string `json:"email"`
	DateOfBirth *string `json:"date_of_birth"`
	Notes       *string `json:"notes"`
}

type Response struct {
	ID              uint    `json:"id"`
	ClinicID        uint    `json:"clinic_id"`
	UserID          *uint   `json:"user_id,omitempty"`
	FirstName       string  `json:"first_name"`
	LastName        string  `json:"last_name"`
	Phone           *string `json:"phone,omitempty"`
	Email           *string `json:"email,omitempty"`
	DateOfBirth     *string `json:"date_of_birth,omitempty"`
	Notes           *string `json:"notes,omitempty"`
	Linked          bool    `json:"linked"`
	AppointmentCount int64  `json:"appointment_count,omitempty"`
}

func ToResponse(cp *ClinicPatient, appointmentCount int64) Response {
	return Response{
		ID:               cp.ID,
		ClinicID:         cp.ClinicID,
		UserID:           cp.UserID,
		FirstName:        cp.FirstName,
		LastName:         cp.LastName,
		Phone:            cp.Phone,
		Email:            cp.Email,
		DateOfBirth:      cp.DateOfBirth,
		Notes:            cp.Notes,
		Linked:           cp.UserID != nil,
		AppointmentCount: appointmentCount,
	}
}
