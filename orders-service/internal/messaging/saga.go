package messaging

import (
	"context"
	"ecom/orders-service/internal/core/domain"
	"ecom/orders-service/internal/core/port"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

// SagaOrchestrator orchestrates saga execution
type SagaOrchestrator struct {
	store  port.SagaStore
	broker MessageBroker
	logger *slog.Logger
}

// NewSagaOrchestrator creates a new saga orchestrator
func NewSagaOrchestrator(store port.SagaStore, broker MessageBroker, logger *slog.Logger) *SagaOrchestrator {
	return &SagaOrchestrator{
		store:  store,
		broker: broker,
		logger: logger,
	}
}

// StartSaga starts a new saga
func (o *SagaOrchestrator) StartSaga(ctx context.Context, definition domain.SagaDefinition, payload map[string]interface{}) (*domain.Saga, error) {
	saga := &domain.Saga{
		ID:          payload["order_id"].(string), // Use order_id as saga_id
		Name:        definition.Name,
		Status:      domain.SagaStatusStarted,
		CurrentStep: 0,
		Payload:     payload,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := o.store.CreateSaga(ctx, saga); err != nil {
		return nil, fmt.Errorf("failed to create saga: %w", err)
	}

	for i, stepDef := range definition.Steps {
		actionPayload, _ := json.Marshal(payload)
		step := &domain.SagaStep{
			ID:              uuid.New().String(),
			SagaID:          saga.ID,
			Name:            stepDef.Name,
			Status:          domain.SagaStepStatusPending,
			Order:           i,
			Action:          stepDef.Action,
			SuccessTopic:    stepDef.SuccessTopic,
			FailureTopic:    stepDef.FailureTopic,
			ActionPayload:   actionPayload,
			Compensation:    stepDef.Compensation,
			IsFireAndForget: stepDef.IsFireAndForget,
			MaxRetries:      stepDef.MaxRetries,
			Attempts:        0,
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}
		if err := o.store.CreateStep(ctx, step); err != nil {
			return nil, fmt.Errorf("failed to create saga step: %w", err)
		}
		saga.Steps = append(saga.Steps, step)
	}

	return saga, o.executeNextStep(ctx, saga)
}

// HandleReply processes a reply message for a saga.
func (o *SagaOrchestrator) HandleReply(ctx context.Context, sagaID, replyTopic string, payload []byte) error {
	o.logger.Info("Handling saga reply", "saga_id", sagaID, "topic", replyTopic)
	saga, err := o.store.GetSaga(ctx, sagaID)
	if err != nil {
		return fmt.Errorf("failed to get saga for reply: %w", err)
	}

	if saga.Status != domain.SagaStatusStarted && saga.Status != domain.SagaStatusInProgress {
		o.logger.Warn("Saga is not in a state to handle replies", "saga_id", sagaID, "status", saga.Status)
		return nil // Already completed, failed, or compensated
	}

	if saga.CurrentStep >= len(saga.Steps) {
		o.logger.Error("Invalid state: saga has no more steps to process", "saga_id", sagaID)
		return nil
	}

	step := saga.Steps[saga.CurrentStep]

	switch replyTopic {
	case step.SuccessTopic:
		o.logger.Info("Saga step succeeded, proceeding to next step", "saga_id", sagaID, "step", step.Name)
		if err := o.store.UpdateStepStatus(ctx, step.ID, domain.SagaStepStatusCompleted); err != nil {
			return err
		}
		// must update saga current step in db
		saga.CurrentStep++
		if err := o.store.UpdateSagaCurrentStep(ctx, saga.ID, saga.CurrentStep); err != nil {
			return fmt.Errorf("failed to update saga current_step: %w", err)
		}

		return o.executeNextStep(ctx, saga)

	case step.FailureTopic, step.Compensation:
		o.logger.Warn("Saga step failed, starting compensation", "saga_id", sagaID, "step", step.Name, "topic", replyTopic)
		if err := o.store.UpdateStepStatus(ctx, step.ID, domain.SagaStepStatusFailed); err != nil {
			return err
		}
		return o.compensate(ctx, saga)

	default:
		o.logger.Warn("Received unexpected reply topic for current step",
			"saga_id", sagaID,
			"step", step.Name,
			"expected_success", step.SuccessTopic,
			"expected_failure", step.FailureTopic,
			"received_topic", replyTopic,
		)
		return nil // Ignore unexpected messages
	}
}

func (o *SagaOrchestrator) executeNextStep(ctx context.Context, saga *domain.Saga) error {
	if saga.CurrentStep >= len(saga.Steps) {
		if err := o.store.UpdateSagaStatus(ctx, saga.ID, domain.SagaStatusCompleted); err != nil {
			return err
		}
		o.logger.Info("Saga completed successfully", "saga_id", saga.ID)
		return nil
	}

	step := saga.Steps[saga.CurrentStep]
	if err := o.store.UpdateStepStatus(ctx, step.ID, domain.SagaStepStatusExecuting); err != nil {
		return err
	}

	if err := o.broker.PublishWithOutbox(ctx, step.Action, step.ActionPayload, nil); err != nil {
		o.logger.Error("Failed to publish action", "step_id", step.ID, "error", err)
		if err := o.store.IncrementStepAttempts(ctx, step.ID); err != nil {
			return err
		}
		if step.Attempts+1 >= step.MaxRetries {
			return o.compensate(ctx, saga)
		}
		return err
	}

	o.logger.Info("Executed saga step", "saga_id", saga.ID, "step", step.Name)

	// If the step is fire-and-forget, we can consider it complete immediately and proceed.
	if step.IsFireAndForget {
		o.logger.Info("Step is fire-and-forget, proceeding to next step", "saga_id", saga.ID, "step", step.Name)
		if err := o.store.UpdateStepStatus(ctx, step.ID, domain.SagaStepStatusCompleted); err != nil {
			return err
		}
		saga.CurrentStep++
		if err := o.store.UpdateSagaCurrentStep(ctx, saga.ID, saga.CurrentStep); err != nil {
			return fmt.Errorf("failed to update saga current_step: %w", err)
		}
		return o.executeNextStep(ctx, saga)
	}

	return nil
}

func (o *SagaOrchestrator) compensate(ctx context.Context, saga *domain.Saga) error {
	o.logger.Warn("Starting saga compensation", "saga_id", saga.ID)
	if err := o.store.UpdateSagaStatus(ctx, saga.ID, domain.SagaStatusFailed); err != nil {
		return err
	}

	for i := saga.CurrentStep; i >= 0; i-- {
		if i >= len(saga.Steps) {
			continue
		}
		step := saga.Steps[i]
		if step.Status != domain.SagaStepStatusCompleted && step.Status != domain.SagaStepStatusExecuting && step.Status != domain.SagaStepStatusFailed {
			continue
		}
		if step.Compensation == "" {
			o.logger.Warn("No compensation defined for step", "step", step.Name)
			continue
		}

		if err := o.broker.Publish(ctx, step.Compensation, step.CompensatePayload); err != nil {
			o.logger.Error("Failed to publish compensation", "step_id", step.ID, "error", err)
			continue
		}
		if err := o.store.UpdateStepStatus(ctx, step.ID, domain.SagaStepStatusCompensated); err != nil {
			o.logger.Error("Failed to update step status to compensated", "step_id", step.ID, "error", err)
		}
		o.logger.Info("Compensated step", "saga_id", saga.ID, "step", step.Name)
	}

	if err := o.store.UpdateSagaStatus(ctx, saga.ID, domain.SagaStatusCompensated); err != nil {
		return err
	}
	return nil
}
