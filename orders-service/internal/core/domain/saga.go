package domain

import "time"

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
	SuccessTopic      string // Topic to listen for success reply
	FailureTopic      string // Topic to listen for failure reply
	ActionPayload     []byte
	Compensation      string // Topic to publish for compensation
	CompensatePayload []byte
	IsFireAndForget   bool // If true, do not wait for reply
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
	Name            string
	Action          string
	SuccessTopic    string
	FailureTopic    string
	Compensation    string
	IsFireAndForget bool
	MaxRetries      int
}
