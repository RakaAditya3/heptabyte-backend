package client_logo

type CreateClientLogoRequest struct {
	CompanyName string `json:"company_name" binding:"required"`
	LogoURL     string `json:"logo_url" binding:"required"`
}

type UpdateClientLogoRequest struct {
	CompanyName string `json:"company_name"`
	LogoURL     string `json:"logo_url"`
}
