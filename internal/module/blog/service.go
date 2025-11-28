package blog

import (
	"errors"
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Service interface {
	List() ([]database.BlogArticle, error)
	GetByID(id uuid.UUID) (*database.BlogArticle, error)
	GetBySlug(slug string) (*database.BlogArticle, error)
	Create(req CreateBlogRequest) (*database.BlogArticle, error)
	Update(id uuid.UUID, req UpdateBlogRequest) (*database.BlogArticle, error)
	Delete(id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService(r Repository) Service {
	return &service{repo: r}
}

func (s *service) List() ([]database.BlogArticle, error) {
	return s.repo.List()
}

func (s *service) GetByID(id uuid.UUID) (*database.BlogArticle, error) {
	return s.repo.GetByID(id)
}

func (s *service) GetBySlug(slug string) (*database.BlogArticle, error) {
	return s.repo.GetBySlug(slug)
}

func (s *service) Create(req CreateBlogRequest) (*database.BlogArticle, error) {
	var authorID *uuid.UUID
	if req.AuthorID != "" {
		id, err := uuid.Parse(req.AuthorID)
		if err != nil {
			return nil, errors.New("invalid author_id")
		}
		authorID = &id
	}

	article := database.BlogArticle{
		Title:     req.Title,
		Slug:      req.Slug,
		Content:   req.Content,
		BannerURL: req.BannerURL,
		AuthorID:  authorID,
	}

	if err := s.repo.Create(&article); err != nil {
		return nil, err
	}

	return &article, nil
}

func (s *service) Update(id uuid.UUID, req UpdateBlogRequest) (*database.BlogArticle, error) {
	article, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Title != "" {
		article.Title = req.Title
	}
	if req.Slug != "" {
		article.Slug = req.Slug
	}
	if req.Content != "" {
		article.Content = req.Content
	}
	if req.BannerURL != "" {
		article.BannerURL = req.BannerURL
	}

	if req.AuthorID != "" {
		parsed, err := uuid.Parse(req.AuthorID)
		if err == nil {
			article.AuthorID = &parsed
		}
	}

	if err := s.repo.Update(article); err != nil {
		return nil, err
	}

	return article, nil
}

func (s *service) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}
