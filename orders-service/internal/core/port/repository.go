package port

import (
	"context"

	"ecom/orders-service/internal/core/domain"
	"github.com/google/uuid"
)

// OrderRepository defines the persistence interface for Order domain objects.
type OrderRepository interface {
	Save(ctx context.Context, order *domain.Order) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Order, error)
	// Add methods for OrderItem if they are separate entities
}
