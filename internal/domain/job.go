package domain

import (
	"errors"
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

var validTransitions = map[JobStatus][]JobStatus{
	StatusPending:   {StatusQueued},
	StatusQueued:    {StatusRunning},
	StatusRunning:   {StatusCompleted, StatusFailed},
	StatusFailed:    {StatusQueued, StatusDead},
	StatusCompleted: {},
	StatusDead:      {},
}

type Job struct {
	ID         string
	Type       string
	Payload    map[string]any
	Status     JobStatus
	Priority   Priority
	MaxRetries int
	Attempts   int
	CreatedAt  time.Time
	UpdatedAt  time.Time
	RunAt      *time.Time
	Error      string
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
	return errors.New("invalid status transition: " + string(j.Status) + " -> " + string(next))
}

func (j *Job) CanRetry() bool {
	return j.Attempts < j.MaxRetries
}

func (j *Job) NextRetryDelay() time.Duration {
	base := math.Pow(2, float64(j.Attempts))
	return time.Duration(base) * time.Second
}
