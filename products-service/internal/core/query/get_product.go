package query

import (
	"context"
	"ecom/products-service/internal/core/domain"
	"ecom/products-service/internal/core/port"
	"github.com/google/uuid"
)

type GetProductByIDHandler struct {
	repo port.ProductRepository
}

func NewGetProductByIDHandler(repo port.ProductRepository) *GetProductByIDHandler {
	return &GetProductByIDHandler{repo: repo}
}

func (h *GetProductByIDHandler) Handle(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	return h.repo.FindByID(ctx, id)
}
