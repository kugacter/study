package messaging

import (
	"context"
	"database/sql"
	"ecom/products-service/internal/messaging/types"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

// SagaStatus represents the status of a saga
type SagaStatus string

const (
	SagaStatusStarted     SagaStatus = "started"
	SagaStatusInProgress  SagaStatus = "in_progress"
	SagaStatusCompleted   SagaStatus = "completed"
	SagaStatusFailed      SagaStatus = "failed"
	SagaStatusCompensated SagaStatus = "compensated"
)

// SagaStepStatus represents the status of a saga step
type SagaStepStatus string

const (
	SagaStepStatusPending     SagaStepStatus = "pending"
	SagaStepStatusExecuting   SagaStepStatus = "executing"
	SagaStepStatusCompleted   SagaStepStatus = "completed"
	SagaStepStatusFailed      SagaStepStatus = "failed"
	SagaStepStatusCompensated SagaStepStatus = "compensated"
)

// Saga represents a distributed transaction
type Saga struct {
	ID          string
	Name        string
	Status      SagaStatus
	Steps       []*SagaStep
	CurrentStep int
	Payload     map[string]interface{}
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CompletedAt *time.Time
	Error       *string
}

// SagaStep represents a step in a saga
type SagaStep struct {
	ID                string
	SagaID            string
	Name              string
	Status            SagaStepStatus
	Order             int
	Action            string // Topic to publish for action
	ActionPayload     []byte
	Compensation      string // Topic to publish for compensation
	CompensatePayload []byte
	MaxRetries        int
	Attempts          int
	CreatedAt         time.Time
	UpdatedAt         time.Time
	CompletedAt       *time.Time
	Error             *string
}

// SagaDefinition defines a saga workflow
type SagaDefinition struct {
	Name  string
	Steps []SagaStepDefinition
}

// SagaStepDefinition defines a step in a saga
type SagaStepDefinition struct {
	Name         string
	Action       string
	Compensation string
	MaxRetries   int
}

// SagaStore handles persistence of saga state
type SagaStore interface {
	// CreateSaga creates a new saga
	CreateSaga(ctx context.Context, saga *Saga) error

	// GetSaga retrieves a saga by ID
	GetSaga(ctx context.Context, id string) (*Saga, error)

	// UpdateSagaStatus updates the saga status
	UpdateSagaStatus(ctx context.Context, id string, status SagaStatus) error

	// CreateStep creates a new saga step
	CreateStep(ctx context.Context, step *SagaStep) error

	// GetSteps retrieves all steps for a saga
	GetSteps(ctx context.Context, sagaID string) ([]*SagaStep, error)

	// UpdateStepStatus updates a step status
	UpdateStepStatus(ctx context.Context, id string, status SagaStepStatus) error

	// IncrementStepAttempts increments the step attempt counter
	IncrementStepAttempts(ctx context.Context, id string) error

	// GetPendingSagas retrieves sagas that need processing
	GetPendingSagas(ctx context.Context, limit int) ([]*Saga, error)
}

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
			error TEXT,
			INDEX idx_status (status),
			INDEX idx_created (created_at)
		)`,
		`CREATE TABLE IF NOT EXISTS saga_steps (
			id VARCHAR(255) PRIMARY KEY,
			saga_id VARCHAR(255) NOT NULL REFERENCES sagas(id) ON DELETE CASCADE,
			name VARCHAR(255) NOT NULL,
			status VARCHAR(50) NOT NULL,
			step_order INT NOT NULL,
			action VARCHAR(255) NOT NULL,
			action_payload BYTEA,
			compensation VARCHAR(255),
			compensate_payload BYTEA,
			max_retries INT NOT NULL DEFAULT 3,
			attempts INT NOT NULL DEFAULT 0,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
			completed_at TIMESTAMP,
			error TEXT,
			INDEX idx_saga_id (saga_id),
			INDEX idx_status (status)
		)`,
	}

	for _, query := range queries {
		if _, err := s.db.Exec(query); err != nil {
			return err
		}
	}

	return nil
}

func (s *PostgresSagaStore) CreateSaga(ctx context.Context, saga *Saga) error {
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

func (s *PostgresSagaStore) GetSaga(ctx context.Context, id string) (*Saga, error) {
	query := `
		SELECT id, name, status, current_step, payload, created_at, updated_at, completed_at, error
		FROM sagas
		WHERE id = $1
	`

	saga := &Saga{}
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

func (s *PostgresSagaStore) UpdateSagaStatus(ctx context.Context, id string, status SagaStatus) error {
	var completedAt *time.Time
	if status == SagaStatusCompleted || status == SagaStatusFailed || status == SagaStatusCompensated {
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

func (s *PostgresSagaStore) CreateStep(ctx context.Context, step *SagaStep) error {
	query := `
		INSERT INTO saga_steps (id, saga_id, name, status, step_order, action, action_payload,
			compensation, compensate_payload, max_retries, attempts, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`

	_, err := s.db.ExecContext(ctx, query,
		step.ID,
		step.SagaID,
		step.Name,
		step.Status,
		step.Order,
		step.Action,
		step.ActionPayload,
		step.Compensation,
		step.CompensatePayload,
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

func (s *PostgresSagaStore) GetSteps(ctx context.Context, sagaID string) ([]*SagaStep, error) {
	query := `
		SELECT id, saga_id, name, status, step_order, action, action_payload,
			compensation, compensate_payload, max_retries, attempts, created_at, updated_at, completed_at, error
		FROM saga_steps
		WHERE saga_id = $1
		ORDER BY step_order ASC
	`

	rows, err := s.db.QueryContext(ctx, query, sagaID)
	if err != nil {
		return nil, fmt.Errorf("failed to query saga steps: %w", err)
	}
	defer rows.Close()

	var steps []*SagaStep
	for rows.Next() {
		step := &SagaStep{}
		var completedAt sql.NullTime
		var errorMsg sql.NullString

		err := rows.Scan(
			&step.ID,
			&step.SagaID,
			&step.Name,
			&step.Status,
			&step.Order,
			&step.Action,
			&step.ActionPayload,
			&step.Compensation,
			&step.CompensatePayload,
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

func (s *PostgresSagaStore) UpdateStepStatus(ctx context.Context, id string, status SagaStepStatus) error {
	var completedAt *time.Time
	if status == SagaStepStatusCompleted || status == SagaStepStatusFailed || status == SagaStepStatusCompensated {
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

func (s *PostgresSagaStore) GetPendingSagas(ctx context.Context, limit int) ([]*Saga, error) {
	query := `
		SELECT id, name, status, current_step, payload, created_at, updated_at, completed_at, error
		FROM sagas
		WHERE status IN ($1, $2)
		ORDER BY created_at ASC
		LIMIT $3
	`

	rows, err := s.db.QueryContext(ctx, query, SagaStatusStarted, SagaStatusInProgress, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query pending sagas: %w", err)
	}
	defer rows.Close()

	var sagas []*Saga
	for rows.Next() {
		saga := &Saga{}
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

// SagaOrchestrator orchestrates saga execution
type SagaOrchestrator struct {
	store  SagaStore
	broker types.MessageBroker
	logger *slog.Logger
}

// NewSagaOrchestrator creates a new saga orchestrator
func NewSagaOrchestrator(store SagaStore, broker types.MessageBroker, logger *slog.Logger) *SagaOrchestrator {
	return &SagaOrchestrator{
		store:  store,
		broker: broker,
		logger: logger,
	}
}

// StartSaga starts a new saga
func (o *SagaOrchestrator) StartSaga(ctx context.Context, definition SagaDefinition, payload map[string]interface{}) (*Saga, error) {
	saga := &Saga{
		ID:          uuid.New().String(),
		Name:        definition.Name,
		Status:      SagaStatusStarted,
		CurrentStep: 0,
		Payload:     payload,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Create saga
	if err := o.store.CreateSaga(ctx, saga); err != nil {
		return nil, fmt.Errorf("failed to create saga: %w", err)
	}

	// Create steps
	for i, stepDef := range definition.Steps {
		actionPayload, _ := json.Marshal(payload)

		step := &SagaStep{
			ID:            uuid.New().String(),
			SagaID:        saga.ID,
			Name:          stepDef.Name,
			Status:        SagaStepStatusPending,
			Order:         i,
			Action:        stepDef.Action,
			ActionPayload: actionPayload,
			Compensation:  stepDef.Compensation,
			MaxRetries:    stepDef.MaxRetries,
			Attempts:      0,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}

		if err := o.store.CreateStep(ctx, step); err != nil {
			return nil, fmt.Errorf("failed to create saga step: %w", err)
		}

		saga.Steps = append(saga.Steps, step)
	}

	// Execute first step
	if err := o.executeNextStep(ctx, saga); err != nil {
		o.logger.Error("Failed to execute first step", "saga_id", saga.ID, "error", err)
		return saga, err
	}

	return saga, nil
}

// ExecuteNextStep executes the next step in the saga
func (o *SagaOrchestrator) executeNextStep(ctx context.Context, saga *Saga) error {
	if saga.CurrentStep >= len(saga.Steps) {
		// All steps completed
		if err := o.store.UpdateSagaStatus(ctx, saga.ID, SagaStatusCompleted); err != nil {
			return err
		}
		o.logger.Info("Saga completed", "saga_id", saga.ID)
		return nil
	}

	step := saga.Steps[saga.CurrentStep]

	// Update step status to executing
	if err := o.store.UpdateStepStatus(ctx, step.ID, SagaStepStatusExecuting); err != nil {
		return err
	}

	// Publish action message
	if err := o.broker.Publish(ctx, step.Action, step.ActionPayload); err != nil {
		o.logger.Error("Failed to publish action", "step_id", step.ID, "error", err)

		// Increment attempts
		if err := o.store.IncrementStepAttempts(ctx, step.ID); err != nil {
			return err
		}

		// Check if max retries reached
		if step.Attempts+1 >= step.MaxRetries {
			// Start compensation
			return o.compensate(ctx, saga)
		}

		return err
	}

	o.logger.Info("Executed saga step", "saga_id", saga.ID, "step", step.Name)
	return nil
}

// CompleteStep marks a step as completed and moves to the next step
func (o *SagaOrchestrator) CompleteStep(ctx context.Context, sagaID string, stepOrder int) error {
	saga, err := o.store.GetSaga(ctx, sagaID)
	if err != nil {
		return err
	}

	if stepOrder != saga.CurrentStep {
		return fmt.Errorf("step order mismatch: expected %d, got %d", saga.CurrentStep, stepOrder)
	}

	step := saga.Steps[stepOrder]

	// Mark step as completed
	if err := o.store.UpdateStepStatus(ctx, step.ID, SagaStepStatusCompleted); err != nil {
		return err
	}

	// Move to next step
	saga.CurrentStep++

	// Execute next step
	return o.executeNextStep(ctx, saga)
}

// Compensate executes compensation for all completed steps
func (o *SagaOrchestrator) compensate(ctx context.Context, saga *Saga) error {
	o.logger.Warn("Starting saga compensation", "saga_id", saga.ID)

	// Mark saga as failed
	if err := o.store.UpdateSagaStatus(ctx, saga.ID, SagaStatusFailed); err != nil {
		return err
	}

	// Compensate in reverse order
	for i := saga.CurrentStep - 1; i >= 0; i-- {
		step := saga.Steps[i]

		if step.Status != SagaStepStatusCompleted {
			continue
		}

		if step.Compensation == "" {
			o.logger.Warn("No compensation defined for step", "step", step.Name)
			continue
		}

		// Publish compensation message
		if err := o.broker.Publish(ctx, step.Compensation, step.CompensatePayload); err != nil {
			o.logger.Error("Failed to publish compensation", "step_id", step.ID, "error", err)
			continue
		}

		// Mark step as compensated
		if err := o.store.UpdateStepStatus(ctx, step.ID, SagaStepStatusCompensated); err != nil {
			o.logger.Error("Failed to update step status", "step_id", step.ID, "error", err)
		}

		o.logger.Info("Compensated step", "saga_id", saga.ID, "step", step.Name)
	}

	// Mark saga as compensated
	if err := o.store.UpdateSagaStatus(ctx, saga.ID, SagaStatusCompensated); err != nil {
		return err
	}

	return nil
}
