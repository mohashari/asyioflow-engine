package store

import (
	"context"
	"errors"

	"github.com/mohashari/asyioflow-engine/internal/domain"
)

var ErrNotFound = errors.New("not found")

type ListJobsFilter struct {
	Status  domain.JobStatus
	JobType string
	Limit   int
	Offset  int
}

type Store interface {
	SaveJob(ctx context.Context, job *domain.Job) error
	GetJob(ctx context.Context, id string) (*domain.Job, error)
	UpdateJob(ctx context.Context, job *domain.Job) error
	ListJobs(ctx context.Context, filter ListJobsFilter) ([]*domain.Job, error)
}
