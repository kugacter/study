package command

import (
	"context"
	"ecom/orders-service/internal/adapter/client" // Import gRPC client
	"ecom/orders-service/internal/core/domain"
	"ecom/orders-service/internal/core/port"
	"errors"
	"log"

	// Assume a repository port exists
	// "ecom/orders-service/internal/core/port"
	"time"

	"github.com/google/uuid"
)

// This is a simplified CreateOrderHandler for demonstration
type CreateOrderHandler struct {
	repo port.OrderRepository

	eventProducer interface {
		PublishOrderCreated(context.Context, *domain.Order) error
	}
	userService client.UserServiceClient // Add UserServiceClient

}

func NewCreateOrderHandler(repo port.OrderRepository, producer interface {
	PublishOrderCreated(context.Context, *domain.Order) error
}, userService client.UserServiceClient) *CreateOrderHandler {
	return &CreateOrderHandler{
		repo:          repo,
		eventProducer: producer,
		userService:   userService,
	}
}

type CreateOrderCommand struct {
	UserID uuid.UUID
	Items  []domain.OrderItem
}

func (h *CreateOrderHandler) Handle(ctx context.Context, cmd CreateOrderCommand) (*domain.Order, error) {
	// 1. Validate UserID via gRPC
	_, err := h.userService.GetUser(ctx, cmd.UserID.String())
	if err != nil {
		log.Printf("Failed to get user %s via gRPC: %v", cmd.UserID, err)
		return nil, errors.New("user not found or service unavailable") // Return a more specific error
	}

	// 2. Calculate total price (simplified)
	var totalPrice float64
	for _, item := range cmd.Items {
		totalPrice += item.PricePerUnit * float64(item.Quantity)
	}

	// 3. Create order domain object
	order := &domain.Order{
		ID:         uuid.New(),
		UserID:     cmd.UserID,
		Status:     domain.StatusPending,
		Items:      cmd.Items,
		TotalPrice: totalPrice,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	// 4. Save to database
	if err := h.repo.Save(ctx, order); err != nil {
		log.Printf("Failed to save order: %v", err)
		return nil, errors.New("failed to save order")
	}

	// 5. Publish event
	if err := h.eventProducer.PublishOrderCreated(ctx, order); err != nil {
		// Handle failure, maybe log or retry, will be handled by the event producer
		log.Printf("Failed to publish OrderCreatedEvent: %v", err)
	}

	return order, nil
}
