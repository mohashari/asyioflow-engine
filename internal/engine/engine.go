package engine

import (
	"context"
	"errors"
	"time"

	"github.com/asyioflow/engine/internal/domain"
	"github.com/asyioflow/engine/internal/queue"
	"github.com/asyioflow/engine/internal/store"
)

var ErrJobNotFound = errors.New("job not found")

type JobOptions struct {
	Priority   domain.Priority
	MaxRetries int
	DelayMs    int64
}

type Engine struct {
	queue queue.Queue
	store store.Store
}

func New(q queue.Queue, s store.Store) *Engine {
	return &Engine{queue: q, store: s}
}

func (e *Engine) SubmitJob(ctx context.Context, jobType string, payload map[string]any, opts JobOptions) (*domain.Job, error) {
	job, err := domain.NewJob(jobType, payload)
	if err != nil {
		return nil, err
	}
	if opts.Priority != 0 {
		job.Priority = opts.Priority
	}
	if opts.MaxRetries > 0 {
		job.MaxRetries = opts.MaxRetries
	}

	if err := e.store.SaveJob(ctx, job); err != nil {
		return nil, err
	}
	if err := job.TransitionTo(domain.StatusQueued); err != nil {
		return nil, err
	}
	if err := e.queue.Push(ctx, job); err != nil {
		return nil, err
	}
	if err := e.store.UpdateJob(ctx, job); err != nil {
		return nil, err
	}
	return job, nil
}

func (e *Engine) GetJob(ctx context.Context, id string) (*domain.Job, error) {
	job, err := e.store.GetJob(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return nil, ErrJobNotFound
	}
	return job, err
}

func (e *Engine) CancelJob(ctx context.Context, id string) error {
	job, err := e.store.GetJob(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return ErrJobNotFound
	}
	if err != nil {
		return err
	}
	// Force to Dead regardless of current status — idempotent cancel
	job.Status = domain.StatusFailed
	if transErr := job.TransitionTo(domain.StatusDead); transErr != nil {
		// Already in terminal state — set directly
		job.Status = domain.StatusDead
		job.UpdatedAt = time.Now().UTC()
	}
	return e.store.UpdateJob(ctx, job)
}
