package project

import (
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Repository interface {
	List() ([]database.Project, error)
	ListFeatured() ([]database.Project, error)
	GetByID(id uuid.UUID) (*database.Project, error)
	GetBySlug(slug string) (*database.Project, error)
	Create(p *database.Project) error
	Update(p *database.Project) error
	Delete(id uuid.UUID) error
	ClearImages(projectID uuid.UUID) error
	ClearTech(projectID uuid.UUID) error
	AddImage(projectID uuid.UUID, url string) error
	AddTech(projectID uuid.UUID, tech string) error
}

type repo struct{}

func NewRepository() Repository {
	return &repo{}
}

func (r *repo) List() ([]database.Project, error) {
	var list []database.Project
	err := database.DB.
		Preload("Images").
		Preload("TechStack").
		Order("created_at desc").
		Find(&list).Error
	return list, err
}

func (r *repo) ListFeatured() ([]database.Project, error) {
	var list []database.Project
	err := database.DB.
		Preload("Images").
		Preload("TechStack").
		Where("is_featured = ?", true).
		Order("created_at desc").
		Find(&list).Error
	return list, err
}

func (r *repo) GetByID(id uuid.UUID) (*database.Project, error) {
	var p database.Project
	err := database.DB.
		Preload("Images").
		Preload("TechStack").
		Where("id = ?", id).
		First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *repo) GetBySlug(slug string) (*database.Project, error) {
	var p database.Project
	err := database.DB.
		Preload("Images").
		Preload("TechStack").
		Where("slug = ?", slug).
		First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *repo) Create(p *database.Project) error {
	return database.DB.Create(p).Error
}

func (r *repo) Update(p *database.Project) error {
	return database.DB.Save(p).Error
}

func (r *repo) Delete(id uuid.UUID) error {
	return database.DB.Where("id = ?", id).Delete(&database.Project{}).Error
}

func (r *repo) ClearImages(projectID uuid.UUID) error {
	return database.DB.Where("project_id = ?", projectID).Delete(&database.ProjectImage{}).Error
}

func (r *repo) ClearTech(projectID uuid.UUID) error {
	return database.DB.Where("project_id = ?", projectID).Delete(&database.ProjectTech{}).Error
}

func (r *repo) AddImage(projectID uuid.UUID, url string) error {
	return database.DB.Create(&database.ProjectImage{
		ProjectID: projectID,
		ImageURL:  url,
	}).Error
}

func (r *repo) AddTech(projectID uuid.UUID, tech string) error {
	return database.DB.Create(&database.ProjectTech{
		ProjectID: projectID,
		Tech:      tech,
	}).Error
}
