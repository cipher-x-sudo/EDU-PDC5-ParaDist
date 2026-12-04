package api

import (
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"dhc/master/scheduler"
	"dhc/master/storage"
)

// handleTasks handles both GET (list tasks) and POST (create task) requests.
func (s *APIServer) handleTasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.handleGetTasks(w, r)
	case http.MethodPost:
		s.handleCreateTask(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleGetTasks returns all tasks with computed statistics for the frontend.
func (s *APIServer) handleGetTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := s.Store.GetAllTasks()
	if err != nil {
		http.Error(w, "failed to fetch tasks: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Convert to frontend-compatible format
	response := make([]TaskResponse, len(tasks))
	for i, t := range tasks {
		response[i] = TaskResponse{
			ID:             t.ID,
			Status:         t.Status,
			Mode:           t.Mode,
			TotalChunks:    t.TotalChunks,
			CompletedChunks: t.CompletedChunks,
			Found:          t.Found,
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("error encoding tasks response: %v", err)
		return
	}
}

// handleWorkers returns all registered workers.
func (s *APIServer) handleWorkers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	workers, err := s.Store.GetAllWorkers()
	if err != nil {
		http.Error(w, "failed to fetch workers: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Convert to frontend-compatible format
	response := make([]WorkerResponse, len(workers))
	for i, w := range workers {
		response[i] = WorkerResponse{
			ID:       w.ID,
			HashRate: w.HashRate,
			LastSeen: w.LastSeen.Format(time.RFC3339),
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("error encoding workers response: %v", err)
		return
	}
}

// handleCreateTask is the REST endpoint handler for creating a new cracking task.
//
// This endpoint accepts a POST request with a JSON body containing task configuration.
// It performs the following steps:
//   1. Validates HTTP method (POST only)
//   2. Decodes and validates JSON request body
//   3. Validates required fields and mode-specific constraints
//   4. Creates the task record in the database
//   5. Generates work chunks based on the task mode (brute-force or wordlist)
//   6. Persists all chunks to the database
//   7. Returns a success response with task ID and status
//
// Error handling:
//   - Returns 405 Method Not Allowed for non-POST requests
//   - Returns 400 Bad Request for invalid JSON or missing/invalid fields
//   - Returns 500 Internal Server Error for database or chunk generation failures
func (s *APIServer) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	// Enforce POST method only
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Decode JSON request body
	var req CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validate required fields
	if req.Hash == "" || req.HashType == "" {
		http.Error(w, "missing required fields: hash and hash_type are required", http.StatusBadRequest)
		return
	}

	// Validate mode
	if req.Mode != "brute" && req.Mode != "wordlist" {
		http.Error(w, "invalid mode: must be 'brute' or 'wordlist'", http.StatusBadRequest)
		return
	}

	// Validate hash format and hash type
	if err := validateHash(req.Hash, req.HashType); err != nil {
		http.Error(w, "invalid hash: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validate mode-specific fields
	if err := validateTaskRequest(&req); err != nil {
		http.Error(w, "validation error: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Build task object from request (ID will be auto-generated)
	task := &storage.Task{
		Hash:     req.Hash,
		HashType: req.HashType,
		Mode:     req.Mode,
		Status:   "running",
	}

	// Populate mode-specific fields
	if req.Mode == "brute" {
		// Brute-force mode: require charset, min_length, max_length
		if req.Charset != nil {
			task.Charset = *req.Charset
		}
		if req.MinLength != nil {
			task.MinLength = sql.NullInt64{Int64: int64(*req.MinLength), Valid: true}
		}
		if req.MaxLength != nil {
			task.MaxLength = sql.NullInt64{Int64: int64(*req.MaxLength), Valid: true}
		}
	} else if req.Mode == "wordlist" {
		// Wordlist mode: require wordlist, min_length/max_length will be NULL
		if req.Wordlist != nil {
			task.Wordlist = *req.Wordlist
		}
		// min_length and max_length are not used for wordlist tasks
		// The storage layer will set them to NULL
		task.MinLength = sql.NullInt64{Valid: false}
		task.MaxLength = sql.NullInt64{Valid: false}
	}

	// Persist task to database and get generated UUID
	taskID, err := s.Store.CreateTask(task)
	if err != nil {
		http.Error(w, "failed to create task: "+err.Error(), http.StatusInternalServerError)
		return
	}
	task.ID = taskID

	// Update started_at timestamp
	if _, err := s.Store.DB.Exec(`UPDATE tasks SET started_at = now() WHERE id = $1`, task.ID); err != nil {
		http.Error(w, "failed to update task started_at: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Generate and persist chunks based on task mode
	switch task.Mode {
	case "brute":
		chunks := scheduler.GenerateBruteForceChunks(task)
		for _, c := range chunks {
			if err := s.Store.InsertChunk(c); err != nil {
				http.Error(w, "failed to insert chunk: "+err.Error(), http.StatusInternalServerError)
				return
			}
		}
	case "wordlist":
		chunks, err := scheduler.GenerateWordlistChunks(task)
		if err != nil {
			http.Error(w, "failed to generate wordlist chunks: "+err.Error(), http.StatusInternalServerError)
			return
		}
		for _, c := range chunks {
			if err := s.Store.InsertChunk(c); err != nil {
				http.Error(w, "failed to insert chunk: "+err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}

	// Return success response
	resp := CreateTaskResponse{
		TaskID: task.ID,
		Status: "running",
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		// Log encoding error but don't send another response (header already sent)
		log.Printf("error encoding create task response: %v", err)
		return
	}
}

// validateHash checks if the hash format is valid for the given hash type.
func validateHash(hash, hashType string) error {
	// Normalize hash (remove whitespace, convert to lowercase)
	hash = strings.TrimSpace(strings.ToLower(hash))
	if hash == "" {
		return &ValidationError{Field: "hash", Message: "hash cannot be empty"}
	}

	// Check if hash is valid hex
	if _, err := hex.DecodeString(hash); err != nil {
		return &ValidationError{Field: "hash", Message: "hash must be a valid hexadecimal string"}
	}

	// Validate hash type
	validHashTypes := map[string]int{
		"md5":    32, // 128 bits = 32 hex chars
		"sha1":   40, // 160 bits = 40 hex chars
		"sha256": 64, // 256 bits = 64 hex chars
		"ntlm":   32, // 128 bits = 32 hex chars
	}

	hashTypeLower := strings.ToLower(hashType)
	expectedLength, ok := validHashTypes[hashTypeLower]
	if !ok {
		return &ValidationError{Field: "hash_type", Message: "unsupported hash type. Must be one of: md5, sha1, sha256, ntlm"}
	}

	// Check hash length matches expected length for hash type
	if len(hash) != expectedLength {
		return &ValidationError{Field: "hash", Message: fmt.Sprintf("hash length does not match hash type. Expected %s hash to be %d characters, got %d", hashType, expectedLength, len(hash))}
	}

	return nil
}

// validateTaskRequest validates mode-specific requirements.
func validateTaskRequest(req *CreateTaskRequest) error {
	if req.Mode == "brute" {
		// Brute mode requires charset, min_length, and max_length
		if req.Charset == nil || *req.Charset == "" {
			return &ValidationError{Field: "charset", Message: "charset is required for brute mode"}
		}
		if req.MinLength == nil || *req.MinLength < 1 {
			return &ValidationError{Field: "min_length", Message: "min_length must be at least 1 for brute mode"}
		}
		if req.MaxLength == nil || *req.MaxLength < *req.MinLength {
			return &ValidationError{Field: "max_length", Message: "max_length must be >= min_length for brute mode"}
		}
	} else if req.Mode == "wordlist" {
		// Wordlist mode requires wordlist path
		if req.Wordlist == nil || *req.Wordlist == "" {
			return &ValidationError{Field: "wordlist", Message: "wordlist path is required for wordlist mode"}
		}
		// Check if wordlist file exists and is readable
		if _, err := os.Stat(*req.Wordlist); os.IsNotExist(err) {
			return &ValidationError{Field: "wordlist", Message: "wordlist file does not exist: " + *req.Wordlist}
		}
		// Try to open file to verify readability
		file, err := os.Open(*req.Wordlist)
		if err != nil {
			return &ValidationError{Field: "wordlist", Message: "cannot read wordlist file: " + err.Error()}
		}
		file.Close()
	}
	return nil
}

// ValidationError represents a validation error with field and message.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}
