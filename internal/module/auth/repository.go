package auth

import (
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Repository interface {
	GetByEmail(email string) (*database.AdminUser, error)
	CreateUser(u *database.AdminUser) error
	GetByID(id uuid.UUID) (*database.AdminUser, error)
}

type repo struct{}

func NewRepository() Repository {
	return &repo{}
}

func (r *repo) GetByEmail(email string) (*database.AdminUser, error) {
	var user database.AdminUser
	err := database.DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *repo) CreateUser(u *database.AdminUser) error {
	return database.DB.Create(u).Error
}

func (r *repo) GetByID(id uuid.UUID) (*database.AdminUser, error) {
	var user database.AdminUser
	err := database.DB.Where("id = ?", id).First(&user).Error
	return &user, err
}
