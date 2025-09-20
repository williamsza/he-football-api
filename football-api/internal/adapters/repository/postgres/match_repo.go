package postgres

import (
	"database/sql"
	"errors"
	"time"

	"github.com/yourusername/football-api/internal/domain"
	"github.com/yourusername/football-api/internal/ports"
)

type MatchRepository struct {
	db *sql.DB
}

func NewMatchRepository(db *sql.DB) ports.MatchRepository {
	return &MatchRepository{db: db}
}

func (r *MatchRepository) Create(match *domain.Match) error {
	query := "INSERT INTO matches (home_club_id, away_club_id, result, stadium_id, datetime) VALUES ($1, $2, $3, $4, $5) RETURNING id"
	err := r.db.QueryRow(query, match.HomeClubID, match.AwayClubID, match.Result, match.StadiumID, match.DateTime).Scan(&match.ID)
	if err != nil {
		return err
	}
	return nil
}

func (r *MatchRepository) Update(match *domain.Match) error {
	query := "UPDATE matches SET home_club_id = $1, away_club_id = $2, result = $3, stadium_id = $4, datetime = $5 WHERE id = $6"
	_, err := r.db.Exec(query, match.HomeClubID, match.AwayClubID, match.Result, match.StadiumID, match.DateTime, match.ID)
	return err
}

func (r *MatchRepository) Delete(id int) error {
	query := "DELETE FROM matches WHERE id = $1"
	_, err := r.db.Exec(query, id)
	return err
}

func (r *MatchRepository) GetByID(id int) (*domain.Match, error) {
	query := "SELECT id, home_club_id, away_club_id, result, stadium_id, datetime FROM matches WHERE id = $1"
	match := &domain.Match{}
	err := r.db.QueryRow(query, id).Scan(&match.ID, &match.HomeClubID, &match.AwayClubID, &match.Result, &match.StadiumID, &match.DateTime)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("match not found")
		}
		return nil, err
	}
	return match, nil
}

func (r *MatchRepository) GetAll() ([]*domain.Match, error) {
	query := "SELECT id, home_club_id, away_club_id, result, stadium_id, datetime FROM matches"
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var matches []*domain.Match
	for rows.Next() {
		match := &domain.Match{}
		if err := rows.Scan(&match.ID, &match.HomeClubID, &match.AwayClubID, &match.Result, &match.StadiumID, &match.DateTime); err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}
	return matches, nil
}