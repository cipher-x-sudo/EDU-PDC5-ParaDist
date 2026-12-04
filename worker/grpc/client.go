package grpcclient

import (
	"context"
	"time"

	pb "dhc/proto/control"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Client is a high-level wrapper around the gRPC ControlService client.
//
// This client simplifies worker-to-master communication by:
//   - Managing the gRPC connection lifecycle
//   - Storing worker identity for all requests
//   - Providing convenient methods that match worker workflow needs
//   - Handling connection errors gracefully
type Client struct {
	WorkerID string
	conn     *grpc.ClientConn
	svc      pb.ControlServiceClient
}

// New establishes a connection to the master and registers the worker.
//
// This function:
//   1. Creates a gRPC connection to the master at the specified address
//   2. Registers the worker with the master (required before requesting work)
//   3. Returns a ready-to-use client instance
//
// Parameters:
//   - ctx: context controlling connection timeout and cancellation
//   - addr: master gRPC endpoint address (e.g., "localhost:50051")
//   - workerID: unique identifier for this worker
//
// Returns:
//   - *Client: initialized client ready for use
//   - error: connection or registration failure
//
// Note: The connection uses insecure credentials (no TLS). For production
// deployments, consider using TLS credentials.
func New(ctx context.Context, addr, workerID string) (*Client, error) {
	conn, err := grpc.DialContext(
		ctx,
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	svc := pb.NewControlServiceClient(conn)

	// Register worker with master before allowing work requests
	if _, err := svc.RegisterWorker(ctx, &pb.RegisterRequest{
		WorkerId: workerID,
	}); err != nil {
		_ = conn.Close()
		return nil, err
	}

	return &Client{
		WorkerID: workerID,
		conn:     conn,
		svc:      svc,
	}, nil
}

// Close gracefully shuts down the underlying gRPC connection.
//
// This should be called when the worker is shutting down to ensure
// proper cleanup of network resources.
//
// Returns:
//   - error: connection close error (if any)
func (c *Client) Close() error {
	if c == nil || c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

// RequestChunk requests the next available work chunk from the master.
//
// Workers call this method repeatedly in a loop to continuously receive
// work assignments. If no chunks are available, the response will have
// Assigned=false, and the worker should retry after a short delay.
//
// Parameters:
//   - ctx: request context for timeout and cancellation
//
// Returns:
//   - *pb.ChunkResponse: chunk assignment with execution details, or
//     response with Assigned=false if no work is available
//   - error: network or server error
func (c *Client) RequestChunk(ctx context.Context) (*pb.ChunkResponse, error) {
	return c.svc.RequestChunk(ctx, &pb.ChunkRequest{
		WorkerId: c.WorkerID,
	})
}

// SubmitResult submits the result of chunk execution to the master.
//
// This method is called after a worker completes processing a chunk,
// regardless of whether the hash was found. The master uses this information
// to track progress and update task status.
//
// Parameters:
//   - ctx: request context for timeout and cancellation
//   - taskID: identifier of the parent task
//   - chunkID: identifier of the completed chunk
//   - found: whether the target hash was successfully cracked
//   - plaintext: recovered password (empty if not found)
//   - lastProgress: number of candidates tested (for progress tracking)
//
// Returns:
//   - error: network or server error if submission fails
func (c *Client) SubmitResult(
	ctx context.Context,
	taskID string,
	chunkID string,
	found bool,
	plaintext string,
	lastProgress uint64,
) error {
	_, err := c.svc.SubmitResult(ctx, &pb.ResultRequest{
		WorkerId:     c.WorkerID,
		TaskId:       taskID,
		ChunkId:      chunkID,
		Found:        found,
		Plaintext:    plaintext,
		LastProgress: lastProgress,
	})
	return err
}

// Heartbeat sends a periodic heartbeat to the master with performance metrics.
//
// Workers should call this method regularly (e.g., after each chunk) to:
//   - Indicate the worker is alive and responsive
//   - Report current hashing performance (hashes per second)
//
// This method uses a short-lived context (1 second timeout) to avoid
// blocking the worker's main work loop if the master is slow to respond.
//
// Parameters:
//   - rate: current hash rate in hashes per second
//
// Note: Errors are silently ignored to prevent heartbeat failures from
// disrupting the worker's main execution loop.
func (c *Client) Heartbeat(rate int64) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	_, _ = c.svc.Heartbeat(ctx, &pb.HeartbeatRequest{
		WorkerId: c.WorkerID,
		HashRate: rate,
	})
}
