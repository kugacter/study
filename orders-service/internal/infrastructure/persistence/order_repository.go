package persistence

import (
	"context"
	"database/sql"
	"fmt"

	"ecom/orders-service/internal/core/domain"
	"ecom/orders-service/internal/core/port"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

// PostgresOrderRepository implements port.OrderRepository for PostgreSQL
type PostgresOrderRepository struct {
	db *sql.DB
}

// NewPostgresOrderRepository creates a new PostgreSQL order repository
func NewPostgresOrderRepository(db *sql.DB) (port.OrderRepository, error) {
	return &PostgresOrderRepository{db: db}, nil
}

// Save persists an order to the database
func (r *PostgresOrderRepository) Save(ctx context.Context, order *domain.Order) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Save order
	query := `
		INSERT INTO orders (id, user_id, status, total_price, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO UPDATE
		SET user_id = $2, status = $3, total_price = $4, updated_at = $6
	`
	_, err = tx.ExecContext(ctx, query,
		order.ID,
		order.UserID,
		order.Status,
		order.TotalPrice,
		order.CreatedAt,
		order.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to save order: %w", err)
	}

	// Delete existing order items if updating
	_, err = tx.ExecContext(ctx, "DELETE FROM order_items WHERE order_id = $1", order.ID)
	if err != nil {
		return fmt.Errorf("failed to delete existing order items: %w", err)
	}

	// Save order items
	itemQuery := `
		INSERT INTO order_items (id, order_id, product_id, quantity, price_per_unit)
		VALUES ($1, $2, $3, $4, $5)
	`
	for _, item := range order.Items {
		_, err := tx.ExecContext(ctx, itemQuery,
			item.ID,
			order.ID,
			item.ProductID,
			item.Quantity,
			item.PricePerUnit,
		)
		if err != nil {
			return fmt.Errorf("failed to save order item: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// FindByID retrieves an order by its ID
func (r *PostgresOrderRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	order := &domain.Order{}
	query := "SELECT id, user_id, status, total_price, created_at, updated_at FROM orders WHERE id = $1"

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&order.ID,
		&order.UserID,
		&order.Status,
		&order.TotalPrice,
		&order.CreatedAt,
		&order.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find order: %w", err)
	}

	// Fetch order items
	itemQuery := "SELECT id, product_id, quantity, price_per_unit FROM order_items WHERE order_id = $1"
	rows, err := r.db.QueryContext(ctx, itemQuery, id)
	if err != nil {
		return nil, fmt.Errorf("failed to query order items: %w", err)
	}
	defer rows.Close()

	var items []domain.OrderItem
	for rows.Next() {
		var item domain.OrderItem
		item.OrderID = order.ID
		if err := rows.Scan(&item.ID, &item.ProductID, &item.Quantity, &item.PricePerUnit); err != nil {
			return nil, fmt.Errorf("failed to scan order item: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating order items: %w", err)
	}

	order.Items = items
	return order, nil
}



