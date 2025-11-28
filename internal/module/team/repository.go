package team

import (
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Repository interface {
	List() ([]database.TeamMember, error)
	GetByID(id uuid.UUID) (*database.TeamMember, error)
	GetBySlug(slug string) (*database.TeamMember, error)
	Create(member *database.TeamMember) error
	Update(member *database.TeamMember) error
	Delete(id uuid.UUID) error
}

type repo struct{}

func NewRepository() Repository {
	return &repo{}
}

func (r *repo) List() ([]database.TeamMember, error) {
	var members []database.TeamMember
	err := database.DB.Find(&members).Error
	return members, err
}

func (r *repo) GetByID(id uuid.UUID) (*database.TeamMember, error) {
	var mem database.TeamMember
	err := database.DB.Where("id = ?", id).First(&mem).Error
	if err != nil {
		return nil, err
	}
	return &mem, nil
}

func (r *repo) GetBySlug(slug string) (*database.TeamMember, error) {
	var mem database.TeamMember
	err := database.DB.Where("slug = ?", slug).First(&mem).Error
	if err != nil {
		return nil, err
	}
	return &mem, nil
}

func (r *repo) Create(member *database.TeamMember) error {
	return database.DB.Create(member).Error
}

func (r *repo) Update(member *database.TeamMember) error {
	return database.DB.Save(member).Error
}

func (r *repo) Delete(id uuid.UUID) error {
	return database.DB.Where("id = ?", id).Delete(&database.TeamMember{}).Error
}
