package main

import (
	"log"
	"net"
	"net/http"
	"os"

	grpcserver "github.com/mohashari/asyioflow-engine/internal/api/grpc"
	pb "github.com/mohashari/asyioflow-engine/internal/api/grpc/pb"
	"github.com/mohashari/asyioflow-engine/internal/api/rest"
	"github.com/mohashari/asyioflow-engine/internal/engine"
	"github.com/mohashari/asyioflow-engine/internal/queue"
	"github.com/mohashari/asyioflow-engine/internal/store"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
)

func main() {
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	dbDSN := getEnv("DATABASE_URL", "postgres://asyioflow:secret@localhost:5432/asyioflow?sslmode=disable")
	port := getEnv("PORT", "8080")

	db, err := sqlx.Connect("postgres", dbDSN)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer db.Close()

	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	defer rdb.Close()

	q := queue.NewRedisQueue(redisAddr)
	s := store.NewPostgresStore(db)
	e := engine.New(q, s, rdb)

	router := rest.NewRouter(e, rdb)

	grpcPort := getEnv("GRPC_PORT", "9090")
	grpcSrv := grpc.NewServer()
	pb.RegisterAysioFlowServiceServer(grpcSrv, grpcserver.NewServer(e))

	go func() {
		grpcLis, err := net.Listen("tcp", ":"+grpcPort)
		if err != nil {
			log.Fatalf("grpc listen: %v", err)
		}
		log.Printf("asyioflow-engine gRPC listening on :%s", grpcPort)
		if err := grpcSrv.Serve(grpcLis); err != nil {
			log.Fatalf("grpc server: %v", err)
		}
	}()

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	log.Printf("asyioflow-engine listening on :%s", port)
	if err := http.Serve(lis, router); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
