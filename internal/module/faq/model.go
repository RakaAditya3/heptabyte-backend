package faq

type CreateFAQRequest struct {
	Question string `json:"question" binding:"required"`
	Answer   string `json:"answer" binding:"required"`
}

type UpdateFAQRequest struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}
