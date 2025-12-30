package event_handler

import (
	"context"
	"encoding/json"
	"log/slog"

	"ecom/products-service/internal/core/command"
	"ecom/products-service/internal/messaging/types"

	"github.com/google/uuid"
)

// SagaEventConsumer listens for saga-related events and triggers corresponding use cases.
type SagaEventConsumer struct {
	broker                 types.MessageBroker
	reserveProductsHandler *command.ReserveProductsHandler
	logger                 *slog.Logger
}

func NewSagaEventConsumer(
	broker types.MessageBroker,
	reserveProductsHandler *command.ReserveProductsHandler,
	logger *slog.Logger,
) *SagaEventConsumer {
	return &SagaEventConsumer{
		broker:                 broker,
		reserveProductsHandler: reserveProductsHandler,
		logger:                 logger,
	}
}

// Start begins listening for saga events. This should be run in a goroutine.
func (c *SagaEventConsumer) Start(ctx context.Context) {
	c.logger.Info("Starting SAGA event consumer...")
	err := c.broker.Subscribe(ctx, "products.reservation.request", c.handleProductReservationRequest)
	if err != nil {
		c.logger.Error("Failed to subscribe to products.reservation.request", "error", err)
	}
}

// IncomingSagaPayload defines the structure of the event from the orders-service saga.
type IncomingSagaPayload struct {
	OrderID string `json:"order_id"`
	Items   []struct {
		ProductID string `json:"product_id"`
		Quantity  int    `json:"quantity"`
	} `json:"items"`
}

// ReplySagaPayload defines the structure for the saga reply event.
type ReplySagaPayload struct {
	OrderID string `json:"order_id"`
}

func (c *SagaEventConsumer) handleProductReservationRequest(ctx context.Context, msg *types.Message) error {
	var payload IncomingSagaPayload
	if err := json.Unmarshal(msg.Body, &payload); err != nil {
		c.logger.Error("Failed to unmarshal saga product reservation request", "error", err)
		return nil // Do not requeue malformed message
	}

	c.logger.Info("Handling SAGA product reservation request", "order_id", payload.OrderID)

	items := make([]command.ReserveProductItem, len(payload.Items))
	for i, item := range payload.Items {
		productID, err := uuid.Parse(item.ProductID)
		if err != nil {
			c.logger.Error("Failed to parse product ID from saga payload", "product_id", item.ProductID, "error", err)
			continue
		}
		items[i] = command.ReserveProductItem{
			ProductID: productID,
			Quantity:  item.Quantity,
		}
	}
	cmd := command.ReserveProductsCommand{Items: items}

	err := c.reserveProductsHandler.Handle(ctx, cmd)

	replyTopic := "products.reservation.success"
	if err != nil {
		replyTopic = "products.reservation.failure"
		c.logger.Warn("Saga product reservation failed", "order_id", payload.OrderID, "error", err)
	}

	replyPayload := ReplySagaPayload{OrderID: payload.OrderID}
	replyMsg, _ := json.Marshal(replyPayload)

	if pubErr := c.broker.Publish(ctx, replyTopic, replyMsg); pubErr != nil {
		c.logger.Error("Failed to publish saga reservation reply", "order_id", payload.OrderID, "topic", replyTopic, "error", pubErr)
		return pubErr
	}

	c.logger.Info("Successfully published saga product reservation reply", "order_id", payload.OrderID, "topic", replyTopic)
	return nil
}
