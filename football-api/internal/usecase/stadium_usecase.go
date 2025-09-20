package usecase

import (
	"errors"
	"football-api/internal/domain"
	"football-api/internal/ports"
)

type StadiumUseCase interface {
	CreateStadium(stadium *domain.Stadium) error
	UpdateStadium(stadium *domain.Stadium) error
	DeleteStadium(id string) error
	GetStadium(id string) (*domain.Stadium, error)
	GetAllStadiums() ([]domain.Stadium, error)
}

type stadiumUseCase struct {
	repo ports.StadiumRepository
}

func NewStadiumUseCase(repo ports.StadiumRepository) StadiumUseCase {
	return &stadiumUseCase{repo: repo}
}

func (uc *stadiumUseCase) CreateStadium(stadium *domain.Stadium) error {
	if stadium == nil {
		return errors.New("stadium cannot be nil")
	}
	return uc.repo.Create(stadium)
}

func (uc *stadiumUseCase) UpdateStadium(stadium *domain.Stadium) error {
	if stadium == nil {
		return errors.New("stadium cannot be nil")
	}
	return uc.repo.Update(stadium)
}

func (uc *stadiumUseCase) DeleteStadium(id string) error {
	return uc.repo.Delete(id)
}

func (uc *stadiumUseCase) GetStadium(id string) (*domain.Stadium, error) {
	return uc.repo.GetByID(id)
}

func (uc *stadiumUseCase) GetAllStadiums() ([]domain.Stadium, error) {
	return uc.repo.GetAll()
}