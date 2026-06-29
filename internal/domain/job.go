package domain

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
)

type JobStatus string
type Priority int

const (
	StatusPending   JobStatus = "pending"
	StatusQueued    JobStatus = "queued"
	StatusRunning   JobStatus = "running"
	StatusCompleted JobStatus = "completed"
	StatusFailed    JobStatus = "failed"
	StatusDead      JobStatus = "dead"
)

const (
	PriorityLow    Priority = 1
	PriorityNormal Priority = 5
	PriorityHigh   Priority = 10
)

var ErrInvalidTransition = errors.New("invalid status transition")

var validTransitions = map[JobStatus][]JobStatus{
	StatusPending:   {StatusQueued},
	StatusQueued:    {StatusRunning},
	StatusRunning:   {StatusCompleted, StatusFailed},
	StatusFailed:    {StatusQueued, StatusDead},
	StatusCompleted: {},
	StatusDead:      {},
}

type Job struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Payload    map[string]any `json:"payload,omitempty"`
	Status     JobStatus      `json:"status"`
	Priority   Priority       `json:"priority"`
	MaxRetries int            `json:"max_retries"`
	Attempts   int            `json:"attempts"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	RunAt      *time.Time     `json:"run_at,omitempty"`
	Error      string         `json:"error,omitempty"`
}

func NewJob(jobType string, payload map[string]any) (*Job, error) {
	if jobType == "" {
		return nil, errors.New("job type cannot be empty")
	}
	return &Job{
		ID:         uuid.New().String(),
		Type:       jobType,
		Payload:    payload,
		Status:     StatusPending,
		Priority:   PriorityNormal,
		MaxRetries: 3,
		CreatedAt:  time.Now().UTC(),
		UpdatedAt:  time.Now().UTC(),
	}, nil
}

func (j *Job) TransitionTo(next JobStatus) error {
	allowed := validTransitions[j.Status]
	for _, s := range allowed {
		if s == next {
			j.Status = next
			j.UpdatedAt = time.Now().UTC()
			return nil
		}
	}
	return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, j.Status, next)
}

// RecordAttempt increments the attempt counter and updates UpdatedAt.
// Call this before transitioning to StatusFailed so retry count is accurate.
func (j *Job) RecordAttempt() {
	j.Attempts++
	j.UpdatedAt = time.Now().UTC()
}

func (j *Job) CanRetry() bool {
	return j.Attempts < j.MaxRetries
}

// exponential backoff: 2^attempts seconds (no jitter)
func (j *Job) NextRetryDelay() time.Duration {
	base := math.Pow(2, float64(j.Attempts))
	return time.Duration(base) * time.Second
}
