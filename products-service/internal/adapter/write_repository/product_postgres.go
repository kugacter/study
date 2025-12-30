package write_repository

import (
	"context"
	"database/sql"
	"ecom/products-service/internal/core/domain"
	"ecom/products-service/internal/core/port"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

type PostgresProductRepository struct {
	db *sql.DB
}

func NewPostgresProductRepository(db *sql.DB) (port.ProductRepository, error) {
	return &PostgresProductRepository{db: db}, nil
}

func (r *PostgresProductRepository) Save(ctx context.Context, p *domain.Product) error {
	query := `
		INSERT INTO products (id, name, description, price, stock_quantity, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO UPDATE
		SET name = $2, description = $3, price = $4, stock_quantity = $5, updated_at = $7;
	`
	_, err := r.db.ExecContext(ctx, query, p.ID, p.Name, p.Description, p.Price, p.StockQuantity, p.CreatedAt, p.UpdatedAt)
	return err
}

func (r *PostgresProductRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	p := &domain.Product{}
	query := "SELECT id, name, description, price, stock_quantity, created_at, updated_at FROM products WHERE id = $1"
	err := r.db.QueryRowContext(ctx, query, id).Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.StockQuantity, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Not found
		}
		return nil, err
	}
	return p, nil
}

func (r *PostgresProductRepository) FindAll(ctx context.Context) ([]*domain.Product, error) {
	query := "SELECT id, name, description, price, stock_quantity, created_at, updated_at FROM products"
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	products := []*domain.Product{}
	for rows.Next() {
		var p domain.Product
		err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.StockQuantity, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, err
		}
		products = append(products, &p)
	}
	return products, nil
}
