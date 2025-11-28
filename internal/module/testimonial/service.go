package testimonial

import (
	"errors"
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Service interface {
	List() ([]database.Testimonial, error)
	ListFeatured() ([]database.Testimonial, error)
	GetByID(id uuid.UUID) (*database.Testimonial, error)
	Create(req CreateTestimonialRequest) (*database.Testimonial, error)
	Update(id uuid.UUID, req UpdateTestimonialRequest) (*database.Testimonial, error)
	Delete(id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService(r Repository) Service {
	return &service{repo: r}
}

func (s *service) List() ([]database.Testimonial, error) {
	return s.repo.List()
}

func (s *service) ListFeatured() ([]database.Testimonial, error) {
	return s.repo.ListFeatured()
}

func (s *service) GetByID(id uuid.UUID) (*database.Testimonial, error) {
	return s.repo.GetByID(id)
}

func (s *service) Create(req CreateTestimonialRequest) (*database.Testimonial, error) {

	if req.Rating < 1 || req.Rating > 5 {
		return nil, errors.New("rating must be between 1 and 5")
	}

	t := database.Testimonial{
		ClientName: req.ClientName,
		Company:    req.Company,
		PhotoURL:   req.PhotoURL,
		Message:    req.Message,
		Rating:     req.Rating,
		IsFeatured: req.IsFeatured,
	}

	if err := s.repo.Create(&t); err != nil {
		return nil, err
	}

	return &t, nil
}

func (s *service) Update(id uuid.UUID, req UpdateTestimonialRequest) (*database.Testimonial, error) {
	t, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.ClientName != "" {
		t.ClientName = req.ClientName
	}
	if req.Company != "" {
		t.Company = req.Company
	}
	if req.PhotoURL != "" {
		t.PhotoURL = req.PhotoURL
	}
	if req.Message != "" {
		t.Message = req.Message
	}
	if req.Rating != 0 {
		if req.Rating < 1 || req.Rating > 5 {
			return nil, errors.New("rating must be between 1 and 5")
		}
		t.Rating = req.Rating
	}

	t.IsFeatured = req.IsFeatured

	if err := s.repo.Update(t); err != nil {
		return nil, err
	}

	return t, nil
}

func (s *service) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}
