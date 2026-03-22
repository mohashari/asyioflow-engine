package queue

import (
	"context"

	"github.com/mohashari/asyioflow-engine/internal/domain"
)

type Queue interface {
	Push(ctx context.Context, job *domain.Job) error
	Pop(ctx context.Context, jobType string) (*domain.Job, error)
	Length(ctx context.Context, jobType string) (int64, error)
}
