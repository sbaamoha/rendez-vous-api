package specialties

type CreateSpecialtyReq struct {
	Name        string  `json:"name" binding:"required,min=2,max=255"`
	NameAr      string  `json:"name_ar" binding:"omitempty,max=255"`
	Description *string `json:"description"`
}

type UpdateSpecialtyReq struct {
	Name        *string `json:"name" binding:"omitempty,min=2,max=255"`
	NameAr      *string `json:"name_ar" binding:"omitempty,max=255"`
	Description *string `json:"description"`
}
