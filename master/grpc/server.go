package grpcserver

import (
	"log"
	"net"

	"google.golang.org/grpc"

	"dhc/master/storage"
	pb "dhc/proto/control"
)

// Start initializes and launches the gRPC control plane server.
//
// This server handles all worker communication including:
//   - Worker registration
//   - Chunk assignment requests
//   - Result submissions
//   - Heartbeat updates
//
// The server uses the provided storage instance for all database operations.
// This function starts the server in a goroutine and returns it for graceful shutdown.
//
// Parameters:
//   - store: database store instance for all handlers
//   - addr: network address to listen on (e.g., ":50051")
//
// Returns:
//   - *grpc.Server: server instance that can be shut down gracefully
func Start(store *storage.Store, addr string) *grpc.Server {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", addr, err)
	}

	server := grpc.NewServer()
	pb.RegisterControlServiceServer(server, &Server{
		Store: store,
	})

	// Start server in goroutine
	go func() {
		log.Println("gRPC control plane listening on", addr)
		if err := server.Serve(lis); err != nil {
			log.Fatal("gRPC server error:", err)
		}
	}()

	return server
}
