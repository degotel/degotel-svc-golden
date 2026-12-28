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

	"go.opentelemetry.io/otel"
	otelcodes "go.opentelemetry.io/otel/codes"
	oteltrace "go.opentelemetry.io/otel/trace"
	grpcgo "google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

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

	repo, shutdownRepo := initializeRepository(ctx)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdownRepo(shutdownCtx); err != nil {
			log.Printf("shutdown mongo persistence: %v", err)
		}
	}()

	logger, shutdownLogs := initializeLogger(ctx)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdownLogs(shutdownCtx); err != nil {
			log.Printf("shutdown logs provider: %v", err)
		}
	}()

	metrics, shutdownMetrics := initializeMetrics(ctx)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdownMetrics(shutdownCtx); err != nil {
			logger.ErrorContext(context.Background(), "shutdown metrics failed", "error", err)
		}
	}()

	tracer, shutdownTracer := initializeTracer(ctx)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdownTracer(shutdownCtx); err != nil {
			logger.ErrorContext(context.Background(), "shutdown tracer failed", "error", err)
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

	server := grpcgo.NewServer(
		grpcgo.ChainUnaryInterceptor(
			traceGRPC(tracer),
			recordGRPCMetrics(metrics),
		),
	)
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

type metadataCarrier metadata.MD

func (mc metadataCarrier) Get(key string) string {
	vals := metadata.MD(mc).Get(key)
	if len(vals) == 0 {
		return ""
	}
	return vals[0]
}

func (mc metadataCarrier) Set(key, val string) {
	metadata.MD(mc).Set(key, val)
}

func (mc metadataCarrier) Keys() []string {
	keys := make([]string, 0, len(mc))
	for k := range mc {
		keys = append(keys, k)
	}
	return keys
}

func traceGRPC(tracer contracts.Tracer) grpcgo.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpcgo.UnaryServerInfo,
		handler grpcgo.UnaryHandler,
	) (any, error) {
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			ctx = otel.GetTextMapPropagator().Extract(ctx, metadataCarrier(md))
		}

		ctx, span := tracer.Start(ctx, info.FullMethod)
		defer span.End()

		resp, err := handler(ctx, req)
		if err != nil && status.Code(err) != codes.OK {
			span.RecordError(err)
			if otelSpan := oteltrace.SpanFromContext(ctx); otelSpan.SpanContext().IsValid() {
				otelSpan.SetStatus(otelcodes.Error, err.Error())
			}
		}

		return resp, err
	}
}

func recordGRPCMetrics(metrics contracts.Metrics) grpcgo.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpcgo.UnaryServerInfo,
		handler grpcgo.UnaryHandler,
	) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)

		statusLabel := "ok"
		if err != nil && status.Code(err) != codes.OK {
			statusLabel = "error"
		}

		durationMs := float64(time.Since(start)) / float64(time.Millisecond)
		metrics.RecordRequest(ctx, "grpc", info.FullMethod, statusLabel, durationMs)
		return resp, err
	}
}

func initializeTracer(ctx context.Context) (*telemetry.Tracer, func(context.Context) error) {
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") == "" {
		log.Fatal("OTEL_EXPORTER_OTLP_ENDPOINT is required")
	}

	tracer, err := telemetry.InitTracer(ctx, "vectorako-svc-golden")
	if err != nil {
		log.Fatalf("init telemetry tracer: %v", err)
	}

	return tracer, tracer.Shutdown
}

func initializeMetrics(ctx context.Context) (contracts.Metrics, func(context.Context) error) {
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") == "" {
		log.Fatal("OTEL_EXPORTER_OTLP_ENDPOINT is required")
	}

	metrics, err := telemetry.InitMetrics(ctx, "vectorako-svc-golden")
	if err != nil {
		log.Fatalf("init telemetry metrics: %v", err)
	}

	return metrics, metrics.Shutdown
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
