package storage

import (
	"database/sql"
	"time"
)

// Task represents a hash cracking task submitted to the master.
//
// Fields:
//   - ID: unique identifier for the task (auto-generated UUID)
//   - Hash: target hash value to crack (required)
//   - HashType: algorithm used (e.g., "md5", "sha1", "sha256", "ntlm")
//   - Mode: execution strategy - "brute" for brute-force or "wordlist" for dictionary attack
//   - Charset: character set for brute-force mode (e.g., "abcdefghijklmnopqrstuvwxyz")
//   - MinLength/MaxLength: password length bounds for brute-force mode
//   - Wordlist: file path to wordlist for wordlist mode
//   - Status: current task state ("running", "completed")
//   - CreatedAt: timestamp when the task was created
type Task struct {
	ID       string // UUID as string for JSON serialization
	Hash     string
	HashType string
	Mode     string

	Charset   string
	MinLength sql.NullInt64
	MaxLength sql.NullInt64

	Wordlist string

	Status     string
	CreatedAt  time.Time
	StartedAt  sql.NullTime
	FinishedAt sql.NullTime
}

// Chunk represents a segment of work assigned to a worker.
//
// Tasks are divided into chunks to enable parallel processing across multiple workers.
// Each chunk defines a range of work:
//   - For brute-force: Start/End are keyspace indices
//   - For wordlist: Start/End are line numbers in the wordlist file
//
// Fields:
//   - ID: unique chunk identifier
//   - TaskID: parent task this chunk belongs to
//   - Start: starting index of the work range (inclusive)
//   - End: ending index of the work range (inclusive)
//   - Length: size of the chunk (password length for brute-force, line count for wordlist)
//   - Status: chunk state ("pending", "assigned", "done", "failed")
//   - AssignedWorker: worker ID currently processing this chunk (nullable)
//   - UpdatedAt: last modification timestamp
type Chunk struct {
	ID             string
	TaskID         string
	Start          uint64
	End            uint64
	Length         int
	Status         string
	AssignedWorker sql.NullString
	UpdatedAt      time.Time
}

// Worker represents a registered worker node in the distributed system.
//
// Fields:
//   - ID: unique worker identifier
//   - LastSeen: timestamp of the last heartbeat received from this worker
//   - HashRate: current hashing performance in hashes per second
type Worker struct {
	ID       string
	LastSeen time.Time
	HashRate int64
}

// Result represents the final outcome of a cracking task.
//
// Fields:
//   - TaskID: identifier of the completed task
//   - Plaintext: recovered password (empty if not found)
//   - Found: whether the hash was successfully cracked
type Result struct {
	TaskID    string
	Plaintext string
	Found     bool
}
