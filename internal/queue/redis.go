package queue

import (
	"context"
	"encoding/json"
	"time"

	"github.com/mohashari/asyioflow-engine/internal/domain"
	"github.com/redis/go-redis/v9"
)

type RedisQueue struct {
	client *redis.Client
}

func NewRedisQueue(addr string) *RedisQueue {
	return &RedisQueue{
		client: redis.NewClient(&redis.Options{Addr: addr}),
	}
}

func queueKey(jobType string) string {
	return "asyioflow:queue:" + jobType
}

func (q *RedisQueue) Push(ctx context.Context, job *domain.Job) error {
	data, err := json.Marshal(job)
	if err != nil {
		return err
	}
	return q.client.ZAdd(ctx, queueKey(job.Type), redis.Z{
		Score:  float64(job.Priority),
		Member: data,
	}).Err()
}

func (q *RedisQueue) Pop(ctx context.Context, jobType string) (*domain.Job, error) {
	res, err := q.client.BZPopMax(ctx, 1*time.Second, queueKey(jobType)).Result()
	if err != nil {
		return nil, err
	}
	var job domain.Job
	data := []byte(res.Z.Member.(string))
	if err := json.Unmarshal(data, &job); err != nil {
		return nil, err
	}
	return &job, nil
}

func (q *RedisQueue) Length(ctx context.Context, jobType string) (int64, error) {
	return q.client.ZCard(ctx, queueKey(jobType)).Result()
}
