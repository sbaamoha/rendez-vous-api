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
	}
}
