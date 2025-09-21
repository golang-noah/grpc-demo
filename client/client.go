package main

import (
	"context"
	"log"
	hello "my-grpc/proto/hello"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func sayHello(client hello.HelloServiceClient, name string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	resp, err := client.SayHello(ctx, &hello.HelloRequest{Name: name})
	if err != nil {
		log.Fatalf("failed to say hello: %v", err)
	}
	log.Printf("Received response: %v", resp)
}

func main() {
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to dial: %v", err)
	}
	defer conn.Close()

	client := hello.NewHelloServiceClient(conn)
	names := []string{"John", "Jane", "Jim", "Jill"}
	for _, name := range names {
		sayHello(client, name)
	}
}
