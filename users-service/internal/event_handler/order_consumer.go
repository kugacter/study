package event_handler

import (
	"context"
	"encoding/json"
	"log/slog"

	"ecom/users-service/internal/messaging"
	"github.com/google/uuid"
)

// OrderConsumer listens for order events to update user-related data.
type OrderConsumer struct {
	broker messaging.MessageBroker
	logger *slog.Logger
}

func NewOrderConsumer(broker messaging.MessageBroker, logger *slog.Logger) *OrderConsumer {
	return &OrderConsumer{
		broker: broker,
		logger: logger,
	}
}

// Start begins listening for events.
func (c *OrderConsumer) Start(ctx context.Context) {
	c.logger.Info("Starting order event consumer for users-service...")
	err := c.broker.Subscribe(ctx, "orders.events", c.handleOrderEvent)
	if err != nil {
		c.logger.Error("Failed to subscribe to orders.events", "error", err)
	}
}

// OrderEvent represents the data from an order event.
type OrderEvent struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
	Status string    `json:"status"`
}

func (c *OrderConsumer) handleOrderEvent(ctx context.Context, msg []byte) error {
	var event OrderEvent
	if err := json.Unmarshal(msg, &event); err != nil {
		c.logger.Error("Failed to unmarshal order event", "error", err)
		return nil // Don't requeue
	}

	// We only care about confirmed/completed orders
	switch event.Status {
	case "CONFIRMED", "PAID", "COMPLETED":
		c.logger.Info(
			"Order completed, updating user statistics (simulation)",
			"user_id", event.UserID.String(),
			"order_id", event.ID.String(),
		)
		// In a real application, you would call a use case here:
		// e.g., h.updateUserStatsHandler.Handle(ctx, UpdateUserStatsCommand{...})
	default:
		// Ignore other statuses
	}

	return nil
}
