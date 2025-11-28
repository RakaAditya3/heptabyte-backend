package faq

import (
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Service interface {
	List() ([]database.FAQ, error)
	GetByID(id uuid.UUID) (*database.FAQ, error)
	Create(req CreateFAQRequest) (*database.FAQ, error)
	Update(id uuid.UUID, req UpdateFAQRequest) (*database.FAQ, error)
	Delete(id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService(r Repository) Service {
	return &service{repo: r}
}

func (s *service) List() ([]database.FAQ, error) {
	return s.repo.List()
}

func (s *service) GetByID(id uuid.UUID) (*database.FAQ, error) {
	return s.repo.GetByID(id)
}

func (s *service) Create(req CreateFAQRequest) (*database.FAQ, error) {
	f := database.FAQ{
		Question: req.Question,
		Answer:   req.Answer,
	}

	if err := s.repo.Create(&f); err != nil {
		return nil, err
	}

	return &f, nil
}

func (s *service) Update(id uuid.UUID, req UpdateFAQRequest) (*database.FAQ, error) {
	f, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Question != "" {
		f.Question = req.Question
	}
	if req.Answer != "" {
		f.Answer = req.Answer
	}

	if err := s.repo.Update(f); err != nil {
		return nil, err
	}

	return f, nil
}

func (s *service) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}
