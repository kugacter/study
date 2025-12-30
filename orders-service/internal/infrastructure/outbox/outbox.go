package outbox

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"ecom/orders-service/internal/messaging/types"
)

// PostgresOutboxStore implements OutboxStore for PostgreSQL
type PostgresOutboxStore struct {
	db        *sql.DB
	tableName string
	logger    *slog.Logger
}

// NewPostgresOutboxStore creates a new PostgreSQL outbox store
func NewPostgresOutboxStore(db *sql.DB, tableName string, logger *slog.Logger) (*PostgresOutboxStore, error) {
	store := &PostgresOutboxStore{
		db:        db,
		tableName: tableName,
		logger:    logger,
	}

	// Create table if not exists
	if err := store.createTable(); err != nil {
		return nil, fmt.Errorf("failed to create outbox table: %w", err)
	}

	return store, nil
}

func (s *PostgresOutboxStore) createTable() error {
	query := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id VARCHAR(255) PRIMARY KEY,
			topic VARCHAR(255) NOT NULL,
			payload BYTEA NOT NULL,
			headers JSONB,
			status VARCHAR(50) NOT NULL DEFAULT 'pending',
			attempts INT NOT NULL DEFAULT 0,
			max_retries INT NOT NULL DEFAULT 5,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
			published_at TIMESTAMP,
			error TEXT
		)
	`, s.tableName)

	_, err := s.db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}

	//create idx_status_created
	query = fmt.Sprintf(`
		CREATE INDEX IF NOT EXISTS idx_status_created ON %s (status, created_at)
	`, s.tableName)
	_, err = s.db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to create index: %w", err)
	}
	return err
}

func (s *PostgresOutboxStore) Save(ctx context.Context, msg *types.OutboxMessage) error {
	headersJSON, err := json.Marshal(msg.Headers)
	if err != nil {
		return fmt.Errorf("failed to marshal headers: %w", err)
	}

	query := fmt.Sprintf(`
		INSERT INTO %s (id, topic, payload, headers, status, attempts, max_retries, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, s.tableName)

	_, err = s.db.ExecContext(ctx, query,
		msg.ID,
		msg.Topic,
		msg.Payload,
		headersJSON,
		msg.Status,
		msg.Attempts,
		msg.MaxRetries,
		msg.CreatedAt,
		msg.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to save outbox message: %w", err)
	}

	s.logger.Debug("Saved message to outbox", "id", msg.ID, "topic", msg.Topic)
	return nil
}

func (s *PostgresOutboxStore) GetPending(ctx context.Context, batchSize int) ([]*types.OutboxMessage, error) {
	query := fmt.Sprintf(`
		SELECT id, topic, payload, headers, status, attempts, max_retries, created_at, updated_at, published_at, error
		FROM %s
		WHERE status = $1 AND attempts < max_retries
		ORDER BY created_at ASC
		LIMIT $2
		FOR UPDATE SKIP LOCKED
	`, s.tableName)

	rows, err := s.db.QueryContext(ctx, query, types.OutboxStatusPending, batchSize)
	if err != nil {
		return nil, fmt.Errorf("failed to query pending messages: %w", err)
	}
	defer rows.Close()

	var messages []*types.OutboxMessage
	for rows.Next() {
		msg := &types.OutboxMessage{}
		var headersJSON []byte
		var publishedAt sql.NullTime
		var errorMsg sql.NullString

		err := rows.Scan(
			&msg.ID,
			&msg.Topic,
			&msg.Payload,
			&headersJSON,
			&msg.Status,
			&msg.Attempts,
			&msg.MaxRetries,
			&msg.CreatedAt,
			&msg.UpdatedAt,
			&publishedAt,
			&errorMsg,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan message: %w", err)
		}

		if len(headersJSON) > 0 {
			if err := json.Unmarshal(headersJSON, &msg.Headers); err != nil {
				s.logger.Warn("Failed to unmarshal headers", "id", msg.ID, "error", err)
			}
		}

		if publishedAt.Valid {
			msg.PublishedAt = &publishedAt.Time
		}
		if errorMsg.Valid {
			msg.Error = &errorMsg.String
		}

		messages = append(messages, msg)
	}

	return messages, rows.Err()
}

func (s *PostgresOutboxStore) MarkPublished(ctx context.Context, id string) error {
	query := fmt.Sprintf(`
		UPDATE %s
		SET status = $1, published_at = $2, updated_at = $3
		WHERE id = $4
	`, s.tableName)

	_, err := s.db.ExecContext(ctx, query, types.OutboxStatusPublished, time.Now(), time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to mark message as published: %w", err)
	}

	return nil
}

func (s *PostgresOutboxStore) MarkFailed(ctx context.Context, id string, err error) error {
	errMsg := err.Error()
	query := fmt.Sprintf(`
		UPDATE %s
		SET status = $1, error = $2, updated_at = $3
		WHERE id = $4
	`, s.tableName)

	_, execErr := s.db.ExecContext(ctx, query, types.OutboxStatusFailed, errMsg, time.Now(), id)
	if execErr != nil {
		return fmt.Errorf("failed to mark message as failed: %w", execErr)
	}

	s.logger.Error("Marked message as failed", "id", id, "error", errMsg)
	return nil
}

func (s *PostgresOutboxStore) IncrementAttempts(ctx context.Context, id string) error {
	query := fmt.Sprintf(`
		UPDATE %s
		SET attempts = attempts + 1, updated_at = $1
		WHERE id = $2
	`, s.tableName)

	_, err := s.db.ExecContext(ctx, query, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to increment attempts: %w", err)
	}

	return nil
}

func (s *PostgresOutboxStore) Cleanup(ctx context.Context, retentionPeriod time.Duration) error {
	cutoffTime := time.Now().Add(-retentionPeriod)

	query := fmt.Sprintf(`
		DELETE FROM %s
		WHERE status = $1 AND published_at < $2
	`, s.tableName)

	result, err := s.db.ExecContext(ctx, query, types.OutboxStatusPublished, cutoffTime)
	if err != nil {
		return fmt.Errorf("failed to cleanup old messages: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected > 0 {
		s.logger.Info("Cleaned up old outbox messages", "count", rowsAffected)
	}

	return nil
}
