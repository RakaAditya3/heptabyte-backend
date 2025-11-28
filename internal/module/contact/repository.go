package contact

import (
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Repository interface {
	List() ([]database.ContactMessage, error)
	GetByID(id uuid.UUID) (*database.ContactMessage, error)
	Create(c *database.ContactMessage) error
	Delete(id uuid.UUID) error
}

type repo struct{}

func NewRepository() Repository {
	return &repo{}
}

func (r *repo) List() ([]database.ContactMessage, error) {
	var list []database.ContactMessage
	err := database.DB.Order("created_at desc").Find(&list).Error
	return list, err
}

func (r *repo) GetByID(id uuid.UUID) (*database.ContactMessage, error) {
	var msg database.ContactMessage
	err := database.DB.Where("id = ?", id).First(&msg).Error
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

func (r *repo) Create(c *database.ContactMessage) error {
	return database.DB.Create(c).Error
}

func (r *repo) Delete(id uuid.UUID) error {
	return database.DB.Where("id = ?", id).Delete(&database.ContactMessage{}).Error
}
