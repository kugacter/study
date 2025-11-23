package write_repository

import (
	"context"
	"database/sql"
	"ecom/users-service/internal/core/domain"
	"ecom/users-service/internal/core/port"

	"github.com/google/uuid"
	_ "github.com/lib/pq" // PostgreSQL driver
)

type PostgresUserRepository struct {
	db *sql.DB
}

// NewPostgresUserRepository creates a new instance of PostgresUserRepository.
func NewPostgresUserRepository(db *sql.DB) (port.UserRepository, error) {
	return &PostgresUserRepository{db: db}, nil
}

// Save inserts or updates a user in the database.
func (r *PostgresUserRepository) Save(ctx context.Context, user *domain.User) error {
	query := `
		INSERT INTO users (id, username, email, password_hash, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO UPDATE
		SET username = $2, email = $3, password_hash = $4, updated_at = $6;
	`
	_, err := r.db.ExecContext(ctx, query, user.ID, user.Username, user.Email, user.PasswordHash, user.CreatedAt, user.UpdatedAt)
	return err
}

// FindByID retrieves a user by their ID.
func (r *PostgresUserRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	user := &domain.User{}
	query := "SELECT id, username, email, password_hash, created_at, updated_at FROM users WHERE id = $1"
	err := r.db.QueryRowContext(ctx, query, id).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Or a custom domain error e.g., ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

// FindByEmail retrieves a user by their email.
func (r *PostgresUserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	user := &domain.User{}
	query := "SELECT id, username, email, password_hash, created_at, updated_at FROM users WHERE email = $1"
	err := r.db.QueryRowContext(ctx, query, email).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Or a custom domain error e.g., ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}
