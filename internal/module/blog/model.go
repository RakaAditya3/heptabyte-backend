package blog

type CreateBlogRequest struct {
	Title     string `json:"title" binding:"required"`
	Slug      string `json:"slug" binding:"required"`
	Content   string `json:"content" binding:"required"`
	BannerURL string `json:"banner_url"`
	AuthorID  string `json:"author_id"`
}

type UpdateBlogRequest struct {
	Title     string `json:"title"`
	Slug      string `json:"slug"`
	Content   string `json:"content"`
	BannerURL string `json:"banner_url"`
	AuthorID  string `json:"author_id"`
}
