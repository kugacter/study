package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"ecom/orders-service/internal/core/command"
	"ecom/orders-service/internal/core/domain"
	"ecom/orders-service/internal/core/query"

	"github.com/google/uuid"
)

type OrderHandler struct {
	createOrderHandler  *command.CreateOrderHandler
	getOrderByIDHandler *query.GetOrderByIDHandler
}

func NewOrderHandler(
	createOrderHandler *command.CreateOrderHandler,
	getOrderByIDHandler *query.GetOrderByIDHandler,
) *OrderHandler {
	return &OrderHandler{
		createOrderHandler:  createOrderHandler,
		getOrderByIDHandler: getOrderByIDHandler,
	}
}

func (h *OrderHandler) HandleCreateOrder(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID string `json:"user_id"`
		Items  []struct {
			ProductID string  `json:"product_id"`
			Quantity  int     `json:"quantity"`
			Price     float64 `json:"price"`
		} `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var items []domain.OrderItem
	for _, itemReq := range req.Items {
		productID, err := uuid.Parse(itemReq.ProductID)
		if err != nil {
			http.Error(w, "Invalid product ID in item", http.StatusBadRequest)
			return
		}
		items = append(items, domain.OrderItem{
			ID:           uuid.New(), // Generate ID for order item
			ProductID:    productID,
			Quantity:     itemReq.Quantity,
			PricePerUnit: itemReq.Price,
		})
	}

	cmd := command.CreateOrderCommand{
		UserID: userID,
		Items:  items,
	}

	order, err := h.createOrderHandler.Handle(context.Background(), cmd)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create order: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(order)
}

func (h *OrderHandler) HandleGetOrder(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/orders/"):]
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid order ID", http.StatusBadRequest)
		return
	}

	order, err := h.getOrderByIDHandler.Handle(context.Background(), id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get order: %v", err), http.StatusInternalServerError)
		return
	}
	if order == nil {
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}
