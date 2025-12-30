package event_handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"ecom/notification-service/internal/core"
	"ecom/notification-service/internal/core/domain"
	"ecom/notification-service/internal/core/port"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

const (
	// Listen to a general orders topic now
	OrderEventsTopic = "order.confirmed"
	GroupID          = "notification-service-group"
)

type OrderEventConsumer struct {
	reader              *kafka.Reader
	notificationService *core.NotificationService
	notificationRepo    port.NotificationRepository
}

func NewOrderEventConsumer(kafkaBroker string, notificationService *core.NotificationService, notificationRepo port.NotificationRepository) *OrderEventConsumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{kafkaBroker},
		Topic:   OrderEventsTopic, // Updated Topic
		GroupID: GroupID,
	})
	return &OrderEventConsumer{reader: r, notificationService: notificationService, notificationRepo: notificationRepo}
}

// Start consuming messages
func (c *OrderEventConsumer) Start(ctx context.Context) {
	log.Println("Kafka consumer started, listening to topic:", OrderEventsTopic)
	for {
		m, err := c.reader.ReadMessage(ctx)
		if err != nil {
			log.Printf("Error reading kafka message: %v", err)
			break
		}

		var order OrderEvent
		if err := json.Unmarshal(m.Value, &order); err != nil {
			log.Printf("Failed to unmarshal message: %v", err)
			continue
		}

		log.Printf("Received Order Event for order %s with status %s", order.ID, order.Status)

		var notification *domain.Notification

		// Decide which notification to send based on order status
		switch order.Status {
		case domain.OrderStatusConfirmed, domain.OrderStatusPaid, domain.OrderStatusShipped:
			notification = &domain.Notification{
				ID:        uuid.New(),
				Recipient: order.UserID.String(),
				Channel:   domain.ChannelEmail,
				Subject:   fmt.Sprintf("Your Order %s has been Confirmed!", order.ID),
				Body:      fmt.Sprintf("Your order %s with a total of %.2f has been confirmed and is being processed.", order.ID, order.TotalPrice),
				Status:    domain.StatusPending,
			}
		case domain.OrderStatusCancelled:
			notification = &domain.Notification{
				ID:        uuid.New(),
				Recipient: order.UserID.String(),
				Channel:   domain.ChannelEmail,
				Subject:   fmt.Sprintf("Your Order %s has been Cancelled", order.ID),
				Body:      fmt.Sprintf("We are sorry to inform you that your order %s has been cancelled.", order.ID),
				Status:    domain.StatusPending,
			}
		default:
			// Ignore other statuses like PENDING, SAGA_IN_PROGRESS etc.
			log.Printf("Ignoring order event with status: %s", order.Status)
		}

		// If a notification was created, send and save it
		if notification != nil {
			if err := c.notificationService.SendEmail(ctx, notification); err != nil {
				log.Printf("Failed to send email for order %s: %v", order.ID, err)
				// Don't save if sending failed, or update status to FAILED
				continue
			}
			if err := c.notificationRepo.Save(ctx, notification); err != nil {
				log.Printf("Failed to save notification for order %s: %v", order.ID, err)
			}
		}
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
}
