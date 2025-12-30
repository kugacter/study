package types

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

// MessageBroker defines the interface for message broker operations
type MessageBroker interface {
	// Publish sends a message to a topic
	Publish(ctx context.Context, topic string, message []byte) error

	// PublishWithOutbox publishes a message using the Outbox pattern
	PublishWithOutbox(ctx context.Context, topic string, message []byte, headers map[string]string) error

	// Subscribe registers a handler for messages on a topic
	Subscribe(ctx context.Context, topic string, handler MessageHandler) error

	// Connect establishes connection to the broker
	Connect(ctx context.Context) error

	// Close closes the connection
	Close() error

	// Ping checks if the broker is healthy
	Ping(ctx context.Context) error

	// GetType returns the broker type
	GetType() BrokerType
}

// MessageHandler is a function that processes incoming messages
type MessageHandler func(ctx context.Context, message *Message) error

// Message represents a message with metadata
type Message struct {
	ID        string            // Unique message ID
	Topic     string            // Topic/Subject
	Body      []byte            // Message payload
	Headers   map[string]string // Message headers/metadata
	Timestamp time.Time         // Message timestamp
	Offset    int64             // Message offset (broker-specific)
}

// BrokerType represents the type of message broker
type BrokerType string

const (
	BrokerTypeKafka    BrokerType = "kafka"
	BrokerTypeNATS     BrokerType = "nats"
	BrokerTypeNSQ      BrokerType = "nsq"
	BrokerTypeRabbitMQ BrokerType = "rabbitmq"
)

// Config holds common configuration for all brokers
type Config struct {
	Type   BrokerType
	Retry  RetryConfig
	Outbox OutboxConfig
}

// RetryConfig defines retry behavior
type RetryConfig struct {
	MaxAttempts     int
	InitialInterval time.Duration
	MaxInterval     time.Duration
	Multiplier      float64
}

// OutboxConfig defines outbox pattern configuration
type OutboxConfig struct {
	Enabled         bool
	TableName       string
	PollInterval    time.Duration
	BatchSize       int
	MaxRetries      int
	CleanupInterval time.Duration
	RetentionPeriod time.Duration
}

// DefaultRetryConfig returns default retry configuration
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxAttempts:     3,
		InitialInterval: 1 * time.Second,
		MaxInterval:     30 * time.Second,
		Multiplier:      2.0,
	}
}

// DefaultOutboxConfig returns default outbox configuration
func DefaultOutboxConfig() OutboxConfig {
	return OutboxConfig{
		Enabled:         true,
		TableName:       "outbox_messages",
		PollInterval:    1 * time.Second,
		BatchSize:       100,
		MaxRetries:      5,
		CleanupInterval: 1 * time.Hour,
		RetentionPeriod: 7 * 24 * time.Hour, // 7 days
	}
}

// OutboxStore handles persistence of outbox messages
type OutboxStore interface {
	Save(ctx context.Context, msg *OutboxMessage) error
	GetPending(ctx context.Context, batchSize int) ([]*OutboxMessage, error)
	MarkPublished(ctx context.Context, id string) error
	MarkFailed(ctx context.Context, id string, err error) error
	IncrementAttempts(ctx context.Context, id string) error
	Cleanup(ctx context.Context, retentionPeriod time.Duration) error
}

// OutboxMessage represents a message in the outbox table
type OutboxMessage struct {
	ID          string
	Topic       string
	Payload     []byte
	Headers     map[string]string
	Status      OutboxStatus
	Attempts    int
	MaxRetries  int
	CreatedAt   time.Time
	UpdatedAt   time.Time
	PublishedAt *time.Time
	Error       *string
}

// OutboxStatus represents the status of an outbox message
type OutboxStatus string

const (
	OutboxStatusPending   OutboxStatus = "pending"
	OutboxStatusPublished OutboxStatus = "published"
	OutboxStatusFailed    OutboxStatus = "failed"
)

// OutboxPublisher handles publishing messages from the outbox
type OutboxPublisher struct {
	store    OutboxStore
	broker   MessageBroker
	config   OutboxConfig
	logger   *slog.Logger
	stopChan chan struct{}
}

// NewOutboxPublisher creates a new outbox publisher
func NewOutboxPublisher(store OutboxStore, broker MessageBroker, config OutboxConfig, logger *slog.Logger) *OutboxPublisher {
	return &OutboxPublisher{
		store:    store,
		broker:   broker,
		config:   config,
		logger:   logger,
		stopChan: make(chan struct{}),
	}
}

// Start starts the outbox publisher
func (p *OutboxPublisher) Start(ctx context.Context) {
	// Start polling for pending messages
	pollTicker := time.NewTicker(p.config.PollInterval)
	defer pollTicker.Stop()

	// Start cleanup routine
	cleanupTicker := time.NewTicker(p.config.CleanupInterval)
	defer cleanupTicker.Stop()

	p.logger.Info("Outbox publisher started",
		"poll_interval", p.config.PollInterval,
		"batch_size", p.config.BatchSize)

	for {
		select {
		case <-ctx.Done():
			p.logger.Info("Outbox publisher stopped")
			return
		case <-p.stopChan:
			p.logger.Info("Outbox publisher stopped")
			return
		case <-pollTicker.C:
			p.processMessages(ctx)
		case <-cleanupTicker.C:
			p.cleanup(ctx)
		}
	}
}

// Stop stops the outbox publisher
func (p *OutboxPublisher) Stop() {
	close(p.stopChan)
}

func (p *OutboxPublisher) processMessages(ctx context.Context) {
	messages, err := p.store.GetPending(ctx, p.config.BatchSize)
	if err != nil {
		p.logger.Error("Failed to get pending messages", "error", err)
		return
	}

	if len(messages) == 0 {
		return
	}

	p.logger.Debug("Processing outbox messages", "count", len(messages))

	for _, msg := range messages {
		if err := p.publishMessage(ctx, msg); err != nil {
			p.logger.Error("Failed to publish message",
				"id", msg.ID,
				"topic", msg.Topic,
				"attempts", msg.Attempts,
				"error", err)

			// Increment attempts
			if err := p.store.IncrementAttempts(ctx, msg.ID); err != nil {
				p.logger.Error("Failed to increment attempts", "id", msg.ID, "error", err)
			}

			// Mark as failed if max retries reached
			if msg.Attempts+1 >= msg.MaxRetries {
				if err := p.store.MarkFailed(ctx, msg.ID, err); err != nil {
					p.logger.Error("Failed to mark message as failed", "id", msg.ID, "error", err)
				}
			}
		} else {
			// Mark as published
			if err := p.store.MarkPublished(ctx, msg.ID); err != nil {
				p.logger.Error("Failed to mark message as published", "id", msg.ID, "error", err)
			}
		}
	}
}

func (p *OutboxPublisher) publishMessage(ctx context.Context, msg *OutboxMessage) error {
	return p.broker.Publish(ctx, msg.Topic, msg.Payload)
}

func (p *OutboxPublisher) cleanup(ctx context.Context) {
	if err := p.store.Cleanup(ctx, p.config.RetentionPeriod); err != nil {
		p.logger.Error("Failed to cleanup outbox", "error", err)
	}
}

// SaveToOutbox is a helper function to save a message to the outbox
func SaveToOutbox(ctx context.Context, store OutboxStore, topic string, payload []byte, headers map[string]string, maxRetries int) error {
	msg := &OutboxMessage{
		ID:         uuid.New().String(),
		Topic:      topic,
		Payload:    payload,
		Headers:    headers,
		Status:     OutboxStatusPending,
		Attempts:   0,
		MaxRetries: maxRetries,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	return store.Save(ctx, msg)
}
