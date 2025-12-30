package rabbitmq

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"ecom/products-service/internal/messaging/types"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

// Config holds RabbitMQ-specific configuration
type Config struct {
	URL          string
	Exchange     string
	ExchangeType string
	Queue        string
	MaxRetries   int
}

// Broker implements MessageBroker interface for RabbitMQ
type Broker struct {
	config      Config
	conn        *amqp.Connection
	channel     *amqp.Channel
	logger      *slog.Logger
	outboxStore types.OutboxStore
	outboxPub   *types.OutboxPublisher
}

// NewBroker creates a new RabbitMQ broker
func NewBroker(config Config, logger *slog.Logger, outboxStore types.OutboxStore) *Broker {
	return &Broker{
		config:      config,
		logger:      logger,
		outboxStore: outboxStore,
	}
}

// Connect establishes connection to RabbitMQ
func (b *Broker) Connect(ctx context.Context) error {
	b.logger.Info("Connecting to RabbitMQ", "url", maskPassword(b.config.URL))

	conn, err := amqp.Dial(b.config.URL)
	if err != nil {
		return fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return fmt.Errorf("failed to open channel: %w", err)
	}

	// Declare exchange
	err = ch.ExchangeDeclare(
		b.config.Exchange,
		b.config.ExchangeType,
		true,  // durable
		false, // auto-deleted
		false, // internal
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		ch.Close()
		conn.Close()
		return fmt.Errorf("failed to declare exchange: %w", err)
	}

	b.conn = conn
	b.channel = ch

	b.logger.Info("Successfully connected to RabbitMQ")
	return nil
}

// Publish sends a message to a topic
func (b *Broker) Publish(ctx context.Context, topic string, message []byte) error {
	if b.channel == nil {
		return fmt.Errorf("not connected to RabbitMQ")
	}

	err := b.channel.PublishWithContext(
		ctx,
		b.config.Exchange,
		topic,
		false, // mandatory
		false, // immediate
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         message,
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
			MessageId:    uuid.New().String(),
		},
	)

	if err != nil {
		b.logger.Error("Failed to publish message to RabbitMQ",
			"topic", topic,
			"error", err)
		return fmt.Errorf("failed to publish message: %w", err)
	}

	b.logger.Debug("Published message to RabbitMQ", "topic", topic)
	return nil
}

// PublishWithOutbox publishes a message using the Outbox pattern
func (b *Broker) PublishWithOutbox(ctx context.Context, topic string, message []byte, metadata map[string]string) error {
	if b.outboxStore == nil {
		return fmt.Errorf("outbox store not configured")
	}

	err := types.SaveToOutbox(ctx, b.outboxStore, topic, message, metadata, b.config.MaxRetries)
	if err != nil {
		return fmt.Errorf("failed to save to outbox: %w", err)
	}

	b.logger.Debug("Saved message to outbox", "topic", topic)
	return nil
}

// Subscribe registers a handler for messages on a topic
func (b *Broker) Subscribe(ctx context.Context, topic string, handler types.MessageHandler) error {
	if b.channel == nil {
		return fmt.Errorf("not connected to RabbitMQ")
	}

	b.logger.Info("Creating RabbitMQ consumer", "topic", topic, "queue", b.config.Queue)

	// Declare queue
	q, err := b.channel.QueueDeclare(
		b.config.Queue,
		true,  // durable
		false, // delete when unused
		false, // exclusive
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	// Bind queue to exchange with routing key (topic)
	err = b.channel.QueueBind(
		q.Name,
		topic,
		b.config.Exchange,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to bind queue: %w", err)
	}

	// Set QoS
	err = b.channel.Qos(
		10,    // prefetch count
		0,     // prefetch size
		false, // global
	)
	if err != nil {
		return fmt.Errorf("failed to set QoS: %w", err)
	}

	// Start consuming
	msgs, err := b.channel.Consume(
		q.Name,
		"",    // consumer
		false, // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // args
	)
	if err != nil {
		return fmt.Errorf("failed to register consumer: %w", err)
	}

	// Process messages in goroutine
	go b.processMessages(ctx, msgs, handler)

	return nil
}

// Close closes all connections
func (b *Broker) Close() error {
	b.logger.Info("Closing RabbitMQ broker connections")

	// Stop outbox publisher if running
	if b.outboxPub != nil {
		b.outboxPub.Stop()
	}

	// Close channel
	if b.channel != nil {
		if err := b.channel.Close(); err != nil {
			b.logger.Error("Failed to close channel", "error", err)
		}
	}

	// Close connection
	if b.conn != nil {
		if err := b.conn.Close(); err != nil {
			b.logger.Error("Failed to close connection", "error", err)
		}
	}

	return nil
}

// Ping checks if the broker is healthy
func (b *Broker) Ping(ctx context.Context) error {
	if b.conn == nil || b.conn.IsClosed() {
		return fmt.Errorf("not connected to RabbitMQ")
	}

	return nil
}

// GetType returns the broker type
func (b *Broker) GetType() types.BrokerType {
	return types.BrokerTypeRabbitMQ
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

func (b *Broker) processMessages(ctx context.Context, msgs <-chan amqp.Delivery, handler types.MessageHandler) {
	b.logger.Info("Started RabbitMQ message processor")

	for {
		select {
		case <-ctx.Done():
			b.logger.Info("RabbitMQ message processor stopped")
			return
		case msg, ok := <-msgs:
			if !ok {
				b.logger.Warn("RabbitMQ message channel closed")
				return
			}

			// Convert to messaging.Message
			message := &types.Message{
				ID:        msg.MessageId,
				Topic:     msg.RoutingKey,
				Body:      msg.Body,
				Headers:   convertAMQPHeaders(msg.Headers),
				Timestamp: msg.Timestamp,
			}

			// Handle message
			if err := handler(ctx, message); err != nil {
				b.logger.Error("Failed to handle message",
					"routing_key", msg.RoutingKey,
					"error", err)

				// Negative acknowledgment with requeue
				if err := msg.Nack(false, true); err != nil {
					b.logger.Error("Failed to nack message", "error", err)
				}
				continue
			}

			// Acknowledge message
			if err := msg.Ack(false); err != nil {
				b.logger.Error("Failed to acknowledge message", "error", err)
			}

			b.logger.Debug("Successfully processed message", "routing_key", msg.RoutingKey)
		}
	}
}

func convertAMQPHeaders(headers amqp.Table) map[string]string {
	result := make(map[string]string)
	for key, value := range headers {
		result[key] = fmt.Sprintf("%v", value)
	}
	return result
}

func maskPassword(url string) string {
	// Simple password masking for logging
	// In production, use a proper URL parser
	return "amqp://***:***@..."
}
