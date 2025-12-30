package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ecom/users-service/api/proto"
	"ecom/users-service/internal/adapter/handler"
	grpchandler "ecom/users-service/internal/adapter/handler"
	"ecom/users-service/internal/adapter/write_repository"
	"ecom/users-service/internal/config"
	"ecom/users-service/internal/core/command"
	"ecom/users-service/internal/core/query"
	"ecom/users-service/internal/event_handler"
	"ecom/users-service/internal/infrastructure/telemetry"
	"ecom/users-service/internal/messaging/kafka"

	_ "github.com/lib/pq"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
	"google.golang.org/grpc"
)

var logger *slog.Logger

func main() {
	cfg, err := config.LoadConfig("configs/config.dev.yaml")
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// init tracer
	tp, err := telemetry.InitTracer(cfg.Observability.JaegerEndpoint, cfg.Service.Name, logger)
	if err != nil {
		logger.Error("init tracer failed", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := tp.Shutdown(context.Background()); err != nil {
			logger.Error("Error shutting down tracer provider", "error", err)
		}
	}()

	tracer := otel.Tracer(cfg.Service.Name)

	// db
	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.Database.User, cfg.Database.Password,
		cfg.Database.Host, cfg.Database.Port,
		cfg.Database.Name, cfg.Database.SSLMode,
	)
	jwtSecret := cfg.Auth.JWTSecret

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		logger.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		logger.Error("Failed to ping database", "error", err)
		os.Exit(1)
	}

	userRepo, err := write_repository.NewPostgresUserRepository(db)
	if err != nil {
		logger.Error("Failed to create user repository", "error", err)
		os.Exit(1)
	}

	// --- Event Consumers ---
	kafkaBroker := kafka.NewBroker(kafka.Config{Brokers: []string{cfg.Kafka.Broker}}, logger)
	defer kafkaBroker.Close()

	orderConsumer := event_handler.NewOrderConsumer(kafkaBroker, logger)
	go orderConsumer.Start(context.Background())

	// --- Handlers ---
	createUserHandler := command.NewCreateUserHandler(userRepo)
	loginUserHandler := command.NewLoginUserHandler(userRepo, jwtSecret)
	getUserHandler := query.NewGetUserByIDHandler(userRepo)

	// gRPC server
	go func() {
		lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Service.GrpcPort))
		if err != nil {
			log.Fatalf("Failed to listen for gRPC: %v", err)
		}
		grpcServer := grpc.NewServer()
		proto.RegisterUserServiceServer(grpcServer, grpchandler.NewGRPCServer(createUserHandler, getUserHandler))
		logger.Info("User service (gRPC) starting", "port", cfg.Service.GrpcPort)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Failed to serve gRPC: %v", err)
		}
	}()

	// HTTP server + routes
	mux := http.NewServeMux()

	metricsPath := cfg.Observability.PrometheusMetricsPath
	if metricsPath == "" {
		metricsPath = "/metrics"
	}
	mux.Handle(metricsPath, promhttp.Handler())

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	userHTTPHandler := handler.NewUserHTTPHandler(createUserHandler, loginUserHandler, getUserHandler)

	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		userHTTPHandler.HandleLoginUser(w, r)
	})
	mux.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			userHTTPHandler.HandleCreateUser(w, r)
			return
		}
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})
	mux.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			userHTTPHandler.HandleGetUser(w, r)
			return
		}
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})

	wrapped := telemetry.MetricsAndTracingMiddleware(tracer)(mux)

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Service.HttpPort),
		Handler: wrapped,
	}

	go func() {
		logger.Info("User service (HTTP) starting", "port", cfg.Service.HttpPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Failed to start HTTP server", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down server...")

	ctxShutdown, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	if err := server.Shutdown(ctxShutdown); err != nil {
		logger.Error("Server shutdown failed", "error", err)
	}
}
