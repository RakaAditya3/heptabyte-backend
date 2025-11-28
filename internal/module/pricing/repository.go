package pricing

import (
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Repository interface {
	List() ([]database.PricingPackage, error)
	GetByID(id uuid.UUID) (*database.PricingPackage, error)
	Create(pkg *database.PricingPackage) error
	Update(pkg *database.PricingPackage) error
	Delete(id uuid.UUID) error
}

type repo struct{}

func NewRepository() Repository {
	return &repo{}
}

func (r *repo) List() ([]database.PricingPackage, error) {
	var packages []database.PricingPackage
	err := database.DB.Preload("Features").Find(&packages).Error
	return packages, err
}

func (r *repo) GetByID(id uuid.UUID) (*database.PricingPackage, error) {
	var pkg database.PricingPackage
	err := database.DB.Preload("Features").First(&pkg, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &pkg, nil
}

func (r *repo) Create(pkg *database.PricingPackage) error {
	return database.DB.Create(pkg).Error
}

func (r *repo) Update(pkg *database.PricingPackage) error {
	return database.DB.Save(pkg).Error
}

func (r *repo) Delete(id uuid.UUID) error {
	return database.DB.Where("id = ?", id).Delete(&database.PricingPackage{}).Error
}
