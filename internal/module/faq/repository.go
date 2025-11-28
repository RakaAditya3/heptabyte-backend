package faq

import (
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Repository interface {
	List() ([]database.FAQ, error)
	GetByID(id uuid.UUID) (*database.FAQ, error)
	Create(f *database.FAQ) error
	Update(f *database.FAQ) error
	Delete(id uuid.UUID) error
}

type repo struct{}

func NewRepository() Repository {
	return &repo{}
}

func (r *repo) List() ([]database.FAQ, error) {
	var list []database.FAQ
	err := database.DB.Order("created_at desc").Find(&list).Error
	return list, err
}

func (r *repo) GetByID(id uuid.UUID) (*database.FAQ, error) {
	var f database.FAQ
	err := database.DB.Where("id = ?", id).First(&f).Error
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *repo) Create(f *database.FAQ) error {
	return database.DB.Create(f).Error
}

func (r *repo) Update(f *database.FAQ) error {
	return database.DB.Save(f).Error
}

func (r *repo) Delete(id uuid.UUID) error {
	return database.DB.Where("id = ?", id).Delete(&database.FAQ{}).Error
}
