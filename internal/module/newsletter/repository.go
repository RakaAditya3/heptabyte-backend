package newsletter

import (
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Repository interface {
	List() ([]database.NewsletterSubscriber, error)
	GetByID(id uuid.UUID) (*database.NewsletterSubscriber, error)
	Create(s *database.NewsletterSubscriber) error
	Delete(id uuid.UUID) error
}

type repo struct{}

func NewRepository() Repository {
	return &repo{}
}

func (r *repo) List() ([]database.NewsletterSubscriber, error) {
	var list []database.NewsletterSubscriber
	err := database.DB.Order("created_at desc").Find(&list).Error
	return list, err
}

func (r *repo) GetByID(id uuid.UUID) (*database.NewsletterSubscriber, error) {
	var sub database.NewsletterSubscriber
	err := database.DB.Where("id = ?", id).First(&sub).Error
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

func (r *repo) Create(s *database.NewsletterSubscriber) error {
	return database.DB.Create(s).Error
}

func (r *repo) Delete(id uuid.UUID) error {
	return database.DB.Where("id = ?", id).Delete(&database.NewsletterSubscriber{}).Error
}
