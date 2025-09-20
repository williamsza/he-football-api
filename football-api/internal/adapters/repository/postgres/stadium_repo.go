package postgres

import (
	"database/sql"
	"errors"

	"github.com/yourusername/football-api/internal/domain"
	"github.com/yourusername/football-api/internal/ports"
)

type StadiumRepository struct {
	db *sql.DB
}

func NewStadiumRepository(db *sql.DB) ports.StadiumRepository {
	return &StadiumRepository{db: db}
}

func (r *StadiumRepository) Create(stadium *domain.Stadium) error {
	query := "INSERT INTO stadiums (name) VALUES ($1) RETURNING id"
	err := r.db.QueryRow(query, stadium.Name).Scan(&stadium.ID)
	if err != nil {
		return err
	}
	return nil
}

func (r *StadiumRepository) Update(stadium *domain.Stadium) error {
	query := "UPDATE stadiums SET name = $1 WHERE id = $2"
	res, err := r.db.Exec(query, stadium.Name, stadium.ID)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return errors.New("stadium not found")
	}
	return nil
}

func (r *StadiumRepository) Delete(id int) error {
	query := "DELETE FROM stadiums WHERE id = $1"
	res, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return errors.New("stadium not found")
	}
	return nil
}

func (r *StadiumRepository) GetByID(id int) (*domain.Stadium, error) {
	query := "SELECT id, name FROM stadiums WHERE id = $1"
	stadium := &domain.Stadium{}
	err := r.db.QueryRow(query, id).Scan(&stadium.ID, &stadium.Name)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("stadium not found")
		}
		return nil, err
	}
	return stadium, nil
}

func (r *StadiumRepository) GetAll() ([]*domain.Stadium, error) {
	query := "SELECT id, name FROM stadiums"
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stadiums []*domain.Stadium
	for rows.Next() {
		stadium := &domain.Stadium{}
		if err := rows.Scan(&stadium.ID, &stadium.Name); err != nil {
			return nil, err
		}
		stadiums = append(stadiums, stadium)
	}
	return stadiums, nil
}