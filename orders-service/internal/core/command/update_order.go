package command

import (
	"context"
	"ecom/orders-service/internal/core/domain"
	"log"
	"time"

	"github.com/google/uuid"
)

type UpdateOrderHandler struct {
	// repo port.OrderRepository // Assume a repository port exists
	updateEventProducer interface {
		PublishOrderUpdated(context.Context, *domain.Order) error
	}
}

func NewUpdateOrderHandler(producer interface {
	PublishOrderUpdated(context.Context, *domain.Order) error
}) *UpdateOrderHandler {
	return &UpdateOrderHandler{updateEventProducer: producer}
}

type UpdateOrderCommand struct {
	OrderID uuid.UUID
	Status  domain.OrderStatus
	// Other fields to update
}

func (h *UpdateOrderHandler) Handle(ctx context.Context, cmd UpdateOrderCommand) (*domain.Order, error) {
	// 1. Retrieve order from database (omitted for brevity)
	// order, err := h.repo.FindByID(ctx, cmd.OrderID)
	// if err != nil { ... }
	// if order == nil { return nil, errors.New("order not found") }

	// For demonstration, create a mock order
	order := &domain.Order{
		ID:         cmd.OrderID,
		UserID:     uuid.New(), // Mock user ID
		Status:     cmd.Status,
		TotalPrice: 100.0,      // Mock total price
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	// 2. Update order fields
	order.Status = cmd.Status
	order.UpdatedAt = time.Now()

	// 3. Save updated order to database (omitted for brevity)
	// if err := h.repo.Save(ctx, order); err != nil { ... }

	// 4. Publish OrderUpdatedEvent
	if err := h.updateEventProducer.PublishOrderUpdated(ctx, order); err != nil {
		log.Printf("Failed to publish OrderUpdatedEvent: %v", err)
	}

	return order, nil
}
