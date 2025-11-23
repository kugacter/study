package command

import (
	"context"
	"ecom/products-service/internal/core/domain"
	"ecom/products-service/internal/core/port"
	"github.com/google/uuid"
	"time"
)

type CreateProductHandler struct {
	repo port.ProductRepository
}

func NewCreateProductHandler(repo port.ProductRepository) *CreateProductHandler {
	return &CreateProductHandler{repo: repo}
}

type CreateProductCommand struct {
	Name        string
	Description string
	Price       float64
	Stock       int
}

func (h *CreateProductHandler) Handle(ctx context.Context, cmd CreateProductCommand) (*domain.Product, error) {
	product := &domain.Product{
		ID:            uuid.New(),
		Name:          cmd.Name,
		Description:   cmd.Description,
		Price:         cmd.Price,
		StockQuantity: cmd.Stock,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := h.repo.Save(ctx, product); err != nil {
		return nil, err
	}

	return product, nil
}
