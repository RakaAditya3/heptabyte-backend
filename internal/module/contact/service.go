package contact

import (
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Service interface {
	List() ([]database.ContactMessage, error)
	GetByID(id uuid.UUID) (*database.ContactMessage, error)
	Create(req CreateContactMessageRequest) (*database.ContactMessage, error)
	Delete(id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService(r Repository) Service {
	return &service{repo: r}
}

func (s *service) List() ([]database.ContactMessage, error) {
	return s.repo.List()
}

func (s *service) GetByID(id uuid.UUID) (*database.ContactMessage, error) {
	return s.repo.GetByID(id)
}

func (s *service) Create(req CreateContactMessageRequest) (*database.ContactMessage, error) {
	msg := database.ContactMessage{
		Name:    req.Name,
		Email:   req.Email,
		Message: req.Message,
	}

	if err := s.repo.Create(&msg); err != nil {
		return nil, err
	}

	return &msg, nil
}

func (s *service) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}
