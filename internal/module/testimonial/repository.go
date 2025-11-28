package testimonial

import (
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Repository interface {
	List() ([]database.Testimonial, error)
	ListFeatured() ([]database.Testimonial, error)
	GetByID(id uuid.UUID) (*database.Testimonial, error)
	Create(t *database.Testimonial) error
	Update(t *database.Testimonial) error
	Delete(id uuid.UUID) error
}

type repo struct{}

func NewRepository() Repository {
	return &repo{}
}

func (r *repo) List() ([]database.Testimonial, error) {
	var list []database.Testimonial
	err := database.DB.Order("created_at desc").Find(&list).Error
	return list, err
}

func (r *repo) ListFeatured() ([]database.Testimonial, error) {
	var list []database.Testimonial
	err := database.DB.
		Where("is_featured = ?", true).
		Order("created_at desc").
		Find(&list).Error
	return list, err
}

func (r *repo) GetByID(id uuid.UUID) (*database.Testimonial, error) {
	var t database.Testimonial
	err := database.DB.Where("id = ?", id).First(&t).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *repo) Create(t *database.Testimonial) error {
	return database.DB.Create(t).Error
}

func (r *repo) Update(t *database.Testimonial) error {
	return database.DB.Save(t).Error
}

func (r *repo) Delete(id uuid.UUID) error {
	return database.DB.Where("id = ?", id).Delete(&database.Testimonial{}).Error
}
