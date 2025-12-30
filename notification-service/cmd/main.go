package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"

	"ecom/notification-service/internal/adapter/event_handler"
	"ecom/notification-service/internal/adapter/write_repository"
	"ecom/notification-service/internal/config"
	"ecom/notification-service/internal/core"
	"ecom/notification-service/internal/core/command"
	"ecom/notification-service/internal/middleware"
	"ecom/notification-service/pkg/observability"

	_ "github.com/lib/pq"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
)

var logger *slog.Logger

func main() {
	cfg, err := config.LoadConfig("configs/config.dev.yaml")
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))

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

	println(dbURL)

	// --- Kafka Configuration ---
	kafkaBroker := cfg.Kafka.Broker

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
	notificationRepo, err := write_repository.NewPostgresNotificationRepository(db)
	if err != nil {
		logger.Error("Failed to create notification repository", "error", err)
		os.Exit(1)
	}

	// --- Core Services ---
	notificationCoreService := core.NewNotificationService()

	// --- Handlers ---
	sendNotificationHandler := command.NewSendNotificationHandler(notificationRepo)

	// --- Kafka Consumer ---
	orderConsumer := event_handler.NewOrderEventConsumer(kafkaBroker, notificationCoreService, notificationRepo)
	defer orderConsumer.Close()
	go orderConsumer.Start(context.Background()) // Run consumer in a goroutine

	// --- HTTP Server ---
	mux := http.NewServeMux()

	// Prometheus Metrics Endpoint
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/send-notification", func(w http.ResponseWriter, r *http.Request) {
		sendNotificationHandler.Handle(context.Background(), command.SendNotificationCommand{
			Recipient: r.FormValue("recipient"),
			Subject:   r.FormValue("subject"),
			Body:      r.FormValue("body"),
		})
	})

	// Wrap with metrics+tracing middleware
	wrapped := middleware.MetricsAndTracingMiddleware(tracer)(mux)

	logger.Info("Notification service (HTTP) starting on port", "port", cfg.Service.HttpPort)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", cfg.Service.HttpPort), wrapped); err != nil {
		logger.Error("Failed to start server", "error", err)
		os.Exit(1)
	}
}
