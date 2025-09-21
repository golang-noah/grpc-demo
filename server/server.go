package main

import (
	"context"
	"log"
	hello "my-grpc/proto/hello"
	"net"

	"google.golang.org/grpc"
)

type helloServer struct {
	hello.UnimplementedHelloServiceServer
}

func (s *helloServer) SayHello(ctx context.Context, req *hello.HelloRequest) (*hello.HelloResponse, error) {
	log.Printf("Received request: %v", req)
	return &hello.HelloResponse{Message: "Hello, " + req.Name}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	hello.RegisterHelloServiceServer(s, &helloServer{})
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
