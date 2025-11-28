package project

type CreateProjectRequest struct {
	Title      string   `json:"title" binding:"required"`
	Slug       string   `json:"slug" binding:"required"`
	ShortDesc  string   `json:"short_description"`
	LongDesc   string   `json:"long_description"`
	Industry   string   `json:"industry"`
	WebsiteURL string   `json:"website_url"`
	IsFeatured bool     `json:"is_featured"`
	Images     []string `json:"images"`
	TechStack  []string `json:"tech_stack"`
}

type UpdateProjectRequest struct {
	Title      string   `json:"title"`
	Slug       string   `json:"slug"`
	ShortDesc  string   `json:"short_description"`
	LongDesc   string   `json:"long_description"`
	Industry   string   `json:"industry"`
	WebsiteURL string   `json:"website_url"`
	IsFeatured bool     `json:"is_featured"`
	Images     []string `json:"images"`
	TechStack  []string `json:"tech_stack"`
}
