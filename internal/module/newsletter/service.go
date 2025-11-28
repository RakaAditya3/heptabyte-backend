package newsletter

import (
	"errors"
	"novalux-backend/internal/database"
	"strings"

	"github.com/google/uuid"
)

type Service interface {
	List() ([]database.NewsletterSubscriber, error)
	GetByID(id uuid.UUID) (*database.NewsletterSubscriber, error)
	Create(req CreateSubscriberRequest) (*database.NewsletterSubscriber, error)
	Delete(id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService(r Repository) Service {
	return &service{repo: r}
}

func (s *service) List() ([]database.NewsletterSubscriber, error) {
	return s.repo.List()
}

func (s *service) GetByID(id uuid.UUID) (*database.NewsletterSubscriber, error) {
	return s.repo.GetByID(id)
}

func (s *service) Create(req CreateSubscriberRequest) (*database.NewsletterSubscriber, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !strings.Contains(email, "@") {
		return nil, errors.New("invalid email")
	}

	sub := database.NewsletterSubscriber{
		Email: email,
	}

	if err := s.repo.Create(&sub); err != nil {
		return nil, err
	}

	return &sub, nil
}

func (s *service) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}
