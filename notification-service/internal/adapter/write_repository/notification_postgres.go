package write_repository

import (
	"context"
	"database/sql"
	"ecom/notification-service/internal/core/domain"
	"ecom/notification-service/internal/core/port"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

type PostgresNotificationRepository struct {
	db *sql.DB
}

func NewPostgresNotificationRepository(db *sql.DB) (port.NotificationRepository, error) {
	return &PostgresNotificationRepository{db: db}, nil
}

func (r *PostgresNotificationRepository) Save(ctx context.Context, n *domain.Notification) error {
	query := `
		INSERT INTO notifications (id, recipient, channel, subject, body, status, created_at, sent_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (id) DO UPDATE
		SET recipient = $2, channel = $3, subject = $4, body = $5, status = $6, sent_at = $8;
	`
	_, err := r.db.ExecContext(ctx, query, n.ID, n.Recipient, n.Channel, n.Subject, n.Body, n.Status, n.CreatedAt, n.SentAt)
	return err
}

func (r *PostgresNotificationRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Notification, error) {
	n := &domain.Notification{}
	query := "SELECT id, recipient, channel, subject, body, status, created_at, sent_at FROM notifications WHERE id = $1"
	err := r.db.QueryRowContext(ctx, query, id).Scan(&n.ID, &n.Recipient, &n.Channel, &n.Subject, &n.Body, &n.Status, &n.CreatedAt, &n.SentAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return n, nil
}
