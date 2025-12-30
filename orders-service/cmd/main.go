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
	"time"

	"ecom/orders-service/api/proto"
	"ecom/orders-service/internal/adapter/event_handler"
	"ecom/orders-service/internal/adapter/handler"
	httpHandler "ecom/orders-service/internal/adapter/handler/http"
	"ecom/orders-service/internal/config"
	"ecom/orders-service/internal/core/command"
	"ecom/orders-service/internal/core/query"
	"ecom/orders-service/internal/infrastructure/outbox"
	"ecom/orders-service/internal/infrastructure/persistence"
	"ecom/orders-service/internal/messaging"
	"ecom/orders-service/internal/messaging/kafka"
	"ecom/orders-service/internal/messaging/types"
	"ecom/orders-service/pkg/middleware"
	"ecom/orders-service/pkg/observability"

	_ "github.com/lib/pq"
	"github.com/lmittmann/tint"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
	"google.golang.org/grpc"
)

var logger *slog.Logger

func main() {
	handlerLogger := tint.NewHandler(os.Stdout, &tint.Options{
		Level: slog.LevelDebug,
	})

	// --- Configuration ---
	cfg, err := config.LoadConfig("configs/config.dev.yaml")
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	logger = slog.New(handlerLogger)

	// init tracer
	tp, err := observability.InitTracer(cfg.Observability.JaegerEndpoint, cfg.Service.Name, slog.New(handlerLogger))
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
	orderRepo, err := persistence.NewPostgresOrderRepository(db)
	if err != nil {
		logger.Error("Failed to create order repository", "error", err)
		os.Exit(1)
	}

	// --- Messaging & Saga Infrastructure ---
	outboxStore, err := outbox.NewPostgresOutboxStore(db, "outbox_messages", logger)
	if err != nil {
		logger.Error("Failed to create outbox store", "error", err)
		os.Exit(1)
	}

	messageBroker := kafka.NewBroker(
		kafka.Config{
			Brokers:    cfg.MessageBroker.Kafka.Brokers,
			GroupID:    cfg.MessageBroker.Kafka.GroupID,
			MaxRetries: cfg.MessageBroker.Outbox.MaxRetries,
		},
		logger,
		outboxStore,
	)

	messageBroker.StartOutboxPublisher(context.Background(), types.OutboxConfig{
		Enabled:         cfg.MessageBroker.Outbox.Enabled,
		TableName:       cfg.MessageBroker.Outbox.TableName,
		PollInterval:    time.Duration(cfg.MessageBroker.Outbox.PollInterval) * time.Second,
		BatchSize:       cfg.MessageBroker.Outbox.BatchSize,
		MaxRetries:      cfg.MessageBroker.Outbox.MaxRetries,
		CleanupInterval: time.Duration(cfg.MessageBroker.Outbox.CleanupInterval) * time.Second,
		RetentionPeriod: time.Duration(cfg.MessageBroker.Outbox.RetentionPeriod) * time.Second,
	})

	sagaStore, err := persistence.NewPostgresSagaStore(db, logger)
	if err != nil {
		logger.Error("Failed to create saga store", "error", err)
		os.Exit(1)
	}

	sagaOrchestrator := messaging.NewSagaOrchestrator(sagaStore, messageBroker, logger)

	// --- Event Consumers & Simulators ---
	sagaReplyConsumer := event_handler.NewSagaReplyConsumer(messageBroker, sagaOrchestrator, logger)
	go sagaReplyConsumer.Start(context.Background())

	// Payment Service Simulator
	paymentSimulator := event_handler.NewPaymentServiceSimulator(messageBroker, logger)
	go paymentSimulator.Start(context.Background())

	// --- Handlers ---
	createOrderHandler := command.NewCreateOrderHandler(orderRepo, sagaOrchestrator)
	getOrderByIDHandler := query.NewGetOrderByIDHandler(orderRepo)

	orderHttpHandler := httpHandler.NewOrderHandler(createOrderHandler, getOrderByIDHandler)

	// --- gRPC Server ---
	go func() {
		lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Service.GrpcPort))
		if err != nil {
			logger.Error("Failed to listen for gRPC", "error", err)
			os.Exit(1)
		}
		s := grpc.NewServer()
		proto.RegisterOrderServiceServer(s, handler.NewGRPCServer(createOrderHandler, getOrderByIDHandler, nil))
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
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.Handle("/metrics", promhttp.Handler())
	wrapped := middleware.MetricsAndTracingMiddleware(tracer)(mux)

	logger.Info("Order service (HTTP) starting on port", "port", cfg.Service.HttpPort)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", cfg.Service.HttpPort), wrapped); err != nil {
		logger.Error("Failed to start server", "error", err)
		os.Exit(1)
	}
}
