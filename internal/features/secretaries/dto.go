package secretaries

type CreateRequest struct {
	FirstName string  `json:"first_name" binding:"required,min=2,max=100"`
	LastName  string  `json:"last_name" binding:"required,min=2,max=100"`
	Email     *string `json:"email" binding:"omitempty,email"`
	Phone     *string `json:"phone" binding:"omitempty,min=9,max=20"`
	Password  string  `json:"password" binding:"required,min=8"`
}

type SecretaryListItem struct {
	ID        uint    `json:"id"`
	UserID    uint    `json:"user_id"`
	DoctorID  uint    `json:"doctor_id"`
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	Email     *string `json:"email,omitempty"`
	Phone     *string `json:"phone,omitempty"`
}
