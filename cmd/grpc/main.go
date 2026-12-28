package main

import (
	"context"
	"errors"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	grpcgo "google.golang.org/grpc"

	"vectorako-svc-golden/internal/application"
	infrastructuregrpc "vectorako-svc-golden/internal/infrastructure/grpc"
	"vectorako-svc-golden/internal/infrastructure/persistence"
)

func main() {
	serverAddress := os.Getenv("SERVER_ADDRESS")
	if serverAddress == "" {
		log.Fatal("SERVER_ADDRESS is required")
	}

	databaseDSN := os.Getenv("DATABASE_DSN")
	if databaseDSN == "" {
		log.Fatal("DATABASE_DSN is required")
	}

	databaseName := os.Getenv("DATABASE_NAME")
	if databaseName == "" {
		log.Fatal("DATABASE_NAME is required")
	}

	databaseCollection := os.Getenv("DATABASE_COLLECTION")
	if databaseCollection == "" {
		log.Fatal("DATABASE_COLLECTION is required")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	repo, err := persistence.NewMongoRepository(ctx, persistence.Config{
		URI:        databaseDSN,
		Database:   databaseName,
		Collection: databaseCollection,
		Timeout:    5 * time.Second,
	})
	if err != nil {
		log.Fatalf("init mongo persistence: %v", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = repo.Close(shutdownCtx)
	}()

	createService := application.NewCreateService(repo)
	updateService := application.NewUpdateService(repo)
	deleteService := application.NewDeleteService(repo)
	getService := application.NewGetService(repo)
	listService := application.NewListService(repo)

	listener, err := net.Listen("tcp", serverAddress)
	if err != nil {
		log.Fatalf("listen on %s: %v", serverAddress, err)
	}

	server := grpcgo.NewServer()
	infrastructuregrpc.RegisterFaqServiceServer(server, infrastructuregrpc.NewServer(
		createService,
		updateService,
		deleteService,
		getService,
		listService,
	))

	errCh := make(chan error, 1)
	go func() {
		log.Printf("grpc server listening on %s", serverAddress)
		errCh <- server.Serve(listener)
	}()

	select {
	case <-ctx.Done():
		server.GracefulStop()
	case err := <-errCh:
		if err != nil && !errors.Is(err, grpcgo.ErrServerStopped) {
			log.Fatalf("grpc server error: %v", err)
		}
	}
}
