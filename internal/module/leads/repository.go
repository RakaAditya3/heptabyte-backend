package leads

import (
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Repository interface {
	List() ([]database.Lead, error)
	GetByID(id uuid.UUID) (*database.Lead, error)
	Create(l *database.Lead) error
	Update(l *database.Lead) error
	Delete(id uuid.UUID) error
}

type repo struct{}

func NewRepository() Repository {
	return &repo{}
}

func (r *repo) List() ([]database.Lead, error) {
	var list []database.Lead
	err := database.DB.Order("created_at desc").Find(&list).Error
	return list, err
}

func (r *repo) GetByID(id uuid.UUID) (*database.Lead, error) {
	var l database.Lead
	err := database.DB.Where("id = ?", id).First(&l).Error
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *repo) Create(l *database.Lead) error {
	return database.DB.Create(l).Error
}

func (r *repo) Update(l *database.Lead) error {
	return database.DB.Save(l).Error
}

func (r *repo) Delete(id uuid.UUID) error {
	return database.DB.Where("id = ?", id).Delete(&database.Lead{}).Error
}
