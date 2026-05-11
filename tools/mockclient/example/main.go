package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"gripmock-faker-lab/tools/mockclient"
)

func main() {
	client, err := mockclient.NewClient(
		"localhost:4770",
		mockclient.WithRestURL("http://localhost:4771"),
		mockclient.WithDefaultPriority(250),
	)
	if err != nil {
		log.Fatalf("create mock client: %v", err)
	}
	defer func() {
		_ = client.Close()
	}()

	mockID, err := client.
		For("grpc.health.v1.Health", "Check").
		Input(&healthpb.HealthCheckRequest{Service: "mockclient-demo"}).
		Output(&healthpb.HealthCheckResponse{Status: healthpb.HealthCheckResponse_NOT_SERVING})
	if err != nil {
		log.Fatalf("register mock: %v", err)
	}
	binding, ok := client.Lookup(mockID)
	if !ok {
		log.Fatalf("lookup binding: not found for %s", mockID)
	}

	conn, err := grpc.NewClient(
		"passthrough:///localhost:4770",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("dial grpc: %v", err)
	}
	defer func() {
		_ = conn.Close()
	}()

	health := healthpb.NewHealthClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ctx = mockclient.BindContext(ctx, mockID)

	resp, err := health.Check(ctx, &healthpb.HealthCheckRequest{Service: "mockclient-demo"})
	if err != nil {
		log.Fatalf("check health: %v", err)
	}

	fmt.Printf("mockID=%s mapped=%s/%s status=%s\n", mockID, binding.Service, binding.Method, resp.GetStatus().String())
}
