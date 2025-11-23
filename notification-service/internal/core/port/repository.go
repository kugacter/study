package port

import (
	"context"

	"ecom/notification-service/internal/core/domain"
	"github.com/google/uuid"
)

// NotificationRepository defines the persistence interface for Notification domain objects.
type NotificationRepository interface {
	Save(ctx context.Context, notification *domain.Notification) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Notification, error)
	// Add methods for querying notifications (e.g., by recipient, status)
}
