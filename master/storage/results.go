package storage

// SaveResult saves or updates the cracking result for a task.
//
// This function is called when a worker completes a chunk and submits its result.
// It uses PostgreSQL's ON CONFLICT clause to handle both initial result storage
// and result updates (e.g., if multiple workers find the same hash).
//
// When a result is found (found=true), the plaintext contains the recovered password.
// When no match is found (found=false), plaintext should be empty.
//
// Parameters:
//   - taskID: identifier of the task this result belongs to
//   - plaintext: recovered password (empty if not found)
//   - found: whether the hash was successfully cracked
//
// Returns:
//   - error: database error if save operation fails
func (s *Store) SaveResult(taskID, plaintext string, found bool) error {
	_, err := s.DB.Exec(`
		INSERT INTO results (task_id, plaintext, found)
		VALUES ($1,$2,$3)
		ON CONFLICT (task_id)
		DO UPDATE SET plaintext=$2, found=$3, cracked_at=now()
		WHERE NOT results.found
	`, taskID, plaintext, found)
	return err
}
