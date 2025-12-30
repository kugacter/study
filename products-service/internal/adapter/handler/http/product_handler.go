package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"ecom/products-service/internal/core/command"
	"ecom/products-service/internal/core/port"

	"github.com/google/uuid"
)

type ProductHandler struct {
	createHandler *command.CreateProductHandler
	repo          port.ProductRepository
}

func NewProductHandler(createHandler *command.CreateProductHandler, repo port.ProductRepository) *ProductHandler {
	return &ProductHandler{
		createHandler: createHandler,
		repo:          repo,
	}
}

func (h *ProductHandler) HandleCreateProduct(w http.ResponseWriter, r *http.Request) {
	var cmd command.CreateProductCommand
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	product, err := h.createHandler.Handle(context.Background(), cmd)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create product: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(product)
}

func (h *ProductHandler) HandleGetProduct(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/products/"):]
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	product, err := h.repo.FindByID(context.Background(), id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get product: %v", err), http.StatusInternalServerError)
		return
	}
	if product == nil {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}

func (h *ProductHandler) HandleGetAllProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.repo.FindAll(context.Background())
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get all products: %v", err), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(products)
}
