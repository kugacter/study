package query

import (
	"context"
	"ecom/orders-service/internal/core/domain"
	"ecom/orders-service/internal/core/port"
	"github.com/google/uuid"
)

type GetOrderByIDHandler struct {
	repo port.OrderRepository
}

func NewGetOrderByIDHandler(repo port.OrderRepository) *GetOrderByIDHandler {
	return &GetOrderByIDHandler{repo: repo}
}

func (h *GetOrderByIDHandler) Handle(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	return h.repo.FindByID(ctx, id)
}
