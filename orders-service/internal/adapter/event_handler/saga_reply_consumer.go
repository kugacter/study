package event_handler

import (
	"context"
	"encoding/json"
	"log/slog"

	"ecom/orders-service/internal/messaging"
	"ecom/orders-service/internal/messaging/types"
)

// SagaReplyConsumer listens for replies from services participating in a saga.
type SagaReplyConsumer struct {
	broker       messaging.MessageBroker
	orchestrator *messaging.SagaOrchestrator
	logger       *slog.Logger
}

func NewSagaReplyConsumer(
	broker messaging.MessageBroker,
	orchestrator *messaging.SagaOrchestrator,
	logger *slog.Logger,
) *SagaReplyConsumer {
	return &SagaReplyConsumer{
		broker:       broker,
		orchestrator: orchestrator,
		logger:       logger,
	}
}

// Start begins listening for saga reply events.
func (c *SagaReplyConsumer) Start(ctx context.Context) {
	// A real implementation might get these topics from a central registry.
	replyTopics := []string{
		"products.reservation.success",
		"products.reservation.failure",
		"payment.processing.success",
		"payment.processing.failure",
	}

	for _, topic := range replyTopics {
		err := c.broker.Subscribe(ctx, topic, func(ctx context.Context, msg *types.Message) error {
			return c.handleSagaReply(ctx, topic, msg.Body)
		})
		if err != nil {
			c.logger.Error("Failed to subscribe to saga reply topic", "topic", topic, "error", err)
		} else {
			c.logger.Info("Subscribed to saga reply topic", "topic", topic)
		}
	}
}

type ReplyPayload struct {
	OrderID string `json:"order_id"`
}

func (c *SagaReplyConsumer) handleSagaReply(ctx context.Context, topic string, msg []byte) error {
	var payload ReplyPayload
	if err := json.Unmarshal(msg, &payload); err != nil {
		c.logger.Error("Failed to unmarshal saga reply payload", "topic", topic, "error", err)
		return nil // Malformed message, don't requeue
	}

	sagaID := payload.OrderID
	if sagaID == "" {
		c.logger.Error("Saga reply payload missing order_id (saga_id)", "topic", topic)
		return nil
	}

	c.logger.Info("Handling saga reply", "saga_id", sagaID, "topic", topic)

	err := c.orchestrator.HandleReply(ctx, sagaID, topic, msg)
	if err != nil {
		c.logger.Error("Error handling saga reply", "saga_id", sagaID, "topic", topic, "error", err)
		// This might require manual intervention or a retry mechanism.
		return err
	}

	return nil
}
