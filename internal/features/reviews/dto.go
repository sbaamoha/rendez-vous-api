package reviews

type CreateReviewReq struct {
	Rating  uint8   `json:"rating" binding:"required,min=1,max=5"`
	Comment *string `json:"comment"`
}

type ReviewResponse struct {
	ID        uint    `json:"id"`
	Rating    uint8   `json:"rating"`
	Comment   *string `json:"comment,omitempty"`
	CreatedAt string  `json:"created_at"`
	// Public reviews are anonymous — patient info is omitted
}
