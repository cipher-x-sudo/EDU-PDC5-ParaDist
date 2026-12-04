package api

import (
	"log"
	"net/http"
	"os"
	"time"

	"dhc/master/storage"
)

// APIServer provides HTTP handlers for the master's REST API.
//
// The server exposes endpoints for task management and system monitoring.
// All handlers share access to the storage layer for database operations.
type APIServer struct {
	Store *storage.Store
}

// Start initializes and starts the REST API server.
//
// This function:
//   - Creates an APIServer instance with the provided storage
//   - Registers all HTTP route handlers
//   - Starts listening on the specified address in a goroutine
//   - Returns the http.Server instance for graceful shutdown
//
// Parameters:
//   - store: database store instance for all handlers
//   - addr: network address to listen on (e.g., ":8080")
//
// Returns:
//   - *http.Server: server instance that can be shut down gracefully
func Start(store *storage.Store, addr string) *http.Server {
	s := &APIServer{Store: store}

	mux := http.NewServeMux()
	// Health check endpoint
	mux.HandleFunc("/health", s.handleHealth)
	// Task endpoints
	mux.HandleFunc("/tasks", s.handleTasks)
	mux.HandleFunc("/tasks/", s.handleTaskByID)
	// Worker endpoints
	mux.HandleFunc("/workers", s.handleWorkers)
	mux.HandleFunc("/workers/", s.handleWorkerByID)
	// Wordlist endpoints
	mux.HandleFunc("/wordlists", s.handleWordlists)
	mux.HandleFunc("/wordlists/upload", s.handleWordlistUpload)

	// Add CORS middleware for frontend access
	handler := corsMiddleware(mux)

	// Create server with timeouts
	// Increased timeouts for large file uploads (wordlists can be large)
	server := &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  5 * time.Minute,  // Increased for large file uploads
		WriteTimeout: 5 * time.Minute,  // Increased for large file uploads
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Println("REST API listening on", addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("REST API server error:", err)
		}
	}()

	return server
}

// handleHealth provides a simple health check endpoint.
func (s *APIServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Simple health check - just verify the server is responding
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

// corsMiddleware adds CORS headers to allow frontend access.
func corsMiddleware(next http.Handler) http.Handler {
	// Get allowed origin from environment variable, default to localhost for development
	allowedOrigin := getenv("DHC_CORS_ORIGIN", "http://localhost:3000")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set CORS headers
		w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// Handle preflight requests
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// getenv retrieves an environment variable value, returning a default if unset.
func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
