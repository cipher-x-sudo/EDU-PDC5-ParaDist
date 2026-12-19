package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"dhc/worker/engine"
	grpcclient "dhc/worker/grpc"
)

// main is the entry point for the DHC worker process.
//
// The worker operates in a continuous loop:
//   1. Connects to the master control plane via gRPC
//   2. Registers itself with the master
//   3. Continuously requests work chunks
//   4. Executes assigned chunks using the hash cracking engine
//   5. Submits results back to the master
//   6. Sends periodic heartbeats with performance metrics
//
// Configuration is provided via environment variables:
//   - DHC_CTRL_ADDR: master gRPC endpoint (default: "localhost:50051")
//   - DHC_WORKER_ID: unique worker identifier (default: container hostname)
//   - DHC_GPU: set to "1" to crack chunks with hashcat on the GPU (falls back to CPU on error)
//
// The worker gracefully shuts down on SIGINT or SIGTERM signals.
func main() {
	// Load configuration from environment variables
	ctrlAddr := getenv("DHC_CTRL_ADDR", "localhost:50051")
	hostname, _ := os.Hostname()
	workerID := getenv("DHC_WORKER_ID", hostname)
	useGPU := os.Getenv("DHC_GPU") == "1"

	// Connect to master control plane with connection timeout
	// This ensures the worker fails fast if the master is unreachable
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client, err := grpcclient.New(ctx, ctrlAddr, workerID)
	if err != nil {
		log.Fatal("failed to connect to control server:", err)
	}
	defer client.Close()

	log.Printf("worker %s connected to master at %s", workerID, ctrlAddr)

	// Set up graceful shutdown handling
	// The worker will exit cleanly when receiving SIGINT or SIGTERM
	loopCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Main work loop: continuously request and process chunks
	for {
		// Check for shutdown signal
		select {
		case <-loopCtx.Done():
			log.Println("worker shutting down")
			return
		default:
		}

		// Request next available chunk from master
		reqCtx, reqCancel := context.WithTimeout(loopCtx, 5*time.Second)
		resp, err := client.RequestChunk(reqCtx)
		reqCancel()

		if err != nil {
			log.Printf("error requesting chunk: %v", err)
			time.Sleep(2 * time.Second)
			continue
		}

		// If no chunk is available, wait before retrying
		if !resp.Assigned {
			time.Sleep(2 * time.Second)
			continue
		}

		// Execute the assigned chunk and measure performance
		startTime := time.Now()
		var found bool
		var plaintext string
		var tested uint64
		if useGPU && resp.Mode == "wordlist" {
			var gpuErr error
			found, plaintext, tested, gpuErr = engine.ExecuteGPU(resp)
			if gpuErr != nil {
				log.Printf("GPU engine failed, falling back to CPU: %v", gpuErr)
				found, plaintext, tested = engine.Execute(resp)
			}
		} else {
			found, plaintext, tested = engine.Execute(resp)
		}
		elapsed := time.Since(startTime)

		// Calculate and send hash rate to master
		// Hash rate helps the master monitor worker performance
		hashRate := int64(0)
		if elapsed > 0 {
			hashRate = int64(float64(tested) / elapsed.Seconds())
		}
		client.Heartbeat(hashRate)

		// Submit result back to master
		// This includes whether the hash was found, the plaintext (if found),
		// and the number of candidates tested for progress tracking
		resCtx, resCancel := context.WithTimeout(loopCtx, 5*time.Second)
		err = client.SubmitResult(
			resCtx,
			resp.TaskId,
			resp.ChunkId,
			found,
			plaintext,
			tested,
		)
		if err != nil {
			log.Printf("error submitting result: %v", err)
		}
		resCancel()

		// Log chunk completion status
		if found {
			log.Printf("chunk %s completed: hash found! plaintext=%s", resp.ChunkId, plaintext)
		} else {
			log.Printf("chunk %s completed: no match (tested %d candidates)", resp.ChunkId, tested)
		}
	}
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
