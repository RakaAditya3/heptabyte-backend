package client_logo

import (
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Repository interface {
	List() ([]database.ClientLogo, error)
	GetByID(id uuid.UUID) (*database.ClientLogo, error)
	Create(logo *database.ClientLogo) error
	Update(logo *database.ClientLogo) error
	Delete(id uuid.UUID) error
}

type repo struct{}

func NewRepository() Repository {
	return &repo{}
}

func (r *repo) List() ([]database.ClientLogo, error) {
	var list []database.ClientLogo
	err := database.DB.Order("created_at desc").Find(&list).Error
	return list, err
}

func (r *repo) GetByID(id uuid.UUID) (*database.ClientLogo, error) {
	var logo database.ClientLogo
	err := database.DB.Where("id = ?", id).First(&logo).Error
	if err != nil {
		return nil, err
	}
	return &logo, nil
}

func (r *repo) Create(logo *database.ClientLogo) error {
	return database.DB.Create(logo).Error
}

func (r *repo) Update(logo *database.ClientLogo) error {
	return database.DB.Save(logo).Error
}

func (r *repo) Delete(id uuid.UUID) error {
	return database.DB.Where("id = ?", id).Delete(&database.ClientLogo{}).Error
}
