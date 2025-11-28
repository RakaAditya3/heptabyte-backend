package team_portfolio

type CreatePortfolioRequest struct {
	MemberID    string `json:"member_id" binding:"required"`
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	ProjectURL  string `json:"project_url"`
	ImageURL    string `json:"image_url"`
}

type UpdatePortfolioRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	ProjectURL  string `json:"project_url"`
	ImageURL    string `json:"image_url"`
}
