package usecase

import (
	"errors"
	"time"

	"football-api/internal/domain"
	"football-api/internal/ports"
)

type MatchUseCase interface {
	CreateMatch(match *domain.Match) error
	UpdateMatch(match *domain.Match) error
	DeleteMatch(id string) error
	GetMatch(id string) (*domain.Match, error)
	GetAllMatches() ([]domain.Match, error)
}

type matchUseCase struct {
	repo ports.Repository
}

func NewMatchUseCase(repo ports.Repository) MatchUseCase {
	return &matchUseCase{repo: repo}
}

func (m *matchUseCase) CreateMatch(match *domain.Match) error {
	if match.HomeClubID == "" || match.AwayClubID == "" || match.StadiumID == "" {
		return errors.New("home club, away club, and stadium must be provided")
	}
	if match.DateTime.IsZero() {
		return errors.New("match date and time must be provided")
	}
	return m.repo.CreateMatch(match)
}

func (m *matchUseCase) UpdateMatch(match *domain.Match) error {
	if match.ID == "" {
		return errors.New("match ID must be provided")
	}
	return m.repo.UpdateMatch(match)
}

func (m *matchUseCase) DeleteMatch(id string) error {
	if id == "" {
		return errors.New("match ID must be provided")
	}
	return m.repo.DeleteMatch(id)
}

func (m *matchUseCase) GetMatch(id string) (*domain.Match, error) {
	if id == "" {
		return nil, errors.New("match ID must be provided")
	}
	return m.repo.GetMatch(id)
}

func (m *matchUseCase) GetAllMatches() ([]domain.Match, error) {
	return m.repo.GetAllMatches()
}