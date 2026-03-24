package engine

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/mohashari/asyioflow-engine/internal/domain"
	"github.com/mohashari/asyioflow-engine/internal/queue"
	"github.com/mohashari/asyioflow-engine/internal/store"
	"github.com/redis/go-redis/v9"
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
	rdb   *redis.Client // for SSE pub/sub; nil = disabled
}

func New(q queue.Queue, s store.Store, rdb *redis.Client) *Engine {
	return &Engine{queue: q, store: s, rdb: rdb}
}

func (e *Engine) publishJob(ctx context.Context, job *domain.Job) {
	if e.rdb == nil {
		return
	}
	data, err := json.Marshal(job)
	if err != nil {
		return
	}
	e.rdb.Publish(ctx, "job:updates", data)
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
	e.publishJob(ctx, job)
	return job, nil
}

func (e *Engine) GetJob(ctx context.Context, id string) (*domain.Job, error) {
	job, err := e.store.GetJob(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return nil, ErrJobNotFound
	}
	return job, err
}

func (e *Engine) FailJob(ctx context.Context, id string, errMsg string) error {
	job, err := e.store.GetJob(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return ErrJobNotFound
	}
	if err != nil {
		return err
	}

	job.RecordAttempt()
	job.Error = errMsg

	if job.CanRetry() {
		// Transition through Failed → Queued for retry
		job.Status = domain.StatusRunning // set to a state that allows Failed transition
		if err := job.TransitionTo(domain.StatusFailed); err != nil {
			return err
		}
		if err := e.store.UpdateJob(ctx, job); err != nil {
			return err
		}
		e.publishJob(ctx, job)
		// Re-queue: transition to Queued
		if err := job.TransitionTo(domain.StatusQueued); err != nil {
			return err
		}
		if err := e.queue.Push(ctx, job); err != nil {
			return err
		}
		if err := e.store.UpdateJob(ctx, job); err != nil {
			return err
		}
		e.publishJob(ctx, job)
		return nil
	}

	// Exhausted retries — move to Dead
	job.Status = domain.StatusFailed
	if err := job.TransitionTo(domain.StatusDead); err != nil {
		job.Status = domain.StatusDead
		job.UpdatedAt = time.Now().UTC()
	}
	if err := e.store.UpdateJob(ctx, job); err != nil {
		return err
	}
	e.publishJob(ctx, job)
	return nil
}

func (e *Engine) ListJobs(ctx context.Context, filter store.ListJobsFilter) ([]*domain.Job, error) {
	return e.store.ListJobs(ctx, filter)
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
	if err := e.store.UpdateJob(ctx, job); err != nil {
		return err
	}
	e.publishJob(ctx, job)
	return nil
}
