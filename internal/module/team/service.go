package team

import (
	"novalux-backend/internal/database"

	"github.com/google/uuid"
)

type Service interface {
	List() ([]database.TeamMember, error)
	GetByID(id uuid.UUID) (*database.TeamMember, error)
	GetBySlug(slug string) (*database.TeamMember, error)
	Create(req CreateTeamMemberRequest) (*database.TeamMember, error)
	Update(id uuid.UUID, req UpdateTeamMemberRequest) (*database.TeamMember, error)
	Delete(id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService(r Repository) Service {
	return &service{repo: r}
}

func (s *service) List() ([]database.TeamMember, error) {
	return s.repo.List()
}

func (s *service) GetByID(id uuid.UUID) (*database.TeamMember, error) {
	return s.repo.GetByID(id)
}

func (s *service) GetBySlug(slug string) (*database.TeamMember, error) {
	return s.repo.GetBySlug(slug)
}

func (s *service) Create(req CreateTeamMemberRequest) (*database.TeamMember, error) {
	member := database.TeamMember{
		Name:      req.Name,
		Slug:      req.Slug,
		Role:      req.Role,
		Division:  req.Division,
		AvatarURL: req.AvatarURL,
		Bio:       req.Bio,
	}

	if err := s.repo.Create(&member); err != nil {
		return nil, err
	}

	return &member, nil
}

func (s *service) Update(id uuid.UUID, req UpdateTeamMemberRequest) (*database.TeamMember, error) {
	member, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		member.Name = req.Name
	}
	if req.Slug != "" {
		member.Slug = req.Slug
	}
	if req.Role != "" {
		member.Role = req.Role
	}
	if req.Division != "" {
		member.Division = req.Division
	}
	if req.AvatarURL != "" {
		member.AvatarURL = req.AvatarURL
	}
	if req.Bio != "" {
		member.Bio = req.Bio
	}

	if err := s.repo.Update(member); err != nil {
		return nil, err
	}

	return member, nil
}

func (s *service) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}
