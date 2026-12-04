package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"dhc/master/api"
	grpcserver "dhc/master/grpc"
	"dhc/master/storage"
)

// main initializes and runs the Distributed Hash Cracker (DHC) master node.
//
// The master serves as the control plane for the distributed hash cracking system:
//   - Manages task creation and chunk assignment via REST API
//   - Coordinates worker registration and work distribution via gRPC
//   - Tracks task progress and results in PostgreSQL
//   - Handles graceful shutdown on system signals
//
// Configuration is provided via environment variables:
//   - DHC_DB_DSN: PostgreSQL connection string (default: localhost connection)
//   - DHC_GRPC_ADDR: gRPC server listen address (default: ":50051")
//   - DHC_HTTP_ADDR: HTTP REST API listen address (default: ":8080")
//
// The master starts both servers in goroutines and blocks waiting for
// shutdown signals (SIGINT or SIGTERM).
func main() {
	// Load configuration from environment variables with sensible defaults
	dsn := getenv("DHC_DB_DSN", "postgres://dhc_user:dhc_pass@localhost:5432/dhc?sslmode=disable")
	grpcAddr := getenv("DHC_GRPC_ADDR", ":50051")
	httpAddr := getenv("DHC_HTTP_ADDR", ":8080")

	// Initialize database connection
	// This will terminate the program if the database is unreachable
	store := storage.Open(dsn)
	log.Println("database connection established")

	// Start gRPC server for worker coordination
	// Workers connect here to register, request chunks, and submit results
	grpcSrv := grpcserver.Start(store, grpcAddr)

	// Start REST API server for task submission
	// Clients use this endpoint to create new cracking tasks
	httpSrv := api.Start(store, httpAddr)

	// Set up graceful shutdown handling
	// Wait for SIGINT (Ctrl+C) or SIGTERM (kill signal)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Println("master initialized, waiting for shutdown signal...")
	<-ctx.Done()
	log.Println("shutting down master process")

	// Graceful shutdown with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Shutdown HTTP server
	log.Println("shutting down REST API server...")
	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		log.Printf("REST API server shutdown error: %v", err)
	}

	// Shutdown gRPC server
	log.Println("shutting down gRPC server...")
	grpcSrv.GracefulStop()

	log.Println("master shutdown complete")
}

// getenv retrieves an environment variable value, returning a default if unset.
//
// Parameters:
//   - key: environment variable name
//   - def: default value to return if key is not set or empty
//
// Returns:
//   - string: environment variable value or default
func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
