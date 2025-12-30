package kafka

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"ecom/products-service/internal/messaging/types"
	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

// Broker implements the messaging.MessageBroker interface for Kafka.
type Broker struct {
	writer *kafka.Writer
	logger *slog.Logger
	config Config
}

// Config holds Kafka-specific configuration.
type Config struct {
	Brokers []string
	GroupID string
}

func NewBroker(config Config, logger *slog.Logger) *Broker {
	writer := &kafka.Writer{
		Addr:     kafka.TCP(config.Brokers...),
		Balancer: &kafka.LeastBytes{},
	}
	return &Broker{
		writer: writer,
		logger: logger,
		config: config,
	}
}

func (b *Broker) Publish(ctx context.Context, topic string, message []byte) error {
	err := b.writer.WriteMessages(ctx, kafka.Message{
		Topic: topic,
		Value: message,
		Key:   []byte(uuid.New().String()),
	})
	if err != nil {
		b.logger.Error("Failed to write kafka message", "topic", topic, "error", err)
	}
	return err
}

func (b *Broker) PublishWithOutbox(ctx context.Context, topic string, message []byte, headers map[string]string) error {
	b.logger.Warn("PublishWithOutbox is not implemented for this broker")
	// Or, just publish directly as a fallback
	return b.Publish(ctx, topic, message)
}

func (b *Broker) Subscribe(ctx context.Context, topic string, handler types.MessageHandler) error {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        b.config.Brokers,
		Topic:          topic,
		GroupID:        b.config.GroupID,
		MinBytes:       10e3, // 10KB
		MaxBytes:       10e6, // 10MB
		CommitInterval: time.Second,
	})

	go func() {
		for {
			select {
			case <-ctx.Done():
				b.logger.Info("Closing subscription due to context cancellation", "topic", topic)
				reader.Close()
				return
			default:
				m, err := reader.ReadMessage(ctx)
				if err != nil {
					b.logger.Error("Error reading kafka message", "topic", topic, "error", err)
					continue
				}

				headers := make(map[string]string)
				for _, h := range m.Headers {
					headers[h.Key] = string(h.Value)
				}

				msg := &types.Message{
					ID:        string(m.Key),
					Topic:     m.Topic,
					Body:      m.Value,
					Headers:   headers,
					Timestamp: m.Time,
					Offset:    m.Offset,
				}

				if err := handler(ctx, msg); err != nil {
					b.logger.Error("Error handling message", "topic", topic, "error", err)
					// Error handling strategy can be more sophisticated here (e.g., dead-letter queue)
				}
			}
		}
	}()

	return nil
}

func (b *Broker) Connect(ctx context.Context) error {
	// For kafka-go, connection is handled implicitly. We can do a Ping as a connection check.
	return b.Ping(ctx)
}

func (b *Broker) Ping(ctx context.Context) error {
	conn, err := kafka.DialContext(ctx, "tcp", b.config.Brokers[0])
	if err != nil {
		return fmt.Errorf("kafka Ping failed: %w", err)
	}
	defer conn.Close()
	return nil
}

func (b *Broker) Close() error {
	return b.writer.Close()
}

func (b *Broker) GetType() types.BrokerType {
	return types.BrokerTypeKafka
}
