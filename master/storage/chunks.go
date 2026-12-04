package storage

import (
	"database/sql"
	"errors"
)

// InsertChunk inserts a new chunk row into the database.
//
// Chunks are created during task initialization by the scheduler.
// The chunk starts in "pending" status and will be assigned to a worker later.
func InsertChunk(db *sql.DB, c *Chunk) error {
	_, err := db.Exec(`
		INSERT INTO chunks (id, task_id, start_index, end_index, length, status)
		VALUES ($1,$2,$3,$4,$5,$6)
	`, c.ID, c.TaskID, c.Start, c.End, c.Length, c.Status)
	return err
}

// GetNextQueuedChunk returns the next queued chunk for inspection.
//
// This is a non-atomic query used for administrative purposes.
// For worker assignment, use AssignNextChunk which provides atomic locking.
//
// Returns:
//   - (*Chunk, nil): chunk found
//   - (nil, nil): no queued chunks available
//   - (nil, error): database error occurred
func GetNextQueuedChunk(db *sql.DB) (*Chunk, error) {
	row := db.QueryRow(`
		SELECT id, task_id, start_index, end_index, length, status, assigned_worker
		FROM chunks
		WHERE status = 'pending'
		ORDER BY id
		LIMIT 1
	`)

	var c Chunk
	err := row.Scan(
		&c.ID, &c.TaskID, &c.Start, &c.End, &c.Length, &c.Status, &c.AssignedWorker,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &c, err
}

// AssignChunk marks a chunk as assigned to a specific worker.
//
// This function updates the chunk status to "assigned" and records
// which worker is responsible for processing it. Used for manual
// chunk assignment scenarios.
func AssignChunk(db *sql.DB, chunkID, workerID string) error {
	_, err := db.Exec(`
		UPDATE chunks
		SET status='assigned', assigned_worker=$1, updated_at=now()
		WHERE id=$2
	`, workerID, chunkID)
	return err
}

// GetAssignedChunk retrieves the chunk currently assigned to a worker.
//
// Returns:
//   - (*Chunk, nil): assigned chunk found
//   - (nil, nil): worker has no assigned chunk
//   - (nil, error): database error occurred
func GetAssignedChunk(db *sql.DB, workerID string) (*Chunk, error) {
	row := db.QueryRow(`
		SELECT id, task_id, start_index, end_index, length, status, assigned_worker
		FROM chunks
		WHERE status='assigned' AND assigned_worker=$1
		LIMIT 1
	`, workerID)

	var c Chunk
	err := row.Scan(
		&c.ID, &c.TaskID, &c.Start, &c.End, &c.Length, &c.Status, &c.AssignedWorker,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &c, err
}

// MarkChunkComplete marks a chunk as completed.
//
// This is called when a worker finishes processing a chunk, regardless
// of whether the hash was found. The hashRate parameter is currently
// unused but reserved for future performance tracking.
func MarkChunkComplete(db *sql.DB, chunkID string, _hashRate float64) error {
	_, err := db.Exec(`
		UPDATE chunks
		SET status='done', updated_at=now()
		WHERE id=$1
	`, chunkID)
	return err
}

// AssignNextChunk atomically finds and assigns the next available queued chunk to a worker.
//
// This is the primary function used by workers to request work. It uses a database
// transaction with FOR UPDATE SKIP LOCKED to ensure:
//   - Only one worker can claim a chunk
//   - Concurrent workers don't block each other
//   - The chunk and its parent task data are retrieved together
//
// The transaction ensures atomicity: either the chunk is fully assigned or the
// operation fails cleanly without leaving partial state.
//
// Parameters:
//   - db: database connection
//   - workerID: identifier of the worker requesting a chunk
//
// Returns:
//   - (*Chunk, *Task, nil): chunk and task data successfully assigned
//   - (nil, nil, error): no chunks available or database error occurred
//
// Note: Returns sql.ErrNoRows when no queued chunks are available.
func AssignNextChunk(db *sql.DB, workerID string) (*Chunk, *Task, error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()

	// Use FOR UPDATE SKIP LOCKED to allow concurrent workers to process
	// different chunks without blocking. This provides high-throughput
	// chunk assignment in a multi-worker environment.
	// Only assign chunks from tasks that are still running (not completed/cancelled).
	row := tx.QueryRow(`
		SELECT c.id, c.task_id, c.start_index, c.end_index, c.length,
		       t.hash, t.hash_type, t.mode, t.charset,
		       t.min_length, t.max_length, t.wordlist
		FROM chunks c
		JOIN tasks t ON c.task_id = t.id
		WHERE c.status='pending'
		  AND t.status IN ('pending', 'running')
		LIMIT 1
		FOR UPDATE SKIP LOCKED
	`)

	var c Chunk
	var t Task
	err = row.Scan(
		&c.ID, &c.TaskID, &c.Start, &c.End, &c.Length,
		&t.Hash, &t.HashType, &t.Mode, &t.Charset,
		&t.MinLength, &t.MaxLength, &t.Wordlist,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil, &NoChunksAvailable{}
		}
		return nil, nil, err
	}

	// Atomically update chunk status to assigned
	_, err = tx.Exec(`
		UPDATE chunks
		SET status='assigned', assigned_worker=$1, updated_at=now()
		WHERE id=$2
	`, workerID, c.ID)
	if err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}

	t.ID = c.TaskID
	return &c, &t, nil
}

// NoChunksAvailable indicates that no chunks are currently available for assignment.
type NoChunksAvailable struct{}

func (e *NoChunksAvailable) Error() string {
	return "no chunks available"
}

// Store-level wrappers
func (s *Store) InsertChunk(c *Chunk) error {
	return InsertChunk(s.DB, c)
}
func (s *Store) GetNextQueuedChunk() (*Chunk, error) {
	return GetNextQueuedChunk(s.DB)
}
func (s *Store) AssignChunk(chunkID, workerID string) error {
	return AssignChunk(s.DB, chunkID, workerID)
}
func (s *Store) GetAssignedChunk(workerID string) (*Chunk, error) {
	return GetAssignedChunk(s.DB, workerID)
}
func (s *Store) MarkChunkComplete(chunkID string, hashRate float64) error {
	return MarkChunkComplete(s.DB, chunkID, hashRate)
}
func (s *Store) AssignNextChunk(workerID string) (*Chunk, *Task, error) {
	return AssignNextChunk(s.DB, workerID)
}

// CheckAllChunksComplete checks if all chunks for a task are completed.
//
// Returns:
//   - (true, nil): all chunks are done
//   - (false, nil): some chunks are still pending or assigned
//   - (false, error): database error occurred
func (s *Store) CheckAllChunksComplete(taskID string) (bool, error) {
	var total, completed int
	err := s.DB.QueryRow(`
		SELECT 
			COUNT(*) as total,
			COUNT(*) FILTER (WHERE status = 'done') as completed
		FROM chunks
		WHERE task_id = $1
	`, taskID).Scan(&total, &completed)
	if err != nil {
		return false, err
	}
	return total > 0 && total == completed, nil
}
