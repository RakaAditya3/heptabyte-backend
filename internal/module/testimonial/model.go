package testimonial

type CreateTestimonialRequest struct {
	ClientName string `json:"client_name" binding:"required"`
	Company    string `json:"company"`
	PhotoURL   string `json:"photo_url"`
	Message    string `json:"message" binding:"required"`
	Rating     int    `json:"rating" binding:"required"`
	IsFeatured bool   `json:"is_featured"`
}

type UpdateTestimonialRequest struct {
	ClientName string `json:"client_name"`
	Company    string `json:"company"`
	PhotoURL   string `json:"photo_url"`
	Message    string `json:"message"`
	Rating     int    `json:"rating"`
	IsFeatured bool   `json:"is_featured"`
}
