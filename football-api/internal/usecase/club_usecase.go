package usecase

import (
	"errors"
	"time"

	"football-api/internal/domain"
	"football-api/internal/ports"
)

type ClubUseCase interface {
	CreateClub(club *domain.Club) error
	UpdateClub(club *domain.Club) error
	DeleteClub(id string) error
	GetClubByID(id string) (*domain.Club, error)
	GetAllClubs() ([]domain.Club, error)
}

type clubUseCase struct {
	repo ports.Repository
}

func NewClubUseCase(repo ports.Repository) ClubUseCase {
	return &clubUseCase{repo: repo}
}

func (c *clubUseCase) CreateClub(club *domain.Club) error {
	if club.Name == "" {
		return errors.New("club name cannot be empty")
	}
	club.CreationDate = time.Now()
	return c.repo.CreateClub(club)
}

func (c *clubUseCase) UpdateClub(club *domain.Club) error {
	if club.ID == "" {
		return errors.New("club ID cannot be empty")
	}
	return c.repo.UpdateClub(club)
}

func (c *clubUseCase) DeleteClub(id string) error {
	if id == "" {
		return errors.New("club ID cannot be empty")
	}
	return c.repo.DeleteClub(id)
}

func (c *clubUseCase) GetClubByID(id string) (*domain.Club, error) {
	if id == "" {
		return nil, errors.New("club ID cannot be empty")
	}
	return c.repo.GetClubByID(id)
}

func (c *clubUseCase) GetAllClubs() ([]domain.Club, error) {
	return c.repo.GetAllClubs()
}