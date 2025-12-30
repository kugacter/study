package kafka

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"ecom/orders-service/internal/messaging/types"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

// Config holds Kafka-specific configuration
type Config struct {
	Brokers      []string
	GroupID      string
	MaxRetries   int
	RetryBackoff time.Duration
}

// Broker implements MessageBroker interface for Kafka
type Broker struct {
	config      Config
	writers     map[string]*kafka.Writer
	readers     map[string]*kafka.Reader
	logger      *slog.Logger
	outboxStore types.OutboxStore
	outboxPub   *types.OutboxPublisher
}

// NewBroker creates a new Kafka broker
func NewBroker(config Config, logger *slog.Logger, outboxStore types.OutboxStore) *Broker {
	return &Broker{
		config:      config,
		writers:     make(map[string]*kafka.Writer),
		readers:     make(map[string]*kafka.Reader),
		logger:      logger,
		outboxStore: outboxStore,
	}
}

// Connect establishes connection to Kafka
func (b *Broker) Connect(ctx context.Context) error {
	b.logger.Info("Connecting to Kafka", "brokers", b.config.Brokers)

	// Test connection by creating a temporary connection
	conn, err := kafka.DialContext(ctx, "tcp", b.config.Brokers[0])
	if err != nil {
		return fmt.Errorf("failed to connect to Kafka: %w", err)
	}
	defer conn.Close()

	b.logger.Info("Successfully connected to Kafka")
	return nil
}

// Publish sends a message to a topic
func (b *Broker) Publish(ctx context.Context, topic string, message []byte) error {
	writer := b.getOrCreateWriter(topic)

	msg := kafka.Message{
		Key:   []byte(uuid.New().String()),
		Value: message,
		Time:  time.Now(),
	}

	err := writer.WriteMessages(ctx, msg)
	if err != nil {
		b.logger.Error("Failed to publish message to Kafka",
			"topic", topic,
			"error", err)
		return fmt.Errorf("failed to publish message: %w", err)
	}

	b.logger.Debug("Published message to Kafka", "topic", topic)
	return nil
}

// PublishWithOutbox publishes a message using the Outbox pattern
func (b *Broker) PublishWithOutbox(ctx context.Context, topic string, message []byte, headers map[string]string) error {
	if b.outboxStore == nil {
		return fmt.Errorf("outbox store not configured")
	}

	err := types.SaveToOutbox(ctx, b.outboxStore, topic, message, headers, b.config.MaxRetries)
	if err != nil {
		return fmt.Errorf("failed to save to outbox: %w", err)
	}

	return nil
}

// Subscribe registers a handler for messages on a topic
func (b *Broker) Subscribe(ctx context.Context, topic string, handler types.MessageHandler) error {
	// Ensure topic exists before subscribing
	if err := b.ensureTopicExists(ctx, topic); err != nil {
		b.logger.Warn("Failed to ensure topic exists, subscription might fail or delay", "topic", topic, "error", err)
	}

	reader := b.getOrCreateReader(topic)

	b.logger.Info("Starting Kafka consumer", "topic", topic, "group_id", b.config.GroupID)

	// Start consuming in a goroutine
	go func() {
		for {
			select {
			case <-ctx.Done():
				b.logger.Info("Kafka consumer stopped", "topic", topic)
				return
			default:
				m, err := reader.ReadMessage(ctx)
				if err != nil {
					if ctx.Err() != nil {
						// Context cancelled, exit gracefully
						return
					}
					b.logger.Error("Error reading Kafka message",
						"topic", topic,
						"error", err)
					time.Sleep(5 * time.Second)
					continue
				}

				// Convert to types.Message
				msg := &types.Message{
					ID:        string(m.Key),
					Topic:     m.Topic,
					Body:      m.Value,
					Headers:   convertKafkaHeaders(m.Headers),
					Timestamp: m.Time,
					Offset:    m.Offset,
				}

				// Handle message
				if err := handler(ctx, msg); err != nil {
					b.logger.Error("Failed to handle message",
						"topic", topic,
						"offset", m.Offset,
						"error", err)
					// Don't commit offset on error - message will be redelivered
					continue
				}

				b.logger.Debug("Successfully processed message",
					"topic", topic,
					"offset", m.Offset)
			}
		}
	}()

	return nil
}

// Close closes all connections
func (b *Broker) Close() error {
	b.logger.Info("Closing Kafka broker connections")

	// Stop outbox publisher if running
	if b.outboxPub != nil {
		b.outboxPub.Stop()
	}

	// Close all writers
	for topic, writer := range b.writers {
		if err := writer.Close(); err != nil {
			b.logger.Error("Failed to close Kafka writer", "topic", topic, "error", err)
		}
	}

	// Close all readers
	for topic, reader := range b.readers {
		if err := reader.Close(); err != nil {
			b.logger.Error("Failed to close Kafka reader", "topic", topic, "error", err)
		}
	}

	return nil
}

// Ping checks if the broker is healthy
func (b *Broker) Ping(ctx context.Context) error {
	conn, err := kafka.DialContext(ctx, "tcp", b.config.Brokers[0])
	if err != nil {
		return fmt.Errorf("Kafka health check failed: %w", err)
	}
	defer conn.Close()

	return nil
}

// GetType returns the broker type
func (b *Broker) GetType() types.BrokerType {
	return types.BrokerTypeKafka
}

// StartOutboxPublisher starts the outbox publisher
func (b *Broker) StartOutboxPublisher(ctx context.Context, config types.OutboxConfig) {
	if b.outboxStore == nil {
		b.logger.Warn("Outbox store not configured, skipping outbox publisher")
		return
	}

	b.outboxPub = types.NewOutboxPublisher(b.outboxStore, b, config, b.logger)
	go b.outboxPub.Start(ctx)
}

// Helper methods

func (b *Broker) getOrCreateWriter(topic string) *kafka.Writer {
	if writer, exists := b.writers[topic]; exists {
		return writer
	}

	writer := &kafka.Writer{
		Addr:                   kafka.TCP(b.config.Brokers...),
		Topic:                  topic,
		Balancer:               &kafka.LeastBytes{},
		RequiredAcks:           kafka.RequireAll,
		Async:                  false,
		AllowAutoTopicCreation: true,
	}

	b.writers[topic] = writer
	return writer
}

func (b *Broker) getOrCreateReader(topic string) *kafka.Reader {
	if reader, exists := b.readers[topic]; exists {
		return reader
	}

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        b.config.Brokers,
		Topic:          topic,
		GroupID:        b.config.GroupID,
		MinBytes:       10e3, // 10KB
		MaxBytes:       10e6, // 10MB
		CommitInterval: time.Second,
		StartOffset:    kafka.LastOffset,
	})

	b.readers[topic] = reader
	return reader
}

func (b *Broker) ensureTopicExists(ctx context.Context, topic string) error {
	conn, err := kafka.DialContext(ctx, "tcp", b.config.Brokers[0])
	if err != nil {
		return err
	}
	defer conn.Close()

	// Check if topic exists
	partitions, err := conn.ReadPartitions(topic)
	if err == nil && len(partitions) > 0 {
		return nil
	}

	// Create topic if it doesn't exist
	topicConfig := kafka.TopicConfig{
		Topic:             topic,
		NumPartitions:     1,
		ReplicationFactor: 1,
	}

	err = conn.CreateTopics(topicConfig)
	if err != nil {
		return fmt.Errorf("failed to create topic %s: %w", topic, err)
	}

	b.logger.Info("Created Kafka topic automatically", "topic", topic)
	return nil
}

func convertKafkaHeaders(headers []kafka.Header) map[string]string {
	result := make(map[string]string)
	for _, h := range headers {
		result[h.Key] = string(h.Value)
	}
	return result
}
