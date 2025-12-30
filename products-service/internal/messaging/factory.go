package messaging

import (
	"database/sql"
	"fmt"
	"log/slog"

	"ecom/products-service/internal/messaging/kafka"
	"ecom/products-service/internal/messaging/nats"
	"ecom/products-service/internal/messaging/nsq"
	"ecom/products-service/internal/messaging/rabbitmq"
	"ecom/products-service/internal/messaging/types"
)

// BrokerFactory creates message broker instances
type BrokerFactory struct {
	logger      *slog.Logger
	db          *sql.DB
	outboxStore types.OutboxStore
}

// NewBrokerFactory creates a new broker factory
func NewBrokerFactory(logger *slog.Logger, db *sql.DB) (*BrokerFactory, error) {
	var outboxStore types.OutboxStore
	if db != nil {
		store, err := types.NewPostgresOutboxStore(db, "outbox_messages", logger)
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
func (f *BrokerFactory) CreateBroker(config types.Config, brokerConfig interface{}) (types.MessageBroker, error) {
	f.logger.Info("Creating message broker", "type", config.Type)

	switch config.Type {
	case types.BrokerTypeKafka:
		return f.createKafkaBroker(brokerConfig)
	case types.BrokerTypeNATS:
		return f.createNATSBroker(brokerConfig)
	case types.BrokerTypeNSQ:
		return f.createNSQBroker(brokerConfig)
	case types.BrokerTypeRabbitMQ:
		return f.createRabbitMQBroker(brokerConfig)
	default:
		return nil, fmt.Errorf("unsupported broker type: %s", config.Type)
	}
}

func (f *BrokerFactory) createKafkaBroker(brokerConfig interface{}) (types.MessageBroker, error) {
	cfg, ok := brokerConfig.(kafka.Config)
	if !ok {
		return nil, fmt.Errorf("invalid Kafka configuration type")
	}

	broker := kafka.NewBroker(cfg, f.logger)
	return broker, nil
}

func (f *BrokerFactory) createNATSBroker(brokerConfig interface{}) (types.MessageBroker, error) {
	cfg, ok := brokerConfig.(nats.Config)
	if !ok {
		return nil, fmt.Errorf("invalid NATS configuration type")
	}

	broker := nats.NewBroker(cfg, f.logger, f.outboxStore)
	return broker, nil
}

func (f *BrokerFactory) createNSQBroker(brokerConfig interface{}) (types.MessageBroker, error) {
	cfg, ok := brokerConfig.(nsq.Config)
	if !ok {
		return nil, fmt.Errorf("invalid NSQ configuration type")
	}

	broker := nsq.NewBroker(cfg, f.logger, f.outboxStore)
	return broker, nil
}

func (f *BrokerFactory) createRabbitMQBroker(brokerConfig interface{}) (types.MessageBroker, error) {
	cfg, ok := brokerConfig.(rabbitmq.Config)
	if !ok {
		return nil, fmt.Errorf("invalid RabbitMQ configuration type")
	}

	broker := rabbitmq.NewBroker(cfg, f.logger, f.outboxStore)
	return broker, nil
}
