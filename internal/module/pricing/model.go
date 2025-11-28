package pricing

type CreatePricingRequest struct {
	Title       string   `json:"title" binding:"required"`
	Price       int64    `json:"price" binding:"required"`
	Description string   `json:"description"`
	Badge       string   `json:"badge"`
	IsActive    bool     `json:"is_active"`
	Features    []string `json:"features"`
}

type UpdatePricingRequest struct {
	Title       string   `json:"title"`
	Price       int64    `json:"price"`
	Description string   `json:"description"`
	Badge       string   `json:"badge"`
	IsActive    bool     `json:"is_active"`
	Features    []string `json:"features"`
}
