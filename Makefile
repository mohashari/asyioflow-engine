# Makefile
.PHONY: build test test-unit test-integration lint proto run docker-up docker-down

build:
	go build -o bin/server ./cmd/server

test:
	go test ./... -v -race

test-unit:
	go test ./internal/... -v -race

test-integration:
	go test ./tests/... -v -race -tags integration

lint:
	golangci-lint run ./...

proto:
	protoc --go_out=. --go-grpc_out=. proto/asyioflow/v1/service.proto

docker-up:
	docker-compose -f deployments/docker-compose.yml up -d

docker-down:
	docker-compose -f deployments/docker-compose.yml down

run: docker-up
	go run ./cmd/server
