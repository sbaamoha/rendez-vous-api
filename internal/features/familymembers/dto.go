package familymembers

type CreateReq struct {
	FullName    string  `json:"full_name"    binding:"required,min=2,max=255"`
	Relation    string  `json:"relation"     binding:"required,min=1,max=50"`
	DateOfBirth *string `json:"date_of_birth" binding:"omitempty"`
	Gender      *string `json:"gender"       binding:"omitempty,oneof=male female other"`
	Notes       *string `json:"notes"        binding:"omitempty"`
}
