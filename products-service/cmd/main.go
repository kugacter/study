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

	"ecom/products-service/api/proto"
	"ecom/products-service/internal/adapter/event_handler"
	"ecom/products-service/internal/adapter/handler"
	httpHandler "ecom/products-service/internal/adapter/handler/http"
	"ecom/products-service/internal/adapter/read_repository"
	"ecom/products-service/internal/adapter/write_repository"
	"ecom/products-service/internal/config"
	"ecom/products-service/internal/core/command"
	"ecom/products-service/internal/core/query"
	"ecom/products-service/internal/messaging/kafka"
	"ecom/products-service/internal/middleware"
	"ecom/products-service/pkg/observability"

	_ "github.com/lib/pq"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"google.golang.org/grpc"

	"github.com/lmittmann/tint"
)

var logger *slog.Logger

func main() {

	cfg, err := config.LoadConfig("configs/config.dev.yaml")
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}
	handlerLogger := tint.NewHandler(os.Stdout, &tint.Options{
		Level: slog.LevelDebug,
	})

	logger = slog.New(handlerLogger)

	// init tracer
	tp, err := observability.InitTracer(cfg.Observability.JaegerEndpoint, cfg.Service.Name, logger)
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

	// --- Database Configuration ---
	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.Database.User, cfg.Database.Password,
		cfg.Database.Host, cfg.Database.Port,
		cfg.Database.Name, cfg.Database.SSLMode,
	)
	// --- Redis Configuration ---
	redisAddr := cfg.Redis.Address

	// --- Connections ---
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		logger.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		logger.Error("Failed to ping database", "error", err)
		os.Exit(1)
	}
	logger.Info("Successfully connected to the database")

	redisClient := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: "",
		DB:       0,
	})
	if _, err := redisClient.Ping(context.Background()).Result(); err != nil {
		logger.Error("Failed to connect to Redis", "error", err)
		os.Exit(1)
	}
	logger.Info("Successfully connected to Redis")

	// --- Repositories ---
	productWriteRepo, err := write_repository.NewPostgresProductRepository(db)
	if err != nil {
		logger.Error("Failed to create base product repository", "error", err)
		os.Exit(1)
	}
	productReadRepo := read_repository.NewRedisProductRepository(productWriteRepo, redisClient)

	// --- Saga Infrastructure ---
	kafkaBroker := kafka.NewBroker(kafka.Config{Brokers: []string{cfg.Kafka.Broker}}, logger)
	defer kafkaBroker.Close()

	reserveProductsHandler := command.NewReserveProductsHandler(productWriteRepo)

	sagaConsumer := event_handler.NewSagaEventConsumer(kafkaBroker, reserveProductsHandler, logger)
	go sagaConsumer.Start(context.Background()) // Run saga consumer in a goroutine

	// --- Handlers ---
	createProductHandler := command.NewCreateProductHandler(productReadRepo)
	getProductHandler := query.NewGetProductByIDHandler(productReadRepo)
	productHttpHandler := httpHandler.NewProductHandler(createProductHandler, productReadRepo)

	// --- Legacy Kafka Consumer ---
	// This consumer handles the old, non-saga event flow.
	legacyOrderConsumer := event_handler.NewOrderEventConsumer(cfg.Kafka.Broker, productWriteRepo)
	defer legacyOrderConsumer.Close()
	go legacyOrderConsumer.Start(context.Background()) // Run legacy consumer in a goroutine

	// --- gRPC Server ---
	go func() {
		lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Service.GrpcPort)) // gRPC port for products
		if err != nil {
			logger.Error("Failed to listen for gRPC", "error", err)
			os.Exit(1)
		}
		s := grpc.NewServer()
		proto.RegisterProductServiceServer(s, handler.NewGRPCServer(getProductHandler))
		logger.Info("Product gRPC server listening at", "port", cfg.Service.GrpcPort)
		if err := s.Serve(lis); err != nil {
			logger.Error("Failed to serve gRPC", "error", err)
			os.Exit(1)
		}
	}()

	// --- HTTP Server ---
	mux := http.NewServeMux()
	mux.HandleFunc("/products", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			productHttpHandler.HandleCreateProduct(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/products/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			productHttpHandler.HandleGetProduct(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/products/all", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			productHttpHandler.HandleGetAllProducts(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Prometheus Metrics Endpoint
	mux.Handle("/metrics", promhttp.Handler())

	// Wrap with metrics+tracing middleware
	wrapped := middleware.MetricsAndTracingMiddleware(tracer)(mux)

	logger.Info("Product service (HTTP) starting on port", "port", cfg.Service.HttpPort)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", cfg.Service.HttpPort), wrapped); err != nil {
		logger.Error("Failed to start server", "error", err)
		os.Exit(1)
	}
}
