package port

import (
	"context"

	"ecom/users-service/internal/core/domain"
	"github.com/google/uuid"
)

// UserRepository defines the persistence interface for User domain objects.
type UserRepository interface {
	Save(ctx context.Context, user *domain.User) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
}
