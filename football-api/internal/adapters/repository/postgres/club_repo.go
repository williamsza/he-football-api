package postgres

import (
	"database/sql"
	"errors"

	"github.com/yourusername/football-api/internal/domain"
	"github.com/yourusername/football-api/internal/ports"
)

type ClubRepository struct {
	db *sql.DB
}

func NewClubRepository(db *sql.DB) ports.ClubRepository {
	return &ClubRepository{db: db}
}

func (r *ClubRepository) Create(club *domain.Club) error {
	query := "INSERT INTO clubs (name, state, creation_date, is_active) VALUES ($1, $2, $3, $4) RETURNING id"
	err := r.db.QueryRow(query, club.Name, club.State, club.CreationDate, club.IsActive).Scan(&club.ID)
	return err
}

func (r *ClubRepository) Update(club *domain.Club) error {
	query := "UPDATE clubs SET name = $1, state = $2, creation_date = $3, is_active = $4 WHERE id = $5"
	result, err := r.db.Exec(query, club.Name, club.State, club.CreationDate, club.IsActive, club.ID)
	if err != nil {
		return err
	}
	if rowsAffected, _ := result.RowsAffected(); rowsAffected == 0 {
		return errors.New("no rows updated")
	}
	return nil
}

func (r *ClubRepository) Delete(id int) error {
	query := "DELETE FROM clubs WHERE id = $1"
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}
	if rowsAffected, _ := result.RowsAffected(); rowsAffected == 0 {
		return errors.New("no rows deleted")
	}
	return nil
}

func (r *ClubRepository) GetByID(id int) (*domain.Club, error) {
	club := &domain.Club{}
	query := "SELECT id, name, state, creation_date, is_active FROM clubs WHERE id = $1"
	err := r.db.QueryRow(query, id).Scan(&club.ID, &club.Name, &club.State, &club.CreationDate, &club.IsActive)
	if err != nil {
		return nil, err
	}
	return club, nil
}

func (r *ClubRepository) GetAll() ([]*domain.Club, error) {
	rows, err := r.db.Query("SELECT id, name, state, creation_date, is_active FROM clubs")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clubs []*domain.Club
	for rows.Next() {
		club := &domain.Club{}
		if err := rows.Scan(&club.ID, &club.Name, &club.State, &club.CreationDate, &club.IsActive); err != nil {
			return nil, err
		}
		clubs = append(clubs, club)
	}
	return clubs, nil
}
