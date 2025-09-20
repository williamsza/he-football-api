CREATE TABLE clubs (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    state VARCHAR(50) NOT NULL,
    creation_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    is_active BOOLEAN DEFAULT TRUE
);

CREATE TABLE stadiums (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL
);

CREATE TABLE matches (
    id SERIAL PRIMARY KEY,
    home_club_id INT REFERENCES clubs(id),
    away_club_id INT REFERENCES clubs(id),
    result VARCHAR(50),
    stadium_id INT REFERENCES stadiums(id),
    date_time TIMESTAMP NOT NULL
);