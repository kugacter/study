package event_handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"ecom/notification-service/internal/core" // Import the new NotificationService
	"ecom/notification-service/internal/core/domain"
	"ecom/notification-service/internal/core/port"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

const (
	OrderCreatedTopic = "order-created"
	GroupID           = "notification-service-group"
)

type OrderEventConsumer struct {
	reader              *kafka.Reader
	notificationService *core.NotificationService // Add NotificationService
	notificationRepo    port.NotificationRepository
}

func NewOrderEventConsumer(kafkaBroker string, notificationService *core.NotificationService, notificationRepo port.NotificationRepository) *OrderEventConsumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{kafkaBroker},
		Topic:   OrderCreatedTopic,
		GroupID: GroupID,
	})
	return &OrderEventConsumer{reader: r, notificationService: notificationService, notificationRepo: notificationRepo}
}

// Start consuming messages
func (c *OrderEventConsumer) Start(ctx context.Context) {
	log.Println("Kafka consumer started...")
	for {
		m, err := c.reader.ReadMessage(ctx)
		if err != nil {
			log.Printf("Error reading kafka message: %v", err)
			break // or continue, depending on error
		}

		log.Printf("Received message from topic %s: Key=%s", m.Topic, string(m.Key))

		var order OrderEvent // Use a specific event struct
		if err := json.Unmarshal(m.Value, &order); err != nil {
			log.Printf("Failed to unmarshal message: %v", err)
			continue
		}

		// Trigger notification logic
		notification := &domain.Notification{
			ID:        uuid.New(),
			Recipient: order.UserID.String(), // Assuming UserID can be used as recipient for now
			Channel:   domain.ChannelEmail,
			Subject:   fmt.Sprintf("Order %s Created", order.ID),
			Body:      fmt.Sprintf("Your order %s has been created. Total: %.2f", order.ID, order.TotalPrice),
			Status:    domain.StatusPending,
		}

		if err := c.notificationService.SendEmail(ctx, notification); err != nil {
			log.Printf("Failed to send email for order %s: %v", order.ID, err)
		}
		c.notificationRepo.Save(ctx, notification)
	}
}

func (c *OrderEventConsumer) Close() {
	c.reader.Close()
}

// OrderEvent struct to match the published event from orders-service
type OrderEvent struct {
	ID         uuid.UUID          `json:"id"`
	UserID     uuid.UUID          `json:"user_id"`
	Status     domain.OrderStatus `json:"status"`
	TotalPrice float64            `json:"total_price"`
	// Items      []domain.OrderItem `json:"items"` // Not needed for notification
}
