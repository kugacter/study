package event_handler

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"ecom/products-service/internal/core/domain"
	"ecom/products-service/internal/core/port" // Assuming a port for product updates
	"ecom/products-service/internal/core/valueobject"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

const (
	OrderCreatedTopic = "order-created"
	GroupID           = "products-service-group"
)

type OrderEventConsumer struct {
	reader      *kafka.Reader
	productRepo port.ProductRepository // Repository to update product stock
}

func NewOrderEventConsumer(kafkaBroker string, productRepo port.ProductRepository) *OrderEventConsumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{kafkaBroker},
		Topic:   OrderCreatedTopic,
		GroupID: GroupID,
	})
	return &OrderEventConsumer{reader: r, productRepo: productRepo}
}

func (c *OrderEventConsumer) Start(ctx context.Context) {
	log.Println("Products Kafka consumer started...")
	for {
		m, err := c.reader.ReadMessage(ctx)
		if err != nil {
			log.Printf("Error reading kafka message: %v", err)
			// Retry after a delay instead of breaking
			select {
			case <-ctx.Done():
				return
			case <-time.After(5 * time.Second):
				continue
			}
		}

		log.Printf("Received OrderCreated event: Key=%s", string(m.Key))

		var order OrderEvent
		if err := json.Unmarshal(m.Value, &order); err != nil {
			log.Printf("Failed to unmarshal OrderEvent: %v", err)
			continue
		}

		// Process order items to reduce stock
		for _, item := range order.Items {
			product, err := c.productRepo.FindByID(ctx, item.ProductID)
			if err != nil {
				log.Printf("Error finding product %s: %v", item.ProductID, err)
				continue
			}
			if product == nil {
				log.Printf("Product %s not found for order item", item.ProductID)
				continue
			}

			if product.StockQuantity < item.Quantity {
				log.Printf("Insufficient stock for product %s. Available: %d, Ordered: %d", product.ID, product.StockQuantity, item.Quantity)
				// In a real system, this would trigger a compensation or error flow
				continue
			}

			product.StockQuantity -= item.Quantity
			if err := c.productRepo.Save(ctx, product); err != nil { // Assuming Save handles updates
				log.Printf("Failed to update stock for product %s: %v", product.ID, err)
			} else {
				log.Printf("Reduced stock for product %s by %d. New stock: %d", product.ID, item.Quantity, product.StockQuantity)
			}
		}
	}
}

func (c *OrderEventConsumer) Close() {
	c.reader.Close()
}

// OrderEvent struct to match the published event from orders-service
type OrderEvent struct {
	ID         uuid.UUID               `json:"id"`
	UserID     uuid.UUID               `json:"user_id"`
	Status     valueobject.OrderStatus `json:"status"`
	TotalPrice float64                 `json:"total_price"`
	Items      []domain.OrderItem      `json:"items"`
}
