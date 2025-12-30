package command

import (
	"context"
	"fmt"

	"ecom/products-service/internal/core/domain"
	"ecom/products-service/internal/core/port"

	"github.com/google/uuid"
)

type ReserveProductItem struct {
	ProductID uuid.UUID `json:"product_id"`
	Quantity  int       `json:"quantity"`
}

type ReserveProductsCommand struct {
	Items []ReserveProductItem
}

type ReserveProductsHandler struct {
	repo port.ProductRepository
}

func NewReserveProductsHandler(repo port.ProductRepository) *ReserveProductsHandler {
	return &ReserveProductsHandler{repo: repo}
}

func (h *ReserveProductsHandler) Handle(ctx context.Context, cmd ReserveProductsCommand) error {
	productsToUpdate := make([]*domain.Product, 0, len(cmd.Items))
	for _, item := range cmd.Items {
		product, err := h.repo.FindByID(ctx, item.ProductID)
		if err != nil {
			return fmt.Errorf("product with ID %s not found: %w", item.ProductID, err)
		}

		if product.StockQuantity < item.Quantity {
			return fmt.Errorf("insufficient stock for product %s: available %d, requested %d", product.ID, product.StockQuantity, item.Quantity)
		}
		productsToUpdate = append(productsToUpdate, product)
	}

	for i, item := range cmd.Items {
		product := productsToUpdate[i]
		product.StockQuantity -= item.Quantity
		if err := h.repo.Save(ctx, product); err != nil {
			return fmt.Errorf("failed to update stock for product %s: %w", product.ID, err)
		}
	}

	return nil
}
