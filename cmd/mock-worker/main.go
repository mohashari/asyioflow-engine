package main

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/mohashari/asyioflow-engine/internal/domain"
	"github.com/mohashari/asyioflow-engine/internal/queue"
	"github.com/mohashari/asyioflow-engine/internal/store"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

func main() {
	redisAddr := "localhost:6379"
	dbDSN := "postgres://asyioflow:secret@localhost:5432/asyioflow?sslmode=disable"

	db, err := sqlx.Connect("postgres", dbDSN)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer db.Close()

	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	defer rdb.Close()

	q := queue.NewRedisQueue(redisAddr)
	s := store.NewPostgresStore(db)

	jobTypes := []string{"http-fetch", "data-transform", "db-load"}
	ctx := context.Background()

	log.Println("Mock worker started, polling queues...")

	for {
		for _, jt := range jobTypes {
			job, err := q.Pop(ctx, jt)
			if err != nil {
				continue
			}
			if job == nil {
				continue
			}

			log.Printf("Popped job %s of type %s", job.ID, job.Type)

			// 1. Transition to running
			job.Status = domain.StatusRunning
			job.UpdatedAt = time.Now().UTC()
			if err := s.UpdateJob(ctx, job); err != nil {
				log.Printf("Error updating job to running: %v", err)
				continue
			}
			publish(ctx, rdb, job)

			// Simulate work
			time.Sleep(2 * time.Second)

			// 2. Transition to completed
			job.Status = domain.StatusCompleted
			job.UpdatedAt = time.Now().UTC()
			if err := s.UpdateJob(ctx, job); err != nil {
				log.Printf("Error completing job: %v", err)
				continue
			}
			publish(ctx, rdb, job)
			log.Printf("Completed job %s", job.ID)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func publish(ctx context.Context, rdb *redis.Client, job *domain.Job) {
	data, err := json.Marshal(job)
	if err != nil {
		return
	}
	rdb.Publish(ctx, "job:updates", data)
}
