package hero

import (
	"novalux-backend/internal/database"
)

type Repository interface {
	GetActive() (*database.HeroBanner, error)
	List() ([]database.HeroBanner, error)
	Create(h *database.HeroBanner) error
	Update(h *database.HeroBanner) error
	Delete(id string) error
	GetByID(id string) (*database.HeroBanner, error)
}

type repo struct{}

func NewRepository() Repository {
	return &repo{}
}

func (r *repo) GetActive() (*database.HeroBanner, error) {
	var h database.HeroBanner
	if err := database.DB.Where("is_active = ?", true).First(&h).Error; err != nil {
		return nil, err
	}
	return &h, nil
}

func (r *repo) List() ([]database.HeroBanner, error) {
	var list []database.HeroBanner
	if err := database.DB.Order("created_at desc").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *repo) Create(h *database.HeroBanner) error {
	return database.DB.Create(h).Error
}

func (r *repo) Update(h *database.HeroBanner) error {
	return database.DB.Save(h).Error
}

func (r *repo) Delete(id string) error {
	return database.DB.Where("id = ?", id).Delete(&database.HeroBanner{}).Error
}

func (r *repo) GetByID(id string) (*database.HeroBanner, error) {
	var h database.HeroBanner
	if err := database.DB.Where("id = ?", id).First(&h).Error; err != nil {
		return nil, err
	}
	return &h, nil
}
