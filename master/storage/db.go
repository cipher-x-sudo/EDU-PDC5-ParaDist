package storage

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/lib/pq"
)

// Store wraps a PostgreSQL connection and provides a unified interface
// for all database operations related to tasks, chunks, workers, and results.
//
// The Store struct centralizes database access and ensures consistent
// error handling and transaction management across the storage layer.
type Store struct {
	DB *sql.DB
}

// Open establishes a PostgreSQL connection using the provided DSN
// and returns a ready-to-use Store instance.
//
// This function performs both connection opening and a ping test to verify
// the database is accessible. It terminates the program with log.Fatal if
// either operation fails, as the master cannot function without database access.
//
// Parameters:
//   - conn: PostgreSQL connection string (DSN format)
//
// Returns:
//   - *Store: initialized store ready for use
func Open(conn string) *Store {
	db, err := sql.Open("postgres", conn)
	if err != nil {
		log.Fatal("failed to open db:", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Fatal("failed to ping db:", err)
	}
	return &Store{DB: db}
}
