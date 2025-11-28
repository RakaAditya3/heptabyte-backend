package pricing

import (
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Service interface {
	List() ([]database.PricingPackage, error)
	GetByID(id uuid.UUID) (*database.PricingPackage, error)
	Create(req CreatePricingRequest) (*database.PricingPackage, error)
	Update(id uuid.UUID, req UpdatePricingRequest) (*database.PricingPackage, error)
	Delete(id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService(r Repository) Service {
	return &service{repo: r}
}

func (s *service) List() ([]database.PricingPackage, error) {
	return s.repo.List()
}

func (s *service) GetByID(id uuid.UUID) (*database.PricingPackage, error) {
	return s.repo.GetByID(id)
}

func (s *service) Create(req CreatePricingRequest) (*database.PricingPackage, error) {
	pkg := database.PricingPackage{
		Title:       req.Title,
		Price:       req.Price,
		Description: req.Description,
		Badge:       req.Badge,
		IsActive:    req.IsActive,
	}

	// create package first
	if err := s.repo.Create(&pkg); err != nil {
		return nil, err
	}

	// features
	for _, f := range req.Features {
		feat := database.PricingFeature{
			PackageID: pkg.ID,
			Feature:   f,
		}
		database.DB.Create(&feat)
	}

	return &pkg, nil
}

func (s *service) Update(id uuid.UUID, req UpdatePricingRequest) (*database.PricingPackage, error) {
	pkg, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Title != "" {
		pkg.Title = req.Title
	}
	if req.Price != 0 {
		pkg.Price = req.Price
	}
	if req.Description != "" {
		pkg.Description = req.Description
	}
	if req.Badge != "" {
		pkg.Badge = req.Badge
	}

	pkg.IsActive = req.IsActive

	if err := s.repo.Update(pkg); err != nil {
		return nil, err
	}

	if req.Features != nil {
		database.DB.Where("package_id = ?", pkg.ID).Delete(&database.PricingFeature{})
		for _, f := range req.Features {
			feat := database.PricingFeature{
				PackageID: pkg.ID,
				Feature:   f,
			}
			database.DB.Create(&feat)
		}
	}

	return pkg, nil
}

func (s *service) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}
