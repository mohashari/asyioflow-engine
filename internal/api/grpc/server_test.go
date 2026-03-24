package grpc_test

import (
	"context"
	"net"
	"os"
	"testing"

	grpcserver "github.com/mohashari/asyioflow-engine/internal/api/grpc"
	pb "github.com/mohashari/asyioflow-engine/internal/api/grpc/pb"
	"github.com/mohashari/asyioflow-engine/internal/engine"
	"github.com/mohashari/asyioflow-engine/internal/queue"
	"github.com/mohashari/asyioflow-engine/internal/store"
	"github.com/mohashari/asyioflow-engine/tests/testutil"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func newGRPCClient(t *testing.T) pb.AysioFlowServiceClient {
	t.Helper()
	rc := testutil.StartRedis(t)
	pg := testutil.StartPostgres(t)
	db, err := sqlx.Connect("postgres", pg.DSN)
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	migrations, err := os.ReadFile("../../../migrations/001_create_jobs.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	db.MustExec(string(migrations))
	t.Cleanup(func() { db.Close() })

	e := engine.New(queue.NewRedisQueue(rc.Addr), store.NewPostgresStore(db), nil)
	srv := grpc.NewServer()
	pb.RegisterAysioFlowServiceServer(srv, grpcserver.NewServer(e))

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	go srv.Serve(lis)
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("grpc client: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return pb.NewAysioFlowServiceClient(conn)
}

func TestGRPC_SubmitJob_ReturnsJobID(t *testing.T) {
	client := newGRPCClient(t)

	resp, err := client.SubmitJob(context.Background(), &pb.SubmitJobRequest{
		Type: "grpc-task",
	})
	if err != nil {
		t.Fatalf("SubmitJob error: %v", err)
	}
	if resp.Id == "" {
		t.Error("expected non-empty job ID")
	}
	if resp.Status != "queued" {
		t.Errorf("expected status 'queued', got %q", resp.Status)
	}
}

func TestGRPC_GetJob_ReturnsJob(t *testing.T) {
	client := newGRPCClient(t)

	sub, err := client.SubmitJob(context.Background(), &pb.SubmitJobRequest{Type: "get-task"})
	if err != nil {
		t.Fatalf("SubmitJob: %v", err)
	}
	got, err := client.GetJob(context.Background(), &pb.GetJobRequest{Id: sub.Id})
	if err != nil {
		t.Fatalf("GetJob error: %v", err)
	}
	if got.Id != sub.Id {
		t.Errorf("expected id %s, got %s", sub.Id, got.Id)
	}
}
