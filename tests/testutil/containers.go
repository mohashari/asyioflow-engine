// tests/testutil/containers.go
package testutil

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"
)

type RedisContainer struct {
	Addr string
}

func StartRedis(t *testing.T) *RedisContainer {
	t.Helper()
	ctx := context.Background()
	c, err := tcredis.Run(ctx, "redis:7-alpine")
	if err != nil {
		t.Fatalf("start redis: %v", err)
	}
	// ConnectionString returns "redis://host:port"; strip the scheme to get addr
	connStr, err := c.ConnectionString(ctx)
	if err != nil {
		t.Fatalf("redis endpoint: %v", err)
	}
	addr := strings.TrimPrefix(connStr, "redis://")
	t.Cleanup(func() { c.Terminate(ctx) })
	return &RedisContainer{Addr: addr}
}

type PostgresContainer struct {
	DSN string
}

func StartPostgres(t *testing.T) *PostgresContainer {
	t.Helper()
	ctx := context.Background()
	c, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithDatabase("asyioflow_test"),
		tcpostgres.WithUsername("asyioflow"),
		tcpostgres.WithPassword("secret"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		t.Fatalf("start postgres: %v", err)
	}
	// ConnectionString returns "postgres://user:pass@host:port/db?<args>"
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("postgres connection string: %v", err)
	}
	t.Cleanup(func() { c.Terminate(ctx) })
	return &PostgresContainer{DSN: dsn}
}
