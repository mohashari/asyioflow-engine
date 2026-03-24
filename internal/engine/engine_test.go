package engine_test

import (
	"context"
	"os"
	"testing"

	"github.com/mohashari/asyioflow-engine/internal/domain"
	"github.com/mohashari/asyioflow-engine/internal/engine"
	"github.com/mohashari/asyioflow-engine/internal/queue"
	"github.com/mohashari/asyioflow-engine/internal/store"
	"github.com/mohashari/asyioflow-engine/tests/testutil"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func newEngine(t *testing.T) *engine.Engine {
	t.Helper()
	rc := testutil.StartRedis(t)
	pg := testutil.StartPostgres(t)
	db, err := sqlx.Connect("postgres", pg.DSN)
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	migrations, err := os.ReadFile("../../migrations/001_create_jobs.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	db.MustExec(string(migrations))
	t.Cleanup(func() { db.Close() })

	q := queue.NewRedisQueue(rc.Addr)
	s := store.NewPostgresStore(db)
	return engine.New(q, s, nil)
}

func TestEngine_SubmitJob_PersistsAndQueues(t *testing.T) {
	e := newEngine(t)
	ctx := context.Background()

	job, err := e.SubmitJob(ctx, "send-email", map[string]any{"to": "a@b.com"}, engine.JobOptions{})
	if err != nil {
		t.Fatalf("submit error: %v", err)
	}
	if job.ID == "" {
		t.Error("expected non-empty job ID")
	}

	got, err := e.GetJob(ctx, job.ID)
	if err != nil {
		t.Fatalf("get error: %v", err)
	}
	if got.Status != domain.StatusQueued {
		t.Errorf("expected status Queued, got %v", got.Status)
	}
}

func TestEngine_CancelJob_SetsStatusDead(t *testing.T) {
	e := newEngine(t)
	ctx := context.Background()

	job, _ := e.SubmitJob(ctx, "process", nil, engine.JobOptions{})
	if err := e.CancelJob(ctx, job.ID); err != nil {
		t.Fatalf("cancel error: %v", err)
	}

	got, _ := e.GetJob(ctx, job.ID)
	if got.Status != domain.StatusDead {
		t.Errorf("expected cancelled status Dead, got %v", got.Status)
	}
}

func TestEngine_GetJob_ReturnsNotFoundForMissing(t *testing.T) {
	e := newEngine(t)
	ctx := context.Background()

	_, err := e.GetJob(ctx, "nonexistent")
	if err != engine.ErrJobNotFound {
		t.Errorf("expected ErrJobNotFound, got %v", err)
	}
}

func TestEngine_FailJob_RequeuesWhenAttemptsRemain(t *testing.T) {
	e := newEngine(t)
	ctx := context.Background()

	job, _ := e.SubmitJob(ctx, "flaky", nil, engine.JobOptions{MaxRetries: 3})

	if err := e.FailJob(ctx, job.ID, "connection timeout"); err != nil {
		t.Fatalf("fail error: %v", err)
	}

	got, _ := e.GetJob(ctx, job.ID)
	if got.Status != domain.StatusQueued {
		t.Errorf("expected re-queued after failure, got %v", got.Status)
	}
	if got.Attempts != 1 {
		t.Errorf("expected attempts=1, got %d", got.Attempts)
	}
}

func TestEngine_FailJob_MovesToDeadWhenExhausted(t *testing.T) {
	e := newEngine(t)
	ctx := context.Background()

	// MaxRetries=1 means only 1 attempt allowed; second failure exhausts it
	job, _ := e.SubmitJob(ctx, "fragile", nil, engine.JobOptions{MaxRetries: 1})
	e.FailJob(ctx, job.ID, "first failure")  // attempt 1, will re-queue
	e.FailJob(ctx, job.ID, "second failure") // attempt 2 = exhausted

	got, _ := e.GetJob(ctx, job.ID)
	if got.Status != domain.StatusDead {
		t.Errorf("expected Dead after max retries, got %v", got.Status)
	}
}
