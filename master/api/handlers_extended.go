package api

import (
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"dhc/master/storage"
)

// handleTaskByID handles GET (task details) and PATCH (update task status) requests for a specific task.
func (s *APIServer) handleTaskByID(w http.ResponseWriter, r *http.Request) {
	// Extract task ID from path: /tasks/{id}
	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) != 2 || pathParts[0] != "tasks" {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	taskID := pathParts[1]

	switch r.Method {
	case http.MethodGet:
		s.handleGetTaskByID(w, r, taskID)
	case http.MethodPatch:
		s.handleUpdateTask(w, r, taskID)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleGetTaskByID returns detailed information about a specific task.
func (s *APIServer) handleGetTaskByID(w http.ResponseWriter, r *http.Request, taskID string) {
	// Get task from database
	task, err := s.Store.GetTask(taskID)
	if err != nil {
		http.Error(w, "task not found: "+err.Error(), http.StatusNotFound)
		return
	}

	// Get task result if available
	var result *storage.Result
	row := s.Store.DB.QueryRow(`SELECT found, plaintext FROM results WHERE task_id = $1`, taskID)
	var found bool
	var plaintext sql.NullString
	err = row.Scan(&found, &plaintext)
	if err == nil {
		// Result found in database
		result = &storage.Result{
			Found:     found,
			Plaintext: plaintext.String,
		}
	} else if err != sql.ErrNoRows {
		// Actual database error (not just "no rows")
		log.Printf("error querying result for task %s: %v", taskID, err)
	}
	// If err == sql.ErrNoRows, result stays nil (no result yet)

	// Get chunk statistics
	var totalChunks, completedChunks int
	s.Store.DB.QueryRow(`
		SELECT 
			COUNT(*) as total,
			COUNT(*) FILTER (WHERE status = 'done') as completed
		FROM chunks
		WHERE task_id = $1
	`, taskID).Scan(&totalChunks, &completedChunks)

	// Build detailed response
	response := TaskDetailResponse{
		ID:             task.ID,
		Hash:           task.Hash,
		HashType:       task.HashType,
		Mode:           task.Mode,
		Status:         task.Status,
		Charset:        task.Charset,
		MinLength:      func() int {
			if task.MinLength.Valid {
				return int(task.MinLength.Int64)
			}
			return 0
		}(),
		MaxLength:      func() int {
			if task.MaxLength.Valid {
				return int(task.MaxLength.Int64)
			}
			return 0
		}(),
		Wordlist:       task.Wordlist,
		TotalChunks:    totalChunks,
		CompletedChunks: completedChunks,
		Found:          result != nil && result.Found,
		Plaintext:      "",
		CreatedAt:      task.CreatedAt.Format(time.RFC3339),
	}

	if task.StartedAt.Valid {
		response.StartedAt = task.StartedAt.Time.Format(time.RFC3339)
	}
	if task.FinishedAt.Valid {
		response.FinishedAt = task.FinishedAt.Time.Format(time.RFC3339)
	}

	if result != nil {
		// Set plaintext from result (will be empty if found=false, or contain value if found=true)
		response.Plaintext = result.Plaintext
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("error encoding task detail response: %v", err)
	}
}

// handleUpdateTask updates a task's status (pause/stop).
func (s *APIServer) handleUpdateTask(w http.ResponseWriter, r *http.Request, taskID string) {
	var req UpdateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validate status
	validStatuses := map[string]bool{
		"pending":   true,
		"running":   true,
		"completed": true,
		"failed":    true,
		"cancelled": true,
	}
	if !validStatuses[req.Status] {
		http.Error(w, "invalid status. Must be one of: pending, running, completed, failed, cancelled", http.StatusBadRequest)
		return
	}

	// Update task status
	_, err := s.Store.DB.Exec(`UPDATE tasks SET status = $1 WHERE id = $2`, req.Status, taskID)
	if err != nil {
		http.Error(w, "failed to update task: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// If cancelling, also cancel all pending/assigned chunks
	if req.Status == "cancelled" {
		_, err = s.Store.DB.Exec(`
			UPDATE chunks 
			SET status = 'failed' 
			WHERE task_id = $1 AND status IN ('pending', 'assigned')
		`, taskID)
		if err != nil {
			log.Printf("warning: failed to cancel chunks for task %s: %v", taskID, err)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok", "message": "task updated"})
}

// handleWorkerByID handles GET (worker details) and DELETE (remove worker) requests.
func (s *APIServer) handleWorkerByID(w http.ResponseWriter, r *http.Request) {
	// Extract worker ID from path: /workers/{id}
	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) != 2 || pathParts[0] != "workers" {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	workerID := pathParts[1]

	switch r.Method {
	case http.MethodGet:
		s.handleGetWorkerByID(w, r, workerID)
	case http.MethodDelete:
		s.handleDeleteWorker(w, r, workerID)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleGetWorkerByID returns detailed information about a specific worker.
func (s *APIServer) handleGetWorkerByID(w http.ResponseWriter, r *http.Request, workerID string) {
	row := s.Store.DB.QueryRow(`
		SELECT id, first_seen, last_seen, status, hash_rate, current_task
		FROM workers
		WHERE id = $1
	`, workerID)

	var workerIDResult string
	var firstSeen, lastSeen time.Time
	var status, currentTask sql.NullString
	var hashRate sql.NullInt64
	err := row.Scan(&workerIDResult, &firstSeen, &lastSeen, &status, &hashRate, &currentTask)
	if err != nil {
		http.Error(w, "worker not found: "+err.Error(), http.StatusNotFound)
		return
	}

	hashRateValue := int64(0)
	if hashRate.Valid {
		hashRateValue = hashRate.Int64
	}

	// Get assigned chunks count
	var assignedChunks int
	s.Store.DB.QueryRow(`
		SELECT COUNT(*) 
		FROM chunks 
		WHERE assigned_worker = $1 AND status = 'assigned'
	`, workerID).Scan(&assignedChunks)

	statusValue := "active"
	if status.Valid {
		statusValue = status.String
	}

	response := WorkerDetailResponse{
		ID:            workerIDResult,
		FirstSeen:     firstSeen.Format(time.RFC3339),
		LastSeen:      lastSeen.Format(time.RFC3339),
		Status:        statusValue,
		HashRate:      hashRateValue,
		CurrentTask:   currentTask.String,
		AssignedChunks: assignedChunks,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleDeleteWorker removes a worker from the system.
func (s *APIServer) handleDeleteWorker(w http.ResponseWriter, r *http.Request, workerID string) {
	// Mark worker as inactive
	_, err := s.Store.DB.Exec(`UPDATE workers SET status = 'inactive' WHERE id = $1`, workerID)
	if err != nil {
		http.Error(w, "failed to remove worker: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Optionally: reset chunks assigned to this worker
	_, err = s.Store.DB.Exec(`
		UPDATE chunks 
		SET status = 'pending', assigned_worker = NULL, assigned_at = NULL
		WHERE assigned_worker = $1 AND status = 'assigned'
	`, workerID)
	if err != nil {
		log.Printf("warning: failed to reset chunks for worker %s: %v", workerID, err)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok", "message": "worker removed"})
}

// handleWordlists returns a list of available wordlist files.
func (s *APIServer) handleWordlists(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	wordlistDir := getenv("DHC_WORDLIST_DIR", "/app/wordlists")
	files, err := os.ReadDir(wordlistDir)
	if err != nil {
		http.Error(w, "failed to read wordlist directory: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var wordlists []WordlistInfo
	for _, file := range files {
		if !file.IsDir() {
			info, err := file.Info()
			if err != nil {
				continue
			}
			wordlists = append(wordlists, WordlistInfo{
				Name: file.Name(),
				Path: filepath.Join(wordlistDir, file.Name()),
				Size: info.Size(),
			})
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(wordlists)
}

// handleWordlistUpload handles wordlist file uploads.
func (s *APIServer) handleWordlistUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse multipart form (max 500MB for large wordlists)
	if err := r.ParseMultipartForm(500 << 20); err != nil {
		http.Error(w, "failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "no file provided: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Validate filename
	filename := header.Filename
	if filename == "" || strings.Contains(filename, "..") || strings.Contains(filename, "/") {
		http.Error(w, "invalid filename", http.StatusBadRequest)
		return
	}

	// Save file to wordlist directory
	wordlistDir := getenv("DHC_WORDLIST_DIR", "/app/wordlists")
	if err := os.MkdirAll(wordlistDir, 0755); err != nil {
		http.Error(w, "failed to create wordlist directory: "+err.Error(), http.StatusInternalServerError)
		return
	}

	filePath := filepath.Join(wordlistDir, filename)
	dst, err := os.Create(filePath)
	if err != nil {
		http.Error(w, "failed to create file: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		http.Error(w, "failed to save file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"message": "file uploaded successfully",
		"filename": filename,
		"path": filePath,
	})
}

// TaskDetailResponse represents detailed task information.
type TaskDetailResponse struct {
	ID             string `json:"id"`
	Hash           string `json:"hash"`
	HashType       string `json:"hash_type"`
	Mode           string `json:"mode"`
	Status         string `json:"status"`
	Charset        string `json:"charset,omitempty"`
	MinLength      int    `json:"min_length,omitempty"`
	MaxLength      int    `json:"max_length,omitempty"`
	Wordlist       string `json:"wordlist,omitempty"`
	TotalChunks    int    `json:"total_chunks"`
	CompletedChunks int   `json:"completed_chunks"`
	Found          bool   `json:"found"`
	Plaintext      string `json:"plaintext,omitempty"`
	CreatedAt      string `json:"created_at"`
	StartedAt      string `json:"started_at,omitempty"`
	FinishedAt     string `json:"finished_at,omitempty"`
}

// UpdateTaskRequest represents a task status update request.
type UpdateTaskRequest struct {
	Status string `json:"status"`
}

// WorkerDetailResponse represents detailed worker information.
type WorkerDetailResponse struct {
	ID            string `json:"id"`
	FirstSeen     string `json:"first_seen"`
	LastSeen      string `json:"last_seen"`
	Status        string `json:"status"`
	HashRate      int64  `json:"hash_rate"`
	CurrentTask   string `json:"current_task,omitempty"`
	AssignedChunks int   `json:"assigned_chunks"`
}

// WordlistInfo represents information about a wordlist file.
type WordlistInfo struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Size int64  `json:"size"`
}

