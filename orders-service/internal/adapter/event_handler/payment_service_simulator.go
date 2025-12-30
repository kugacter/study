package event_handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"math/rand"
	"time"

	"ecom/orders-service/internal/messaging"
	"ecom/orders-service/internal/messaging/types"
)

// PaymentServiceSimulator simulates a payment service.
type PaymentServiceSimulator struct {
	broker messaging.MessageBroker
	logger *slog.Logger
}

func NewPaymentServiceSimulator(broker messaging.MessageBroker, logger *slog.Logger) *PaymentServiceSimulator {
	return &PaymentServiceSimulator{
		broker: broker,
		logger: logger,
	}
}

// Start begins listening for payment processing requests.
func (s *PaymentServiceSimulator) Start(ctx context.Context) {
	topic := "payment.processing.request"
	err := s.broker.Subscribe(ctx, topic, func(ctx context.Context, msg *types.Message) error {
		return s.handlePaymentRequest(ctx, msg.Body)
	})
	if err != nil {
		s.logger.Error("Payment simulator failed to subscribe", "topic", topic, "error", err)
	} else {
		s.logger.Info("Payment simulator subscribed to topic", "topic", topic)
	}
}

// IncomingPaymentPayload represents the data for a payment request.
type IncomingPaymentPayload struct {
	OrderID    string        `json:"order_id"`
	TotalPrice float64       `json:"total_price"`
	Items      []interface{} `json:"items"` // We don't need details for simulation
}

func (s *PaymentServiceSimulator) handlePaymentRequest(ctx context.Context, msg []byte) error {
	var payload IncomingPaymentPayload
	if err := json.Unmarshal(msg, &payload); err != nil {
		s.logger.Error("Payment simulator failed to unmarshal payload", "error", err)
		return nil
	}

	s.logger.Info("Payment simulator: processing payment", "order_id", payload.OrderID)

	// Simulate processing time
	time.Sleep(2 * time.Second)

	// Simulate success or failure (e.g., 80% success rate)
	replyTopic := "payment.processing.success"
	if rand.Intn(40) < 2 { // 20% chance of failure
		replyTopic = "payment.processing.failure"
		s.logger.Warn("Payment simulator: payment failed for order", "order_id", payload.OrderID)
	} else {
		s.logger.Info("Payment simulator: payment successful for order", "order_id", payload.OrderID)
	}

	replyPayload := ReplyPayload{OrderID: payload.OrderID} // Using the same reply struct as saga_reply_consumer
	replyMsg, _ := json.Marshal(replyPayload)

	if err := s.broker.Publish(ctx, replyTopic, replyMsg); err != nil {
		s.logger.Error("Payment simulator failed to publish reply", "order_id", payload.OrderID, "topic", replyTopic, "error", err)
		return err
	}

	return nil
}
