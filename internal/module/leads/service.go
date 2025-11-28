package leads

import (
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Service interface {
	List() ([]database.Lead, error)
	GetByID(id uuid.UUID) (*database.Lead, error)
	Create(req CreateLeadRequest) (*database.Lead, error)
	Update(id uuid.UUID, req UpdateLeadRequest) (*database.Lead, error)
	Delete(id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService(r Repository) Service {
	return &service{repo: r}
}

func (s *service) List() ([]database.Lead, error) {
	return s.repo.List()
}

func (s *service) GetByID(id uuid.UUID) (*database.Lead, error) {
	return s.repo.GetByID(id)
}

func (s *service) Create(req CreateLeadRequest) (*database.Lead, error) {
	lead := database.Lead{
		Name:     req.Name,
		Email:    req.Email,
		Phone:    req.Phone,
		Interest: req.Interest,
		Message:  req.Message,
	}

	if err := s.repo.Create(&lead); err != nil {
		return nil, err
	}

	return &lead, nil
}

func (s *service) Update(id uuid.UUID, req UpdateLeadRequest) (*database.Lead, error) {
	lead, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		lead.Name = req.Name
	}
	if req.Email != "" {
		lead.Email = req.Email
	}
	if req.Phone != "" {
		lead.Phone = req.Phone
	}
	if req.Interest != "" {
		lead.Interest = req.Interest
	}
	if req.Message != "" {
		lead.Message = req.Message
	}

	if err := s.repo.Update(lead); err != nil {
		return nil, err
	}

	return lead, nil
}

func (s *service) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}
