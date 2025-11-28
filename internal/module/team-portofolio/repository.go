package team_portfolio

import (
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Repository interface {
	ListByMember(memberID uuid.UUID) ([]database.TeamPortfolio, error)
	GetByID(id uuid.UUID) (*database.TeamPortfolio, error)
	Create(pf *database.TeamPortfolio) error
	Update(pf *database.TeamPortfolio) error
	Delete(id uuid.UUID) error
}

type repo struct{}

func NewRepository() Repository {
	return &repo{}
}

func (r *repo) ListByMember(memberID uuid.UUID) ([]database.TeamPortfolio, error) {
	var list []database.TeamPortfolio
	err := database.DB.Where("member_id = ?", memberID).Find(&list).Error
	return list, err
}

func (r *repo) GetByID(id uuid.UUID) (*database.TeamPortfolio, error) {
	var pf database.TeamPortfolio
	err := database.DB.Where("id = ?", id).First(&pf).Error
	if err != nil {
		return nil, err
	}
	return &pf, nil
}

func (r *repo) Create(pf *database.TeamPortfolio) error {
	return database.DB.Create(pf).Error
}

func (r *repo) Update(pf *database.TeamPortfolio) error {
	return database.DB.Save(pf).Error
}

func (r *repo) Delete(id uuid.UUID) error {
	return database.DB.Where("id = ?", id).Delete(&database.TeamPortfolio{}).Error
}
