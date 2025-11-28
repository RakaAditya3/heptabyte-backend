package project

import (
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Service interface {
	List() ([]database.Project, error)
	ListFeatured() ([]database.Project, error)
	GetByID(id uuid.UUID) (*database.Project, error)
	GetBySlug(slug string) (*database.Project, error)
	Create(req CreateProjectRequest) (*database.Project, error)
	Update(id uuid.UUID, req UpdateProjectRequest) (*database.Project, error)
	Delete(id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService(r Repository) Service {
	return &service{repo: r}
}

func (s *service) List() ([]database.Project, error) {
	return s.repo.List()
}

func (s *service) ListFeatured() ([]database.Project, error) {
	return s.repo.ListFeatured()
}

func (s *service) GetByID(id uuid.UUID) (*database.Project, error) {
	return s.repo.GetByID(id)
}

func (s *service) GetBySlug(slug string) (*database.Project, error) {
	return s.repo.GetBySlug(slug)
}

func (s *service) Create(req CreateProjectRequest) (*database.Project, error) {
	p := database.Project{
		Title:      req.Title,
		Slug:       req.Slug,
		ShortDesc:  req.ShortDesc,
		LongDesc:   req.LongDesc,
		Industry:   req.Industry,
		WebsiteURL: req.WebsiteURL,
		IsFeatured: req.IsFeatured,
	}

	if err := s.repo.Create(&p); err != nil {
		return nil, err
	}

	for _, img := range req.Images {
		s.repo.AddImage(p.ID, img)
	}

	for _, t := range req.TechStack {
		s.repo.AddTech(p.ID, t)
	}

	return &p, nil
}

func (s *service) Update(id uuid.UUID, req UpdateProjectRequest) (*database.Project, error) {
	p, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Title != "" {
		p.Title = req.Title
	}
	if req.Slug != "" {
		p.Slug = req.Slug
	}
	if req.ShortDesc != "" {
		p.ShortDesc = req.ShortDesc
	}
	if req.LongDesc != "" {
		p.LongDesc = req.LongDesc
	}
	if req.Industry != "" {
		p.Industry = req.Industry
	}
	if req.WebsiteURL != "" {
		p.WebsiteURL = req.WebsiteURL
	}

	p.IsFeatured = req.IsFeatured

	if err := s.repo.Update(p); err != nil {
		return nil, err
	}

	if req.Images != nil {
		s.repo.ClearImages(p.ID)
		for _, img := range req.Images {
			s.repo.AddImage(p.ID, img)
		}
	}

	if req.TechStack != nil {
		s.repo.ClearTech(p.ID)
		for _, tech := range req.TechStack {
			s.repo.AddTech(p.ID, tech)
		}
	}

	return p, nil
}

func (s *service) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}
