package queue_test

import (
	"context"
	"testing"
	"time"

	"github.com/mohashari/asyioflow-engine/internal/domain"
	"github.com/mohashari/asyioflow-engine/internal/queue"
	"github.com/mohashari/asyioflow-engine/tests/testutil"
)

func TestRedisQueue_PushAndPop_ReturnsJobInOrder(t *testing.T) {
	rc := testutil.StartRedis(t)
	q := queue.NewRedisQueue(rc.Addr)
	ctx := context.Background()

	job, _ := domain.NewJob("send-email", map[string]any{"to": "x@y.com"})
	if err := q.Push(ctx, job); err != nil {
		t.Fatalf("push error: %v", err)
	}

	got, err := q.Pop(ctx, "send-email")
	if err != nil {
		t.Fatalf("pop error: %v", err)
	}
	if got.ID != job.ID {
		t.Errorf("expected job %s, got %s", job.ID, got.ID)
	}
}

func TestRedisQueue_Pop_ReturnsErrorWhenEmpty(t *testing.T) {
	rc := testutil.StartRedis(t)
	q := queue.NewRedisQueue(rc.Addr)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	_, err := q.Pop(ctx, "no-such-type")
	if err == nil {
		t.Error("expected timeout/error on empty queue")
	}
}

func TestRedisQueue_Push_RespectsHighPriorityOrdering(t *testing.T) {
	rc := testutil.StartRedis(t)
	q := queue.NewRedisQueue(rc.Addr)
	ctx := context.Background()

	low, _ := domain.NewJob("task", nil)
	low.Priority = domain.PriorityLow
	high, _ := domain.NewJob("task", nil)
	high.Priority = domain.PriorityHigh

	q.Push(ctx, low)
	q.Push(ctx, high)

	first, _ := q.Pop(ctx, "task")
	if first.ID != high.ID {
		t.Error("expected high priority job to be popped first")
	}
}

func TestRedisQueue_Length_ReturnsCorrectCount(t *testing.T) {
	rc := testutil.StartRedis(t)
	q := queue.NewRedisQueue(rc.Addr)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		job, _ := domain.NewJob("batch", nil)
		q.Push(ctx, job)
	}

	n, err := q.Length(ctx, "batch")
	if err != nil {
		t.Fatalf("length error: %v", err)
	}
	if n != 3 {
		t.Errorf("expected length 3, got %d", n)
	}
}
