package db

import (
	"database/sql"

	_ "github.com/lib/pq"
)

// NewPostgres creates and verifies a PostgreSQL connection
func NewPostgres(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	// Verify connection
	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}
