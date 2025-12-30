package messaging

import (
	"database/sql"
	"fmt"
	"log/slog"

	"ecom/orders-service/internal/infrastructure/outbox"
	"ecom/orders-service/internal/messaging/kafka"
	"ecom/orders-service/internal/messaging/nats"
	"ecom/orders-service/internal/messaging/nsq"
	"ecom/orders-service/internal/messaging/rabbitmq"
)

// BrokerFactory creates message broker instances
type BrokerFactory struct {
	logger      *slog.Logger
	db          *sql.DB
	outboxStore OutboxStore
}

// NewBrokerFactory creates a new broker factory
func NewBrokerFactory(logger *slog.Logger, db *sql.DB) (*BrokerFactory, error) {
	var outboxStore OutboxStore
	if db != nil {
		store, err := outbox.NewPostgresOutboxStore(db, "outbox_messages", logger)
		if err != nil {
			return nil, fmt.Errorf("failed to create outbox store: %w", err)
		}
		outboxStore = store
	}

	return &BrokerFactory{
		logger:      logger,
		db:          db,
		outboxStore: outboxStore,
	}, nil
}

// CreateBroker creates a message broker based on configuration
func (f *BrokerFactory) CreateBroker(config Config, brokerConfig interface{}) (MessageBroker, error) {
	f.logger.Info("Creating message broker", "type", config.Type)

	switch config.Type {
	case BrokerTypeKafka:
		return f.createKafkaBroker(brokerConfig)
	case BrokerTypeNATS:
		return f.createNATSBroker(brokerConfig)
	case BrokerTypeNSQ:
		return f.createNSQBroker(brokerConfig)
	case BrokerTypeRabbitMQ:
		return f.createRabbitMQBroker(brokerConfig)
	default:
		return nil, fmt.Errorf("unsupported broker type: %s", config.Type)
	}
}

func (f *BrokerFactory) createKafkaBroker(brokerConfig interface{}) (MessageBroker, error) {
	cfg, ok := brokerConfig.(kafka.Config)
	if !ok {
		return nil, fmt.Errorf("invalid Kafka configuration type")
	}

	broker := kafka.NewBroker(cfg, f.logger, f.outboxStore)
	return broker, nil
}

func (f *BrokerFactory) createNATSBroker(brokerConfig interface{}) (MessageBroker, error) {
	cfg, ok := brokerConfig.(nats.Config)
	if !ok {
		return nil, fmt.Errorf("invalid NATS configuration type")
	}

	broker := nats.NewBroker(cfg, f.logger, f.outboxStore)
	return broker, nil
}

func (f *BrokerFactory) createNSQBroker(brokerConfig interface{}) (MessageBroker, error) {
	cfg, ok := brokerConfig.(nsq.Config)
	if !ok {
		return nil, fmt.Errorf("invalid NSQ configuration type")
	}

	broker := nsq.NewBroker(cfg, f.logger, f.outboxStore)
	return broker, nil
}

func (f *BrokerFactory) createRabbitMQBroker(brokerConfig interface{}) (MessageBroker, error) {
	cfg, ok := brokerConfig.(rabbitmq.Config)
	if !ok {
		return nil, fmt.Errorf("invalid RabbitMQ configuration type")
	}

	broker := rabbitmq.NewBroker(cfg, f.logger, f.outboxStore)
	return broker, nil
}
