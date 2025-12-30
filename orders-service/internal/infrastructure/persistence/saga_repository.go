package persistence

import (
	"context"
	"database/sql"
	"ecom/orders-service/internal/core/domain"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"
)

// PostgresSagaStore implements SagaStore for PostgreSQL
type PostgresSagaStore struct {
	db     *sql.DB
	logger *slog.Logger
}

// NewPostgresSagaStore creates a new PostgreSQL saga store
func NewPostgresSagaStore(db *sql.DB, logger *slog.Logger) (*PostgresSagaStore, error) {
	store := &PostgresSagaStore{
		db:     db,
		logger: logger,
	}

	if err := store.createTables(); err != nil {
		return nil, fmt.Errorf("failed to create saga tables: %w", err)
	}

	return store, nil
}

func (s *PostgresSagaStore) createTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS sagas (
			id VARCHAR(255) PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			status VARCHAR(50) NOT NULL,
			current_step INT NOT NULL DEFAULT 0,
			payload JSONB,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
			completed_at TIMESTAMP,
			error TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS saga_steps (
			id VARCHAR(255) PRIMARY KEY,
			saga_id VARCHAR(255) NOT NULL REFERENCES sagas(id) ON DELETE CASCADE,
			name VARCHAR(255) NOT NULL,
			status VARCHAR(50) NOT NULL,
			step_order INT NOT NULL,
			action VARCHAR(255) NOT NULL,
			success_topic VARCHAR(255),
			failure_topic VARCHAR(255),
			action_payload BYTEA,
			compensation VARCHAR(255),
			compensate_payload BYTEA,
			is_fire_and_forget BOOLEAN NOT NULL DEFAULT FALSE,
			max_retries INT NOT NULL DEFAULT 3,
			attempts INT NOT NULL DEFAULT 0,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
			completed_at TIMESTAMP,
			error TEXT
		)`,
	}

	for _, q := range queries {
		if _, err := s.db.Exec(q); err != nil {
			return fmt.Errorf("failed to create table: %w", err)
		}
	}

	//create idx_saga_id, idx_status, idx_created
	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_saga_steps_saga_id ON saga_steps (saga_id)`,
		`CREATE INDEX IF NOT EXISTS idx_saga_steps_status ON saga_steps (status)`,
		`CREATE INDEX IF NOT EXISTS idx_sagas_created ON sagas (created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_sagas_status ON sagas (status)`,
	}

	for _, q := range indexes {
		if _, err := s.db.Exec(q); err != nil {
			return fmt.Errorf("failed to create index: %w", err)
		}
	}

	return nil
}

func (s *PostgresSagaStore) CreateSaga(ctx context.Context, saga *domain.Saga) error {
	payloadJSON, err := json.Marshal(saga.Payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	query := `
		INSERT INTO sagas (id, name, status, current_step, payload, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err = s.db.ExecContext(ctx, query,
		saga.ID,
		saga.Name,
		saga.Status,
		saga.CurrentStep,
		payloadJSON,
		saga.CreatedAt,
		saga.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create saga: %w", err)
	}

	s.logger.Info("Created saga", "id", saga.ID, "name", saga.Name)
	return nil
}

func (s *PostgresSagaStore) GetSaga(ctx context.Context, id string) (*domain.Saga, error) {
	query := `
		SELECT id, name, status, current_step, payload, created_at, updated_at, completed_at, error
		FROM sagas
		WHERE id = $1
	`

	saga := &domain.Saga{}
	var payloadJSON []byte
	var completedAt sql.NullTime
	var errorMsg sql.NullString

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&saga.ID,
		&saga.Name,
		&saga.Status,
		&saga.CurrentStep,
		&payloadJSON,
		&saga.CreatedAt,
		&saga.UpdatedAt,
		&completedAt,
		&errorMsg,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("saga not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get saga: %w", err)
	}

	if len(payloadJSON) > 0 {
		if err := json.Unmarshal(payloadJSON, &saga.Payload); err != nil {
			return nil, fmt.Errorf("failed to unmarshal payload: %w", err)
		}
	}

	if completedAt.Valid {
		saga.CompletedAt = &completedAt.Time
	}
	if errorMsg.Valid {
		saga.Error = &errorMsg.String
	}

	// Load steps
	steps, err := s.GetSteps(ctx, id)
	if err != nil {
		return nil, err
	}
	saga.Steps = steps

	return saga, nil
}

func (s *PostgresSagaStore) UpdateSagaStatus(ctx context.Context, id string, status domain.SagaStatus) error {
	var completedAt *time.Time
	if status == domain.SagaStatusCompleted || status == domain.SagaStatusFailed || status == domain.SagaStatusCompensated {
		now := time.Now()
		completedAt = &now
	}

	query := `
		UPDATE sagas
		SET status = $1, updated_at = $2, completed_at = $3
		WHERE id = $4
	`

	_, err := s.db.ExecContext(ctx, query, status, time.Now(), completedAt, id)
	if err != nil {
		return fmt.Errorf("failed to update saga status: %w", err)
	}

	s.logger.Info("Updated saga status", "id", id, "status", status)
	return nil
}

func (s *PostgresSagaStore) CreateStep(ctx context.Context, step *domain.SagaStep) error {
	query := `
		INSERT INTO saga_steps (id, saga_id, name, status, step_order, action, success_topic, failure_topic, action_payload,
			compensation, compensate_payload, is_fire_and_forget, max_retries, attempts, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
	`

	_, err := s.db.ExecContext(ctx, query,
		step.ID,
		step.SagaID,
		step.Name,
		step.Status,
		step.Order,
		step.Action,
		step.SuccessTopic,
		step.FailureTopic,
		step.ActionPayload,
		step.Compensation,
		step.CompensatePayload,
		step.IsFireAndForget,
		step.MaxRetries,
		step.Attempts,
		step.CreatedAt,
		step.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create saga step: %w", err)
	}

	return nil
}

func (s *PostgresSagaStore) GetSteps(ctx context.Context, sagaID string) ([]*domain.SagaStep, error) {
	query := `
		SELECT id, saga_id, name, status, step_order, action, success_topic, failure_topic, action_payload,
			compensation, compensate_payload, is_fire_and_forget, max_retries, attempts, created_at, updated_at, completed_at, error
		FROM saga_steps
		WHERE saga_id = $1
		ORDER BY step_order ASC
	`

	rows, err := s.db.QueryContext(ctx, query, sagaID)
	if err != nil {
		return nil, fmt.Errorf("failed to query saga steps: %w", err)
	}
	defer rows.Close()

	var steps []*domain.SagaStep
	for rows.Next() {
		step := &domain.SagaStep{}
		var completedAt sql.NullTime
		var errorMsg sql.NullString

		err := rows.Scan(
			&step.ID,
			&step.SagaID,
			&step.Name,
			&step.Status,
			&step.Order,
			&step.Action,
			&step.SuccessTopic,
			&step.FailureTopic,
			&step.ActionPayload,
			&step.Compensation,
			&step.CompensatePayload,
			&step.IsFireAndForget,
			&step.MaxRetries,
			&step.Attempts,
			&step.CreatedAt,
			&step.UpdatedAt,
			&completedAt,
			&errorMsg,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan saga step: %w", err)
		}

		if completedAt.Valid {
			step.CompletedAt = &completedAt.Time
		}
		if errorMsg.Valid {
			step.Error = &errorMsg.String
		}

		steps = append(steps, step)
	}

	return steps, rows.Err()
}

func (s *PostgresSagaStore) UpdateStepStatus(ctx context.Context, id string, status domain.SagaStepStatus) error {
	var completedAt *time.Time
	if status == domain.SagaStepStatusCompleted || status == domain.SagaStepStatusFailed || status == domain.SagaStepStatusCompensated {
		now := time.Now()
		completedAt = &now
	}

	query := `
		UPDATE saga_steps
		SET status = $1, updated_at = $2, completed_at = $3
		WHERE id = $4
	`

	_, err := s.db.ExecContext(ctx, query, status, time.Now(), completedAt, id)
	if err != nil {
		return fmt.Errorf("failed to update step status: %w", err)
	}

	return nil
}

func (s *PostgresSagaStore) IncrementStepAttempts(ctx context.Context, id string) error {
	query := `
		UPDATE saga_steps
		SET attempts = attempts + 1, updated_at = $1
		WHERE id = $2
	`

	_, err := s.db.ExecContext(ctx, query, time.Now(), id)
	return err
}

func (s *PostgresSagaStore) GetPendingSagas(ctx context.Context, limit int) ([]*domain.Saga, error) {
	query := `
		SELECT id, name, status, current_step, payload, created_at, updated_at, completed_at, error
		FROM sagas
		WHERE status IN ($1, $2)
		ORDER BY created_at ASC
		LIMIT $3
	`

	rows, err := s.db.QueryContext(ctx, query, domain.SagaStatusStarted, domain.SagaStatusInProgress, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query pending sagas: %w", err)
	}
	defer rows.Close()

	var sagas []*domain.Saga
	for rows.Next() {
		saga := &domain.Saga{}
		var payloadJSON []byte
		var completedAt sql.NullTime
		var errorMsg sql.NullString

		err := rows.Scan(
			&saga.ID,
			&saga.Name,
			&saga.Status,
			&saga.CurrentStep,
			&payloadJSON,
			&saga.CreatedAt,
			&saga.UpdatedAt,
			&completedAt,
			&errorMsg,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan saga: %w", err)
		}

		if len(payloadJSON) > 0 {
			if err := json.Unmarshal(payloadJSON, &saga.Payload); err != nil {
				s.logger.Warn("Failed to unmarshal saga payload", "id", saga.ID, "error", err)
			}
		}

		if completedAt.Valid {
			saga.CompletedAt = &completedAt.Time
		}
		if errorMsg.Valid {
			saga.Error = &errorMsg.String
		}

		sagas = append(sagas, saga)
	}

	return sagas, rows.Err()
}

func (s *PostgresSagaStore) UpdateSagaCurrentStep(ctx context.Context, id string, step int) error {
	query := `
		UPDATE sagas
		SET current_step = $1, updated_at = $2
		WHERE id = $3
	`
	_, err := s.db.ExecContext(ctx, query, step, time.Now(), id)
	return err
}
