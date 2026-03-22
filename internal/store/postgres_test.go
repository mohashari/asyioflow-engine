package store_test

import (
	"context"
	"os"
	"testing"

	"github.com/mohashari/asyioflow-engine/internal/domain"
	"github.com/mohashari/asyioflow-engine/internal/store"
	"github.com/mohashari/asyioflow-engine/tests/testutil"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func setupDB(t *testing.T) *sqlx.DB {
	t.Helper()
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
	return db
}

func TestPostgresStore_SaveAndGetJob(t *testing.T) {
	db := setupDB(t)
	s := store.NewPostgresStore(db)
	ctx := context.Background()

	job, _ := domain.NewJob("send-email", map[string]any{"to": "a@b.com"})
	if err := s.SaveJob(ctx, job); err != nil {
		t.Fatalf("save error: %v", err)
	}

	got, err := s.GetJob(ctx, job.ID)
	if err != nil {
		t.Fatalf("get error: %v", err)
	}
	if got.ID != job.ID {
		t.Errorf("expected ID %s, got %s", job.ID, got.ID)
	}
	if got.Type != "send-email" {
		t.Errorf("expected type 'send-email', got %s", got.Type)
	}
}

func TestPostgresStore_UpdateJob_ChangesStatus(t *testing.T) {
	db := setupDB(t)
	s := store.NewPostgresStore(db)
	ctx := context.Background()

	job, _ := domain.NewJob("process", nil)
	s.SaveJob(ctx, job)
	job.Status = domain.StatusRunning

	if err := s.UpdateJob(ctx, job); err != nil {
		t.Fatalf("update error: %v", err)
	}

	got, _ := s.GetJob(ctx, job.ID)
	if got.Status != domain.StatusRunning {
		t.Errorf("expected status Running, got %v", got.Status)
	}
}

func TestPostgresStore_ListJobsByStatus(t *testing.T) {
	db := setupDB(t)
	s := store.NewPostgresStore(db)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		job, _ := domain.NewJob("worker", nil)
		job.Status = domain.StatusFailed
		s.SaveJob(ctx, job)
	}

	jobs, err := s.ListJobs(ctx, store.ListJobsFilter{Status: domain.StatusFailed})
	if err != nil {
		t.Fatalf("list error: %v", err)
	}
	if len(jobs) != 3 {
		t.Errorf("expected 3 failed jobs, got %d", len(jobs))
	}
}

func TestPostgresStore_GetJob_ReturnsErrNotFound(t *testing.T) {
	db := setupDB(t)
	s := store.NewPostgresStore(db)
	ctx := context.Background()

	_, err := s.GetJob(ctx, "nonexistent-id")
	if err != store.ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}
