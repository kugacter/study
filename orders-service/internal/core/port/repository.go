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
}

type SagaStore interface {
	CreateSaga(ctx context.Context, saga *domain.Saga) error
	GetSaga(ctx context.Context, id string) (*domain.Saga, error)
	UpdateSagaStatus(ctx context.Context, id string, status domain.SagaStatus) error
	CreateStep(ctx context.Context, step *domain.SagaStep) error
	GetSteps(ctx context.Context, sagaID string) ([]*domain.SagaStep, error)
	UpdateStepStatus(ctx context.Context, id string, status domain.SagaStepStatus) error
	IncrementStepAttempts(ctx context.Context, id string) error
	GetPendingSagas(ctx context.Context, limit int) ([]*domain.Saga, error)

	UpdateSagaCurrentStep(ctx context.Context, id string, step int) error
}
