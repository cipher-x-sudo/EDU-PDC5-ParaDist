package grpcserver

import (
	"context"
	"errors"

	"dhc/master/storage"
	pb "dhc/proto/control"
)

// Server implements the gRPC ControlService interface for the master node.
//
// This server handles all worker-to-master communication:
//   - Worker registration and lifecycle management
//   - Work chunk assignment with atomic locking
//   - Result submission and task completion tracking
//   - Performance monitoring via heartbeats
//
// All database operations are delegated to the embedded storage.Store instance.
type Server struct {
	pb.UnimplementedControlServiceServer
	Store *storage.Store
}

// RegisterWorker handles worker registration requests.
//
// When a worker first connects, it calls this method to register itself
// with the master. The master records the worker's ID and updates its
// last_seen timestamp to track active workers in the cluster.
//
// Parameters:
//   - ctx: request context (may be used for cancellation/timeout)
//   - req: registration request containing worker ID
//
// Returns:
//   - *pb.RegisterResponse: success/failure status
//   - error: database error if registration fails
func (s *Server) RegisterWorker(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	if err := s.Store.RegisterWorker(req.WorkerId); err != nil {
		return &pb.RegisterResponse{Ok: false}, err
	}
	return &pb.RegisterResponse{Ok: true}, nil
}

// RequestChunk assigns the next available work chunk to a requesting worker.
//
// This method uses atomic database locking (FOR UPDATE SKIP LOCKED) to ensure
// that each chunk is assigned to exactly one worker, even under high concurrency.
// If no chunks are available, it returns a response with Assigned=false.
//
// The response includes all information needed for the worker to execute the chunk:
//   - Chunk boundaries (start/end indices)
//   - Task configuration (hash, hash type, mode)
//   - Mode-specific parameters (charset for brute-force, wordlist path for wordlist)
//
// Parameters:
//   - ctx: request context (may be used for cancellation/timeout)
//   - req: chunk request containing worker ID
//
// Returns:
//   - *pb.ChunkResponse: chunk assignment with full execution details, or
//     response with Assigned=false if no work is available
//   - error: database error if assignment fails
func (s *Server) RequestChunk(ctx context.Context, req *pb.ChunkRequest) (*pb.ChunkResponse, error) {
	chunk, task, err := s.Store.AssignNextChunk(req.WorkerId)
	if err != nil {
		// Check if error is "no chunks available" vs actual database error
		var noChunks *storage.NoChunksAvailable
		if errors.As(err, &noChunks) {
			return &pb.ChunkResponse{Assigned: false}, nil
		}
		// Actual database error - return it
		return &pb.ChunkResponse{}, err
	}

	// No chunks available - inform worker to retry later
	if chunk == nil || task == nil {
		return &pb.ChunkResponse{Assigned: false}, nil
	}

	// Convert nullable min_length and max_length to int32
	// For wordlist tasks, these will be 0 (default for int32)
	var minLength, maxLength int32
	if task.MinLength.Valid {
		minLength = int32(task.MinLength.Int64)
	}
	if task.MaxLength.Valid {
		maxLength = int32(task.MaxLength.Int64)
	}

	// Return complete chunk configuration for worker execution
	return &pb.ChunkResponse{
		Assigned:   true,
		ChunkId:    chunk.ID,
		TaskId:     chunk.TaskID,
		StartIndex: chunk.Start,
		EndIndex:   chunk.End,
		Length:     int32(chunk.Length),
		Hash:       task.Hash,
		HashType:   task.HashType,
		Mode:       task.Mode,
		Charset:    task.Charset,
		MinLength:  minLength,
		MaxLength:  maxLength,
		Wordlist:   task.Wordlist,
	}, nil
}

// SubmitResult handles a worker's result submission after completing a chunk.
//
// This function:
//   1. Saves the result (found status and plaintext if found) to the database
//   2. Marks the completed chunk as finished
//   3. If the hash was found, marks the entire task as completed
//
// Parameters:
//   - ctx: request context (may be used for cancellation/timeout)
//   - req: result submission containing task/chunk IDs, found status, and plaintext
//
// Returns:
//   - *pb.ResultResponse: success/failure status
//   - error: database error if result cannot be saved
func (s *Server) SubmitResult(ctx context.Context, req *pb.ResultRequest) (*pb.ResultResponse, error) {
	// Save the result to the results table
	if err := s.Store.SaveResult(req.TaskId, req.Plaintext, req.Found); err != nil {
		return &pb.ResultResponse{Ok: false}, err
	}

	// Mark the completed chunk as finished
	if err := s.Store.MarkChunkComplete(req.ChunkId, 0); err != nil {
		return &pb.ResultResponse{Ok: false}, err
	}

	// If hash was found, mark the entire task as completed
	// This allows early termination - remaining chunks can be cancelled
	if req.Found {
		if err := s.Store.MarkTaskComplete(req.TaskId); err != nil {
			return &pb.ResultResponse{Ok: false}, err
		}
	} else {
		// Check if all chunks for this task are complete
		// If so, mark task as completed even if hash wasn't found
		allComplete, err := s.Store.CheckAllChunksComplete(req.TaskId)
		if err != nil {
			return &pb.ResultResponse{Ok: false}, err
		}
		if allComplete {
			if err := s.Store.MarkTaskComplete(req.TaskId); err != nil {
				return &pb.ResultResponse{Ok: false}, err
			}
		}
	}

	return &pb.ResultResponse{Ok: true}, nil
}

// Heartbeat updates the worker's last_seen timestamp and hash rate.
// Workers send this periodically to let the master know they are alive.
func (s *Server) Heartbeat(ctx context.Context, req *pb.HeartbeatRequest) (*pb.HeartbeatResponse, error) {
	// Delegate to storage layer helper so all worker heartbeat logic
	// remains centralized in the storage package.
	err := s.Store.UpdateHeartbeat(req.WorkerId, req.HashRate)
	if err != nil {
		return &pb.HeartbeatResponse{Ok: false}, err
	}

	return &pb.HeartbeatResponse{Ok: true}, nil
}
