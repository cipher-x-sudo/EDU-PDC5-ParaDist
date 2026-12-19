package storage

import "database/sql"

// RegisterWorker registers a new worker or updates its last_seen timestamp.
//
// This function is called when a worker first connects to the master.
// It uses PostgreSQL's ON CONFLICT clause to handle both new registrations
// and re-registrations gracefully.
//
// Parameters:
//   - id: unique worker identifier
//
// Returns:
//   - error: database error if registration fails
func (s *Store) RegisterWorker(id string) error {
	_, err := s.DB.Exec(`
		INSERT INTO workers (id, last_seen)
		VALUES ($1, now())
		ON CONFLICT (id)
		DO UPDATE SET last_seen=now()
	`, id)
	return err
}

// UpdateHeartbeat updates a worker's last_seen timestamp and current hash rate.
//
// Workers call this function periodically (via gRPC heartbeat) to indicate
// they are alive and to report their current performance metrics. The master
// uses this information for monitoring and load balancing decisions.
//
// Parameters:
//   - id: worker identifier
//   - hashRate: current hashing performance in hashes per second
//
// Returns:
//   - error: database error if update fails
func (s *Store) UpdateHeartbeat(id string, hashRate int64) error {
	_, err := s.DB.Exec(`
		INSERT INTO workers (id, last_seen, hash_rate)
		VALUES ($1, now(), $2)
		ON CONFLICT (id)
		DO UPDATE SET last_seen=now(), hash_rate=$2
	`, id, hashRate)
	return err
}

// GetAllWorkers retrieves all registered workers.
//
// Returns:
//   - []*Worker: all workers ordered by last_seen descending
//   - error: database error if query fails
func GetAllWorkers(db *sql.DB) ([]*Worker, error) {
	rows, err := db.Query(`
		SELECT id, last_seen, COALESCE(hash_rate, 0)
		FROM workers
		ORDER BY last_seen DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var workers []*Worker
	for rows.Next() {
		var w Worker
		err := rows.Scan(&w.ID, &w.LastSeen, &w.HashRate)
		if err != nil {
			return nil, err
		}
		workers = append(workers, &w)
	}
	return workers, rows.Err()
}

// Store-level helper
func (s *Store) GetAllWorkers() ([]*Worker, error) {
	return GetAllWorkers(s.DB)
}
