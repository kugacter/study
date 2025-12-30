package messaging

import "ecom/orders-service/internal/messaging/types"

type MessageBroker = types.MessageBroker
type MessageHandler = types.MessageHandler
type Message = types.Message
type BrokerType = types.BrokerType
type Config = types.Config
type RetryConfig = types.RetryConfig
type OutboxConfig = types.OutboxConfig
type OutboxStore = types.OutboxStore
type OutboxMessage = types.OutboxMessage
type OutboxStatus = types.OutboxStatus

const (
	BrokerTypeKafka    = types.BrokerTypeKafka
	BrokerTypeNATS     = types.BrokerTypeNATS
	BrokerTypeNSQ      = types.BrokerTypeNSQ
	BrokerTypeRabbitMQ = types.BrokerTypeRabbitMQ

	OutboxStatusPending   = types.OutboxStatusPending
	OutboxStatusPublished = types.OutboxStatusPublished
	OutboxStatusFailed    = types.OutboxStatusFailed
)

var (
	DefaultRetryConfig  = types.DefaultRetryConfig
	DefaultOutboxConfig = types.DefaultOutboxConfig
)
