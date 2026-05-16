.PHONY: help build build-all run run-worker run-all test clean docker-up docker-down migrate-up migrate-down db-reset

help:
	@echo "🚀 Crypto Payment Gateway - Available Commands"
	@echo ""
	@echo "Build Commands:"
	@echo "  make build        - Build API server"
	@echo "  make build-worker - Build worker"
	@echo "  make build-all    - Build everything"
	@echo ""
	@echo "Run Commands:"
	@echo "  make run          - Run API server"
	@echo "  make run-worker   - Run background worker"
	@echo "  make run-all      - Run API + Worker"
	@echo ""
	@echo "Docker Commands:"
	@echo "  make docker-up    - Start all containers"
	@echo "  make docker-down  - Stop all containers"
	@echo "  make docker-logs  - View container logs"
	@echo ""
	@echo "Database Commands:"
	@echo "  make migrate-up   - Run migrations"
	@echo "  make migrate-down - Rollback migrations"
	@echo "  make db-reset     - Reset database"
	@echo ""
	@echo "Other Commands:"
	@echo "  make test         - Run tests"
	@echo "  make clean        - Clean build artifacts"
	@echo "  make deps         - Download dependencies"

build:
	@echo "Building API server..."
	go build -o bin/api cmd/api/main_v2.go

build-worker:
	@echo "Building worker..."
	go build -o bin/worker cmd/worker/main.go

build-all: build build-worker
	@echo "✅ All builds complete"

run:
	@echo "Starting API server..."
	go run cmd/api/main_v2.go

run-worker:
	@echo "Starting background worker..."
	go run cmd/worker/main.go

run-all:
	@echo "Starting all services..."
	@make -j2 run run-worker

test:
	@echo "Running tests..."
	go test -v ./...

clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/

deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

docker-up:
	@echo "Starting Docker containers..."
	docker-compose up -d

docker-down:
	@echo "Stopping Docker containers..."
	docker-compose down

deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

.DEFAULT_GOAL := help
