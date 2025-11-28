package client_logo

import (
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Service interface {
	List() ([]database.ClientLogo, error)
	GetByID(id uuid.UUID) (*database.ClientLogo, error)
	Create(req CreateClientLogoRequest) (*database.ClientLogo, error)
	Update(id uuid.UUID, req UpdateClientLogoRequest) (*database.ClientLogo, error)
	Delete(id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService(r Repository) Service {
	return &service{repo: r}
}

func (s *service) List() ([]database.ClientLogo, error) {
	return s.repo.List()
}

func (s *service) GetByID(id uuid.UUID) (*database.ClientLogo, error) {
	return s.repo.GetByID(id)
}

func (s *service) Create(req CreateClientLogoRequest) (*database.ClientLogo, error) {
	logo := database.ClientLogo{
		CompanyName: req.CompanyName,
		LogoURL:     req.LogoURL,
	}

	if err := s.repo.Create(&logo); err != nil {
		return nil, err
	}

	return &logo, nil
}

func (s *service) Update(id uuid.UUID, req UpdateClientLogoRequest) (*database.ClientLogo, error) {
	logo, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.CompanyName != "" {
		logo.CompanyName = req.CompanyName
	}
	if req.LogoURL != "" {
		logo.LogoURL = req.LogoURL
	}

	if err := s.repo.Update(logo); err != nil {
		return nil, err
	}

	return logo, nil
}

func (s *service) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}
