package doctors

// DoctorByUserStore is the minimal doctor lookup auth needs after registration.
type DoctorByUserStore interface {
	FindByUserID(userID uint) (*Doctor, error)
}
