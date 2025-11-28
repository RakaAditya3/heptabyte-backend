package auth

import (
	"errors"
	"novalux-backend/internal/database"
	"novalux-backend/internal/utils"

	"github.com/google/uuid"
)

type Service interface {
	Login(req LoginRequest) (string, error)
	RegisterAdmin(req RegisterAdminRequest) (*database.AdminUser, error)
	GetUser(id uuid.UUID) (*database.AdminUser, error)
}

type service struct {
	repo Repository
}

func NewService(r Repository) Service {
	return &service{repo: r}
}

func (s *service) Login(req LoginRequest) (string, error) {
	user, err := s.repo.GetByEmail(req.Email)
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	if !utils.CheckPassword(user.PasswordHash, req.Password) {
		return "", errors.New("invalid email or password")
	}

	token, err := utils.GenerateJWT(user.ID.String(), user.Role)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *service) RegisterAdmin(req RegisterAdminRequest) (*database.AdminUser, error) {
	hash, _ := utils.HashPassword(req.Password)

	user := database.AdminUser{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: hash,
		Role:         req.Role,
	}

	if user.Role == "" {
		user.Role = "admin"
	}

	if err := s.repo.CreateUser(&user); err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *service) GetUser(id uuid.UUID) (*database.AdminUser, error) {
	return s.repo.GetByID(id)
}
