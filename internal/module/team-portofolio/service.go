package team_portfolio

import (
	"errors"
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Service interface {
	ListByMember(memberID uuid.UUID) ([]database.TeamPortfolio, error)
	GetByID(id uuid.UUID) (*database.TeamPortfolio, error)
	Create(req CreatePortfolioRequest) (*database.TeamPortfolio, error)
	Update(id uuid.UUID, req UpdatePortfolioRequest) (*database.TeamPortfolio, error)
	Delete(id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService(r Repository) Service {
	return &service{repo: r}
}

func (s *service) ListByMember(memberID uuid.UUID) ([]database.TeamPortfolio, error) {
	return s.repo.ListByMember(memberID)
}

func (s *service) GetByID(id uuid.UUID) (*database.TeamPortfolio, error) {
	return s.repo.GetByID(id)
}

func (s *service) Create(req CreatePortfolioRequest) (*database.TeamPortfolio, error) {
	memberID, err := uuid.Parse(req.MemberID)
	if err != nil {
		return nil, errors.New("invalid member_id")
	}

	pf := database.TeamPortfolio{
		MemberID:    memberID,
		Title:       req.Title,
		Description: req.Description,
		ProjectURL:  req.ProjectURL,
		ImageURL:    req.ImageURL,
	}

	if err := s.repo.Create(&pf); err != nil {
		return nil, err
	}

	return &pf, nil
}

func (s *service) Update(id uuid.UUID, req UpdatePortfolioRequest) (*database.TeamPortfolio, error) {
	pf, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Title != "" {
		pf.Title = req.Title
	}
	if req.Description != "" {
		pf.Description = req.Description
	}
	if req.ProjectURL != "" {
		pf.ProjectURL = req.ProjectURL
	}
	if req.ImageURL != "" {
		pf.ImageURL = req.ImageURL
	}

	if err := s.repo.Update(pf); err != nil {
		return nil, err
	}

	return pf, nil
}

func (s *service) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}
