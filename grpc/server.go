package main

import (
	"context"
	"log"
	"net"

	"hello-app/pb" // This refers to the folder created by protoc

	"google.golang.org/grpc"
)

// server is used to implement the Greeter service defined in the proto.
type server struct {
	pb.UnimplementedGreeterServer
}

// SayHello implements the GreeterServer interface.
func (s *server) SayHello(ctx context.Context, in *pb.HelloRequest) (*pb.HelloResponse, error) {
	log.Printf("Received request from client: %s", in.GetName())
	return &pb.HelloResponse{
		Greeting: "Hello " + in.GetName() + "! This is the Server at 192.168.0.120.",
	}, nil
}

func main() {
	// 1. Listen on a specific port (50051 is the gRPC default)
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// 2. Create a new gRPC server instance
	s := grpc.NewServer()

	// 3. Register our 'server' struct with the gRPC server
	pb.RegisterGreeterServer(s, &server{})

	log.Printf("Server is starting on :50051...")

	// 4. Start serving requests
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
