package domain_test

import (
	"testing"
	"time"

	"github.com/mohashari/asyioflow-engine/internal/domain"
)

func TestNewJob_SetsDefaultsCorrectly(t *testing.T) {
	job, err := domain.NewJob("send-email", map[string]any{"to": "a@b.com"})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if job.ID == "" {
		t.Error("expected non-empty ID")
	}
	if job.Status != domain.StatusPending {
		t.Errorf("expected status Pending, got %v", job.Status)
	}
	if job.MaxRetries != 3 {
		t.Errorf("expected default MaxRetries=3, got %d", job.MaxRetries)
	}
	if job.Priority != domain.PriorityNormal {
		t.Errorf("expected default priority Normal, got %v", job.Priority)
	}
	if job.CreatedAt.IsZero() {
		t.Error("expected non-zero CreatedAt")
	}
}

func TestNewJob_RejectsEmptyType(t *testing.T) {
	_, err := domain.NewJob("", nil)
	if err == nil {
		t.Error("expected error for empty job type")
	}
}

func TestJob_TransitionTo_ValidTransitions(t *testing.T) {
	tests := []struct {
		from domain.JobStatus
		to   domain.JobStatus
	}{
		{domain.StatusPending, domain.StatusQueued},
		{domain.StatusQueued, domain.StatusRunning},
		{domain.StatusRunning, domain.StatusCompleted},
		{domain.StatusRunning, domain.StatusFailed},
		{domain.StatusFailed, domain.StatusQueued},
		{domain.StatusFailed, domain.StatusDead},
	}

	for _, tt := range tests {
		job, _ := domain.NewJob("test", nil)
		job.Status = tt.from
		if err := job.TransitionTo(tt.to); err != nil {
			t.Errorf("expected valid transition %v->%v, got error: %v", tt.from, tt.to, err)
		}
	}
}

func TestJob_TransitionTo_InvalidTransition(t *testing.T) {
	job, _ := domain.NewJob("test", nil)
	job.Status = domain.StatusCompleted

	if err := job.TransitionTo(domain.StatusRunning); err == nil {
		t.Error("expected error for Completed->Running transition")
	}
}

func TestJob_CanRetry_ReturnsTrueWhenAttemptsUnderMax(t *testing.T) {
	job, _ := domain.NewJob("test", nil)
	job.MaxRetries = 3
	job.Attempts = 2

	if !job.CanRetry() {
		t.Error("expected CanRetry=true when attempts(2) < maxRetries(3)")
	}
}

func TestJob_CanRetry_ReturnsFalseWhenExhausted(t *testing.T) {
	job, _ := domain.NewJob("test", nil)
	job.MaxRetries = 3
	job.Attempts = 3

	if job.CanRetry() {
		t.Error("expected CanRetry=false when attempts >= maxRetries")
	}
}

func TestJob_NextRetryDelay_UsesExponentialBackoff(t *testing.T) {
	job, _ := domain.NewJob("test", nil)
	job.Attempts = 1

	delay := job.NextRetryDelay()
	if delay < 2*time.Second || delay > 3*time.Second {
		t.Errorf("expected ~2s backoff for attempt 1, got %v", delay)
	}

	job.Attempts = 2
	delay2 := job.NextRetryDelay()
	if delay2 <= delay {
		t.Errorf("expected exponential growth: attempt 2 delay %v should exceed attempt 1 delay %v", delay2, delay)
	}
}
