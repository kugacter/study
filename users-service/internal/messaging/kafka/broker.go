package kafka

import (
	"context"
	"log/slog"
	"time"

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
}

func NewBroker(config Config, logger *slog.Logger) *Broker {
	// Writer can be nil if this service only subscribes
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
	})
	if err != nil {
		b.logger.Error("Failed to write kafka message", "topic", topic, "error", err)
	}
	return err
}

func (b *Broker) Subscribe(ctx context.Context, topic string, handler func(ctx context.Context, msg []byte) error) error {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        b.config.Brokers,
		Topic:          topic,
		GroupID:        "users-service-group",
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
				if err := handler(ctx, m.Value); err != nil {
					b.logger.Error("Error handling message", "topic", topic, "error", err)
				}
			}
		}
	}()

	return nil
}

func (b *Broker) Close() error {
	if b.writer != nil {
		return b.writer.Close()
	}
	return nil
}
