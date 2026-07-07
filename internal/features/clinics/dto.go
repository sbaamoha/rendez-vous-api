package clinics

type UpsertRequest struct {
	Name      string   `json:"name" binding:"required,min=2,max=255"`
	Address   *string  `json:"address"`
	Phone     *string  `json:"phone"`
	WilayaID  *uint    `json:"wilaya_id"`
	CommuneID *uint    `json:"commune_id"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

type ClinicResponse struct {
	ID        uint     `json:"id"`
	Name      string   `json:"name"`
	Address   *string  `json:"address,omitempty"`
	Phone     *string  `json:"phone,omitempty"`
	WilayaID  *uint    `json:"wilaya_id,omitempty"`
	CommuneID *uint    `json:"commune_id,omitempty"`
	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`
	PhotoURL  *string  `json:"photo_url,omitempty"`
}

func ToResponse(c *Clinic) ClinicResponse {
	return ClinicResponse{
		ID:        c.ID,
		Name:      c.Name,
		Address:   c.Address,
		Phone:     c.Phone,
		WilayaID:  c.WilayaID,
		CommuneID: c.CommuneID,
		Latitude:  c.Latitude,
		Longitude: c.Longitude,
		PhotoURL:  c.PhotoURL,
	}
}

type AdminClinicDoctor struct {
	ID            uint   `json:"id"`
	DisplayName   string `json:"display_name"`
	Specialty     string `json:"specialty,omitempty"`
	SpecialtyAr   string `json:"specialty_ar,omitempty"`
	IsActive      bool   `json:"is_active"`
	IsVerified    bool   `json:"is_verified"`
}

type AdminClinicSummary struct {
	ID          uint     `json:"id"`
	Name        string   `json:"name"`
	Address     *string  `json:"address,omitempty"`
	Phone       *string  `json:"phone,omitempty"`
	WilayaID    *uint    `json:"wilaya_id,omitempty"`
	WilayaName  *string  `json:"wilaya_name,omitempty"`
	CommuneID   *uint    `json:"commune_id,omitempty"`
	CommuneName *string  `json:"commune_name,omitempty"`
	Latitude    *float64 `json:"latitude,omitempty"`
	Longitude   *float64 `json:"longitude,omitempty"`
	PhotoURL    *string  `json:"photo_url,omitempty"`
	DoctorCount int64    `json:"doctor_count"`
}

type AdminClinicDetail struct {
	AdminClinicSummary
	Doctors []AdminClinicDoctor `json:"doctors"`
}
