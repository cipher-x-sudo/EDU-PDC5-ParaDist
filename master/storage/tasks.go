package storage

import (
	"database/sql"
	"fmt"
)

// CreateTask inserts a new task row into the database and returns the generated UUID.
//
// This function is called when a new cracking task is submitted via the REST API.
// The task ID is auto-generated as a UUID by the database. The task is initially
// created with status "running" and will be updated to "completed" once all chunks
// are processed or a match is found.
//
// Parameters:
//   - db: database connection
//   - t: task object with all required fields populated (ID will be generated)
//
// Returns:
//   - taskID: the generated UUID as a string
//   - error: database error if insertion fails
func CreateTask(db *sql.DB, t *Task) (string, error) {
	var taskID string
	
	// For wordlist tasks, min_length and max_length should be NULL
	// For brute-force tasks, they must be >= 1
	var minLength, maxLength interface{}
	if t.Mode == "wordlist" {
		minLength = nil
		maxLength = nil
	} else {
		if t.MinLength.Valid {
			minLength = t.MinLength.Int64
		} else {
			minLength = nil
		}
		if t.MaxLength.Valid {
			maxLength = t.MaxLength.Int64
		} else {
			maxLength = nil
		}
	}
	
	err := db.QueryRow(`
		INSERT INTO tasks
		(hash, hash_type, mode, charset, min_length, max_length, wordlist, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING id
	`, t.Hash, t.HashType, t.Mode, t.Charset,
		minLength, maxLength, t.Wordlist, t.Status).Scan(&taskID)
	if err != nil {
		return "", fmt.Errorf("failed to create task: %w", err)
	}
	return taskID, nil
}

// GetTask retrieves a task by its unique identifier.
//
// Parameters:
//   - db: database connection
//   - id: task identifier
//
// Returns:
//   - (*Task, nil): task found and loaded successfully
//   - (nil, error): task not found or database error occurred
func GetTask(db *sql.DB, id string) (*Task, error) {
	row := db.QueryRow(`
		SELECT id, hash, hash_type, mode, charset, min_length, max_length, wordlist, status, created_at, started_at, finished_at
		FROM tasks WHERE id=$1
	`, id)

	var t Task
	err := row.Scan(
		&t.ID, &t.Hash, &t.HashType, &t.Mode, &t.Charset,
		&t.MinLength, &t.MaxLength, &t.Wordlist, &t.Status, &t.CreatedAt,
		&t.StartedAt, &t.FinishedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// MarkTaskComplete updates a task's status to "completed" and sets finished_at timestamp.
//
// This is typically called when:
//   - All chunks for the task have been processed
//   - A worker successfully cracks the hash (task can be marked complete early)
//
// When a task is marked as completed, the AssignNextChunk function will no longer
// assign chunks from this task to workers, preventing unnecessary work.
//
// Parameters:
//   - db: database connection
//   - taskID: identifier of the task to mark as completed
//
// Returns:
//   - error: database error if update fails
func MarkTaskComplete(db *sql.DB, taskID string) error {
	_, err := db.Exec(`
		UPDATE tasks 
		SET status='completed', finished_at=now()
		WHERE id=$1
	`, taskID)
	return err
}

// GetAllTasks retrieves all tasks with computed statistics.
//
// This function returns tasks with additional computed fields:
//   - TotalChunks: total number of chunks for this task
//   - CompletedChunks: number of chunks with status "completed"
//   - Found: whether the hash was successfully cracked (from results table)
//
// Returns:
//   - []*TaskWithStats: all tasks with statistics
//   - error: database error if query fails
func GetAllTasks(db *sql.DB) ([]*TaskWithStats, error) {
	rows, err := db.Query(`
		SELECT 
			t.id, t.hash, t.hash_type, t.mode, t.charset,
			t.min_length, t.max_length, t.wordlist, t.status,
			COALESCE(COUNT(DISTINCT c.id), 0)::int as total_chunks,
			COALESCE(COUNT(DISTINCT CASE WHEN c.status = 'done' THEN c.id END), 0)::int as completed_chunks,
			COALESCE(r.found, false) as found
		FROM tasks t
		LEFT JOIN chunks c ON c.task_id = t.id
		LEFT JOIN results r ON r.task_id = t.id
		GROUP BY t.id, t.hash, t.hash_type, t.mode, t.charset,
		         t.min_length, t.max_length, t.wordlist, t.status, r.found
		ORDER BY t.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*TaskWithStats
	for rows.Next() {
		var t TaskWithStats
		err := rows.Scan(
			&t.ID, &t.Hash, &t.HashType, &t.Mode, &t.Charset,
			&t.MinLength, &t.MaxLength, &t.Wordlist, &t.Status,
			&t.TotalChunks, &t.CompletedChunks, &t.Found,
		)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, &t)
	}
	return tasks, rows.Err()
}

// TaskWithStats extends Task with computed statistics for frontend display.
type TaskWithStats struct {
	Task
	TotalChunks     int
	CompletedChunks int
	Found           bool
}

// Store-level helpers
func (s *Store) CreateTask(t *Task) (string, error) {
	return CreateTask(s.DB, t)
}
func (s *Store) GetTask(id string) (*Task, error) {
	return GetTask(s.DB, id)
}
func (s *Store) MarkTaskComplete(taskID string) error {
	return MarkTaskComplete(s.DB, taskID)
}
func (s *Store) GetAllTasks() ([]*TaskWithStats, error) {
	return GetAllTasks(s.DB)
}
