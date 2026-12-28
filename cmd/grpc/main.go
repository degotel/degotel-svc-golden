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
	"vectorako-svc-golden/internal/domain/contracts"
	infrastructuregrpc "vectorako-svc-golden/internal/infrastructure/grpc"
	"vectorako-svc-golden/internal/infrastructure/persistence"
	"vectorako-svc-golden/internal/infrastructure/telemetry"
)

func main() {
	serverAddress := os.Getenv("SERVER_ADDRESS")
	if serverAddress == "" {
		log.Fatal("SERVER_ADDRESS is required")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger, shutdownLogs := initializeLogger(ctx)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdownLogs(shutdownCtx); err != nil {
			log.Printf("shutdown logs provider: %v", err)
		}
	}()

	repo, shutdownRepo := initializeRepository(ctx)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdownRepo(shutdownCtx); err != nil {
			log.Printf("shutdown mongo persistence: %v", err)
		}
	}()

	createService := application.NewCreateService(repo, logger)
	updateService := application.NewUpdateService(repo, logger)
	deleteService := application.NewDeleteService(repo, logger)
	getService := application.NewGetService(repo, logger)
	listService := application.NewListService(repo, logger)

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
		logger.InfoContext(ctx, "starting grpc server", "addr", serverAddress, "service", "vectorako-svc-golden")
		errCh <- server.Serve(listener)
	}()

	select {
	case <-ctx.Done():
		log.Printf("shutting down grpc server...")
		server.GracefulStop()
		if err := <-errCh; err != nil && !errors.Is(err, grpcgo.ErrServerStopped) {
			log.Fatalf("grpc server error: %v", err)
		}
	case err := <-errCh:
		if err != nil && !errors.Is(err, grpcgo.ErrServerStopped) {
			log.Fatalf("grpc server error: %v", err)
		}
	}
}

func initializeLogger(ctx context.Context) (contracts.Logger, func(context.Context) error) {
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") == "" {
		log.Fatal("OTEL_EXPORTER_OTLP_ENDPOINT is required")
	}

	telemetryLogger, shutdownLogs, err := telemetry.InitLogger(ctx, "vectorako-svc-golden")
	if err != nil {
		log.Fatalf("init telemetry logs: %v", err)
	}

	return telemetryLogger, shutdownLogs
}

func initializeRepository(ctx context.Context) (contracts.Persistence, func(context.Context) error) {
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

	repo, err := persistence.NewMongoRepository(ctx, persistence.Config{
		URI:        databaseDSN,
		Database:   databaseName,
		Collection: databaseCollection,
		Timeout:    5 * time.Second,
	})
	if err != nil {
		log.Fatalf("init mongo persistence: %v", err)
	}

	return repo, repo.Close
}
