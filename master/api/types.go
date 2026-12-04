package api

/*
CreateTaskRequest represents the JSON body expected when a client
creates a new cracking task via the REST API.

The task ID is automatically generated as a UUID by the server.
Clients should not provide an ID field.

- Hash     : target hash to crack (required)
- HashType : type of hash (md5, sha1, etc.) (required)
- Mode     : "brute" or "wordlist" (required)

Optional fields depend on mode:
- Charset  : charset to use for brute-force tasks
- MinLength, MaxLength : password length bounds for brute-force
- Wordlist : path to wordlist file for wordlist mode
*/
type CreateTaskRequest struct {
	Hash     string `json:"hash"`
	HashType string `json:"hash_type"`
	Mode     string `json:"mode"` // brute | wordlist

	Charset   *string `json:"charset,omitempty"`
	MinLength *int    `json:"min_length,omitempty"`
	MaxLength *int    `json:"max_length,omitempty"`

	Wordlist *string `json:"wordlist,omitempty"`
}

/*
CreateTaskResponse is returned after successfully creating a task.
- TaskID : echoes the created task ID
- Status : current status ("running" after creation)
*/
type CreateTaskResponse struct {
	TaskID string `json:"task_id"`
	Status string `json:"status"`
}

// TaskResponse represents a task as returned to the frontend.
type TaskResponse struct {
	ID             string `json:"id"`
	Status         string `json:"status"`
	Mode           string `json:"mode"`
	TotalChunks    int    `json:"total_chunks"`
	CompletedChunks int   `json:"completed_chunks"`
	Found          bool   `json:"found"`
}

// WorkerResponse represents a worker as returned to the frontend.
type WorkerResponse struct {
	ID       string `json:"id"`
	HashRate int64  `json:"hash_rate"`
	LastSeen string `json:"last_seen"`
}