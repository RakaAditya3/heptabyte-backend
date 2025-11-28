package hero

import "novalux-backend/internal/database"

type Service interface {
	GetActive() (*database.HeroBanner, error)
	List() ([]database.HeroBanner, error)
	Create(h *database.HeroBanner) error
	Update(h *database.HeroBanner) error
	Delete(id string) error
	GetByID(id string) (*database.HeroBanner, error)
}

type service struct {
	repo Repository
}

func NewService(r Repository) Service {
	return &service{repo: r}
}

func (s *service) GetActive() (*database.HeroBanner, error) {
	return s.repo.GetActive()
}

func (s *service) List() ([]database.HeroBanner, error) {
	return s.repo.List()
}

func (s *service) Create(h *database.HeroBanner) error {
	return s.repo.Create(h)
}

func (s *service) Update(h *database.HeroBanner) error {
	return s.repo.Update(h)
}

func (s *service) Delete(id string) error {
	return s.repo.Delete(id)
}

func (s *service) GetByID(id string) (*database.HeroBanner, error) {
	return s.repo.GetByID(id)
}
