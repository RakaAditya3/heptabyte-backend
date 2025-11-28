package team

type CreateTeamMemberRequest struct {
	Name      string `json:"name" binding:"required"`
	Slug      string `json:"slug" binding:"required"`
	Role      string `json:"role" binding:"required"`
	Division  string `json:"division"`
	AvatarURL string `json:"avatar_url"`
	Bio       string `json:"bio"`
}

type UpdateTeamMemberRequest struct {
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	Role      string `json:"role"`
	Division  string `json:"division"`
	AvatarURL string `json:"avatar_url"`
	Bio       string `json:"bio"`
}
