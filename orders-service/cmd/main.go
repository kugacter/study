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

	"ecom/orders-service/api/proto"
	"ecom/orders-service/internal/adapter/client"
	"ecom/orders-service/internal/adapter/event_handler"
	"ecom/orders-service/internal/adapter/handler"
	httpHandler "ecom/orders-service/internal/adapter/handler/http"
	"ecom/orders-service/internal/adapter/write_repository"
	"ecom/orders-service/internal/config"
	"ecom/orders-service/internal/core/command"
	"ecom/orders-service/internal/core/query"
	"ecom/orders-service/pkg/middleware"
	"ecom/orders-service/pkg/observability"

	_ "github.com/lib/pq"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
	"google.golang.org/grpc"
)

var logger *slog.Logger

func main() {
	// --- Configuration ---
	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// init tracer
	tp, err := observability.InitTracer(cfg.Observability.JaegerEndpoint, cfg.Service.Name, logger)
	if err != nil {
		logger.Error("init tracer failed", "error", err)
		// continue without tracer is possible but we exit here to avoid silent failures
		os.Exit(1)
	}
	defer func() {
		if err := tp.Shutdown(context.Background()); err != nil {
			logger.Error("Error shutting down tracer provider", "error", err)
		}
	}()

	tracer := otel.Tracer(cfg.Service.Name)

	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.Database.User, cfg.Database.Password,
		cfg.Database.Host, cfg.Database.Port,
		cfg.Database.Name, cfg.Database.SSLMode,
	)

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

	// --- Repositories ---
	orderRepo, err := write_repository.NewPostgresOrderRepository(db)
	if err != nil {
		logger.Error("Failed to create order repository", "error", err)
		os.Exit(1)
	}

	// --- Event Producers ---
	orderCreatedProducer := event_handler.NewOrderEventProducer(cfg.Kafka.Broker)
	defer orderCreatedProducer.Close()
	orderUpdatedProducer := event_handler.NewOrderUpdateEventProducer(cfg.Kafka.Broker)
	defer orderUpdatedProducer.Close()

	// --- gRPC Clients ---
	usersServiceClient, err := client.NewUserServiceClient(cfg.ExternalServices.UsersServiceAddr)
	if err != nil {
		logger.Error("Failed to create users service client", "error", err)
		os.Exit(1)
	}

	// --- Handlers ---
	createOrderHandler := command.NewCreateOrderHandler(orderRepo, orderCreatedProducer, *usersServiceClient)
	getOrderByIDHandler := query.NewGetOrderByIDHandler(orderRepo)
	updateOrderHandler := command.NewUpdateOrderHandler(orderUpdatedProducer)

	orderHttpHandler := httpHandler.NewOrderHandler(createOrderHandler, getOrderByIDHandler, updateOrderHandler)

	// --- gRPC Server ---
	go func() {
		lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Service.GrpcPort)) // gRPC port for orders
		if err != nil {
			logger.Error("Failed to listen for gRPC", "error", err)
			os.Exit(1)
		}
		s := grpc.NewServer()
		proto.RegisterOrderServiceServer(s, handler.NewGRPCServer(createOrderHandler, getOrderByIDHandler, updateOrderHandler))
		logger.Info("Order gRPC server listening at", "port", cfg.Service.GrpcPort)
		if err := s.Serve(lis); err != nil {
			logger.Error("Failed to serve gRPC", "error", err)
			os.Exit(1)
		}
	}()

	// --- HTTP Server ---
	mux := http.NewServeMux()
	mux.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			orderHttpHandler.HandleCreateOrder(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/orders/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			orderHttpHandler.HandleGetOrder(w, r)
		case http.MethodPut:
			orderHttpHandler.HandleUpdateOrder(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Prometheus Metrics Endpoint
	mux.Handle("/metrics", promhttp.Handler())

	// Wrap with metrics+tracing middleware
	wrapped := middleware.MetricsAndTracingMiddleware(tracer)(mux)

	logger.Info("Order service (HTTP) starting on port", "port", cfg.Service.HttpPort)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", cfg.Service.HttpPort), wrapped); err != nil {
		logger.Error("Failed to start server", "error", err)
		os.Exit(1)
	}
}
