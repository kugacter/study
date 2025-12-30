package nats

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"ecom/products-service/internal/messaging/types"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
)

// Config holds NATS-specific configuration
type Config struct {
	URL          string
	StreamName   string
	ConsumerName string
	MaxRetries   int
}

// Broker implements MessageBroker interface for NATS
type Broker struct {
	config      Config
	conn        *nats.Conn
	js          nats.JetStreamContext
	subs        []*nats.Subscription
	logger      *slog.Logger
	outboxStore types.OutboxStore
	outboxPub   *types.OutboxPublisher
}

// NewBroker creates a new NATS broker
func NewBroker(config Config, logger *slog.Logger, outboxStore types.OutboxStore) *Broker {
	return &Broker{
		config:      config,
		subs:        make([]*nats.Subscription, 0),
		logger:      logger,
		outboxStore: outboxStore,
	}
}

// Connect establishes connection to NATS
func (b *Broker) Connect(ctx context.Context) error {
	b.logger.Info("Connecting to NATS", "url", b.config.URL)

	conn, err := nats.Connect(b.config.URL,
		nats.MaxReconnects(-1),
		nats.ReconnectWait(2*time.Second),
		nats.DisconnectErrHandler(func(nc *nats.Conn, err error) {
			if err != nil {
				b.logger.Warn("NATS disconnected", "error", err)
			}
		}),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			b.logger.Info("NATS reconnected", "url", nc.ConnectedUrl())
		}),
	)
	if err != nil {
		return fmt.Errorf("failed to connect to NATS: %w", err)
	}

	js, err := conn.JetStream()
	if err != nil {
		conn.Close()
		return fmt.Errorf("failed to get JetStream context: %w", err)
	}

	b.conn = conn
	b.js = js

	// Create or update stream
	if err := b.ensureStream(); err != nil {
		conn.Close()
		return fmt.Errorf("failed to ensure stream: %w", err)
	}

	b.logger.Info("Successfully connected to NATS with JetStream")
	return nil
}

// Publish sends a message to a topic
func (b *Broker) Publish(ctx context.Context, topic string, message []byte) error {
	if b.js == nil {
		return fmt.Errorf("not connected to NATS")
	}

	_, err := b.js.Publish(topic, message, nats.Context(ctx))
	if err != nil {
		b.logger.Error("Failed to publish message to NATS",
			"topic", topic,
			"error", err)
		return fmt.Errorf("failed to publish message: %w", err)
	}

	b.logger.Debug("Published message to NATS", "topic", topic)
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
	if b.js == nil {
		return fmt.Errorf("not connected to NATS")
	}

	b.logger.Info("Creating NATS subscription", "topic", topic, "consumer", b.config.ConsumerName)

	// Create durable pull consumer
	sub, err := b.js.PullSubscribe(
		topic,
		b.config.ConsumerName,
		nats.ManualAck(),
		nats.AckExplicit(),
	)
	if err != nil {
		return fmt.Errorf("failed to create subscription: %w", err)
	}

	b.subs = append(b.subs, sub)

	// Start message processing goroutine
	go b.processMessages(ctx, sub, handler)

	return nil
}

// Close closes all connections
func (b *Broker) Close() error {
	b.logger.Info("Closing NATS broker connections")

	// Stop outbox publisher if running
	if b.outboxPub != nil {
		b.outboxPub.Stop()
	}

	// Unsubscribe all subscriptions
	for _, sub := range b.subs {
		if err := sub.Unsubscribe(); err != nil {
			b.logger.Error("Failed to unsubscribe", "error", err)
		}
	}

	// Close connection
	if b.conn != nil {
		b.conn.Close()
	}

	return nil
}

// Ping checks if the broker is healthy
func (b *Broker) Ping(ctx context.Context) error {
	if b.conn == nil {
		return fmt.Errorf("not connected to NATS")
	}

	if b.conn.Status() != nats.CONNECTED {
		return fmt.Errorf("NATS connection not healthy: %s", b.conn.Status())
	}

	return nil
}

// GetType returns the broker type
func (b *Broker) GetType() types.BrokerType {
	return types.BrokerTypeNATS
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

func (b *Broker) ensureStream() error {
	// Check if stream exists
	_, err := b.js.StreamInfo(b.config.StreamName)
	if err == nil {
		b.logger.Info("Stream already exists", "stream", b.config.StreamName)
		return nil
	}

	// Create stream
	_, err = b.js.AddStream(&nats.StreamConfig{
		Name:     b.config.StreamName,
		Subjects: []string{"*.*", "*"},
		Storage:  nats.FileStorage,
		Replicas: 1,
		MaxAge:   7 * 24 * time.Hour, // 7 days retention
	})

	if err != nil {
		return fmt.Errorf("failed to create stream: %w", err)
	}

	b.logger.Info("Created NATS stream", "stream", b.config.StreamName)
	return nil
}

func (b *Broker) processMessages(ctx context.Context, sub *nats.Subscription, handler types.MessageHandler) {
	b.logger.Info("Started NATS message processor")

	for {
		select {
		case <-ctx.Done():
			b.logger.Info("NATS message processor stopped")
			return
		default:
			// Fetch messages in batches
			msgs, err := sub.Fetch(10, nats.MaxWait(1*time.Second))
			if err != nil {
				if err == nats.ErrTimeout {
					// No messages available, continue
					continue
				}
				if ctx.Err() != nil {
					// Context cancelled
					return
				}
				b.logger.Error("Error fetching messages", "error", err)
				time.Sleep(5 * time.Second)
				continue
			}

			for _, m := range msgs {
				// Convert to messaging.Message
				msg := &types.Message{
					ID:        uuid.New().String(),
					Topic:     m.Subject,
					Body:      m.Data,
					Headers:   convertNATSHeaders(m.Header),
					Timestamp: time.Now(),
				}

				// Handle message
				if err := handler(ctx, msg); err != nil {
					b.logger.Error("Failed to handle message",
						"subject", m.Subject,
						"error", err)
					// Negative acknowledgment - message will be redelivered
					m.Nak()
					continue
				}

				// Acknowledge message
				if err := m.Ack(); err != nil {
					b.logger.Error("Failed to acknowledge message", "error", err)
				}

				b.logger.Debug("Successfully processed message", "subject", m.Subject)
			}
		}
	}
}

func convertNATSHeaders(headers nats.Header) map[string]string {
	result := make(map[string]string)
	for key, values := range headers {
		if len(values) > 0 {
			result[key] = values[0]
		}
	}
	return result
}
