package nsq

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"ecom/products-service/internal/messaging/types"

	"github.com/google/uuid"
	nsqlib "github.com/nsqio/go-nsq"
)

// Config holds NSQ-specific configuration
type Config struct {
	NsqdAddress       string
	NsqlookupdAddress string
	Channel           string
	MaxRetries        int
}

// Broker implements MessageBroker interface for NSQ
type Broker struct {
	config      Config
	producer    *nsqlib.Producer
	consumers   []*nsqlib.Consumer
	logger      *slog.Logger
	outboxStore types.OutboxStore
	outboxPub   *types.OutboxPublisher
}

// NewBroker creates a new NSQ broker
func NewBroker(config Config, logger *slog.Logger, outboxStore types.OutboxStore) *Broker {
	return &Broker{
		config:      config,
		consumers:   make([]*nsqlib.Consumer, 0),
		logger:      logger,
		outboxStore: outboxStore,
	}
}

// Connect establishes connection to NSQ
func (b *Broker) Connect(ctx context.Context) error {
	b.logger.Info("Connecting to NSQ", "nsqd", b.config.NsqdAddress)

	nsqConfig := nsqlib.NewConfig()
	producer, err := nsqlib.NewProducer(b.config.NsqdAddress, nsqConfig)
	if err != nil {
		return fmt.Errorf("failed to create NSQ producer: %w", err)
	}

	// Test connection
	if err := producer.Ping(); err != nil {
		producer.Stop()
		return fmt.Errorf("failed to ping NSQ: %w", err)
	}

	b.producer = producer
	b.logger.Info("Successfully connected to NSQ")
	return nil
}

// Publish sends a message to a topic
func (b *Broker) Publish(ctx context.Context, topic string, message []byte) error {
	if b.producer == nil {
		return fmt.Errorf("not connected to NSQ")
	}

	err := b.producer.Publish(topic, message)
	if err != nil {
		b.logger.Error("Failed to publish message to NSQ",
			"topic", topic,
			"error", err)
		return fmt.Errorf("failed to publish message: %w", err)
	}

	b.logger.Debug("Published message to NSQ", "topic", topic)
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
	b.logger.Info("Creating NSQ consumer", "topic", topic, "channel", b.config.Channel)

	nsqConfig := nsqlib.NewConfig()
	nsqConfig.MaxInFlight = 200

	consumer, err := nsqlib.NewConsumer(topic, b.config.Channel, nsqConfig)
	if err != nil {
		return fmt.Errorf("failed to create NSQ consumer: %w", err)
	}

	// Create message handler wrapper
	consumer.AddHandler(nsqlib.HandlerFunc(func(message *nsqlib.Message) error {
		// Convert to messaging.Message
		msg := &types.Message{
			ID:        uuid.New().String(),
			Topic:     topic,
			Body:      message.Body,
			Headers:   make(map[string]string),
			Timestamp: time.Unix(0, message.Timestamp),
			Offset:    int64(message.Attempts),
		}

		// Handle message
		if err := handler(ctx, msg); err != nil {
			b.logger.Error("Failed to handle message",
				"topic", topic,
				"attempts", message.Attempts,
				"error", err)

			// Requeue message if not max attempts
			if message.Attempts < uint16(b.config.MaxRetries) {
				message.Requeue(time.Second * time.Duration(message.Attempts))
				return nil
			}

			// Max retries reached, finish message
			message.Finish()
			return err
		}

		// Successfully processed
		message.Finish()
		b.logger.Debug("Successfully processed message", "topic", topic)
		return nil
	}))

	// Connect to nsqlookupd
	err = consumer.ConnectToNSQLookupd(b.config.NsqlookupdAddress)
	if err != nil {
		return fmt.Errorf("failed to connect to nsqlookupd: %w", err)
	}

	b.consumers = append(b.consumers, consumer)
	return nil
}

// Close closes all connections
func (b *Broker) Close() error {
	b.logger.Info("Closing NSQ broker connections")

	// Stop outbox publisher if running
	if b.outboxPub != nil {
		b.outboxPub.Stop()
	}

	// Stop all consumers
	for _, consumer := range b.consumers {
		consumer.Stop()
		<-consumer.StopChan
	}

	// Stop producer
	if b.producer != nil {
		b.producer.Stop()
	}

	return nil
}

// Ping checks if the broker is healthy
func (b *Broker) Ping(ctx context.Context) error {
	if b.producer == nil {
		return fmt.Errorf("not connected to NSQ")
	}

	return b.producer.Ping()
}

// GetType returns the broker type
func (b *Broker) GetType() types.BrokerType {
	return types.BrokerTypeNSQ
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
