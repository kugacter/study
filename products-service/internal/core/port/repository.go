package port

import (
	"context"

	"ecom/products-service/internal/core/domain"

	"github.com/google/uuid"
)

// ProductRepository defines the persistence interface for Product domain objects.
type ProductRepository interface {
	Save(ctx context.Context, product *domain.Product) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Product, error)
	FindAll(ctx context.Context) ([]*domain.Product, error)
	// You would add other methods like List, Delete etc.
}
