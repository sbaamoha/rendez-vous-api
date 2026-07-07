package chronicdiseases

type CreateChronicDiseaseReq struct {
	Name        string  `json:"name" binding:"required,min=2,max=200"`
	NameAr      string  `json:"name_ar" binding:"omitempty,max=200"`
	Description *string `json:"description"`
}

type UpdateChronicDiseaseReq struct {
	Name        string  `json:"name" binding:"required,min=2,max=200"`
	NameAr      string  `json:"name_ar" binding:"omitempty,max=200"`
	Description *string `json:"description"`
}
