package command

import (
	"context"
	"ecom/orders-service/internal/core/domain"
	"ecom/orders-service/internal/core/port"
	"ecom/orders-service/internal/messaging"
	"errors"
	"time"

	"github.com/google/uuid"
)

type CreateOrderHandler struct {
	repo             port.OrderRepository
	sagaOrchestrator *messaging.SagaOrchestrator
}

func NewCreateOrderHandler(repo port.OrderRepository, sagaOrchestrator *messaging.SagaOrchestrator) *CreateOrderHandler {
	return &CreateOrderHandler{
		repo:             repo,
		sagaOrchestrator: sagaOrchestrator,
	}
}

type CreateOrderCommand struct {
	UserID uuid.UUID
	Items  []domain.OrderItem
}

// Handle now creates a pending order and starts the Create Order Saga.
func (h *CreateOrderHandler) Handle(ctx context.Context, cmd CreateOrderCommand) (*domain.Order, error) {
	var totalPrice float64
	for _, item := range cmd.Items {
		totalPrice += item.PricePerUnit * float64(item.Quantity)
	}

	order := &domain.Order{
		ID:         uuid.New(),
		UserID:     cmd.UserID,
		Status:     domain.StatusSagaInProgress,
		Items:      cmd.Items,
		TotalPrice: totalPrice,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := h.repo.Save(ctx, order); err != nil {
		return nil, errors.New("failed to save initial order")
	}

	createOrderSaga := domain.SagaDefinition{
		Name: "CreateOrderSaga",
		Steps: []domain.SagaStepDefinition{
			{
				Name:         "ReserveProducts",
				Action:       "products.reservation.request",
				SuccessTopic: "products.reservation.success",
				FailureTopic: "products.reservation.failure",
				Compensation: "products.reservation.cancel",
			},
			{
				Name:         "ProcessPayment",
				Action:       "payment.processing.request",
				SuccessTopic: "payment.processing.success",
				FailureTopic: "payment.processing.failure",
				Compensation: "payment.processing.refund",
			},
			{
				Name:            "ConfirmOrder",
				Action:          "order.confirmed",
				IsFireAndForget: true,
			},
		},
	}

	payload := map[string]interface{}{
		"order_id": order.ID.String(),
		"user_id":  order.UserID.String(),
		"items":    order.Items,
	}

	_, err := h.sagaOrchestrator.StartSaga(ctx, createOrderSaga, payload)
	if err != nil {
		return nil, errors.New("failed to start order processing saga")
	}

	return order, nil
}
