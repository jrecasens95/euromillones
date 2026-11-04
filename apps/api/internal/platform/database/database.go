package database

import (
	"database/sql"
	"errors"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func Open(databaseURL string) (*sql.DB, error) {
	if databaseURL == "" {
		return nil, errors.New("falta DATABASE_URL")
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("conectar con PostgreSQL: %w", err)
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func migrate(db *sql.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS draws (
			id BIGSERIAL PRIMARY KEY,
			draw_number INTEGER NOT NULL CHECK (draw_number > 0),
			draw_year INTEGER NOT NULL,
			draw_date DATE NOT NULL UNIQUE,
			n1 SMALLINT NOT NULL CHECK (n1 BETWEEN 1 AND 50),
			n2 SMALLINT NOT NULL CHECK (n2 BETWEEN 1 AND 50),
			n3 SMALLINT NOT NULL CHECK (n3 BETWEEN 1 AND 50),
			n4 SMALLINT NOT NULL CHECK (n4 BETWEEN 1 AND 50),
			n5 SMALLINT NOT NULL CHECK (n5 BETWEEN 1 AND 50),
			star1 SMALLINT NOT NULL CHECK (star1 BETWEEN 1 AND 12),
			star2 SMALLINT NOT NULL CHECK (star2 BETWEEN 1 AND 12),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE (draw_year, draw_number),
			CHECK (n1 < n2 AND n2 < n3 AND n3 < n4 AND n4 < n5),
			CHECK (star1 < star2)
		)`,
		`CREATE TABLE IF NOT EXISTS users (
			id BIGSERIAL PRIMARY KEY,
			email TEXT NOT NULL UNIQUE CHECK (email = LOWER(email)),
			password_hash TEXT NOT NULL,
			role TEXT NOT NULL CHECK (role IN ('admin', 'user')),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS sessions (
			token_hash BYTEA PRIMARY KEY,
			user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS sessions_user_id_idx ON sessions(user_id)`,
		`CREATE INDEX IF NOT EXISTS sessions_expires_at_idx ON sessions(expires_at)`,
	}

	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			return fmt.Errorf("migrar PostgreSQL: %w", err)
		}
	}
	return nil
}
