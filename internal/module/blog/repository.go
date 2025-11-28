package blog

import (
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Repository interface {
	List() ([]database.BlogArticle, error)
	GetByID(id uuid.UUID) (*database.BlogArticle, error)
	GetBySlug(slug string) (*database.BlogArticle, error)
	Create(b *database.BlogArticle) error
	Update(b *database.BlogArticle) error
	Delete(id uuid.UUID) error
}

type repo struct{}

func NewRepository() Repository {
	return &repo{}
}

func (r *repo) List() ([]database.BlogArticle, error) {
	var list []database.BlogArticle
	err := database.DB.
		Preload("Author").
		Order("created_at desc").
		Find(&list).Error
	return list, err
}

func (r *repo) GetByID(id uuid.UUID) (*database.BlogArticle, error) {
	var b database.BlogArticle
	err := database.DB.
		Preload("Author").
		Where("id = ?", id).
		First(&b).Error
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *repo) GetBySlug(slug string) (*database.BlogArticle, error) {
	var b database.BlogArticle
	err := database.DB.
		Preload("Author").
		Where("slug = ?", slug).
		First(&b).Error
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *repo) Create(b *database.BlogArticle) error {
	return database.DB.Create(b).Error
}

func (r *repo) Update(b *database.BlogArticle) error {
	return database.DB.Save(b).Error
}

func (r *repo) Delete(id uuid.UUID) error {
	return database.DB.Where("id = ?", id).Delete(&database.BlogArticle{}).Error
}
