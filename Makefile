.DEFAULT_GOAL := help

# Run the application locally
run:
	@go run ./cmd/main.go

# Build the binary locally
build:
	@echo "Building binary..."
	@go build -o main ./cmd/api

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Clean and tidy go modules
tidy:
	@echo "Tidying go modules..."
	@go mod tidy

# Clean built files
clean:
	@echo "Cleaning up..."
	@rm -f main

# Docker: Build containers
docker-build:
	@docker compose build

# Docker: Build and start all containers in background
docker-run:
	@docker compose up --build -d

# Docker: Stop all containers
docker-down:
	@docker compose down

# Docker: Stop all containers and remove volumes (clean database reset)
docker-down-v:
	@docker compose down -v

# Docker: Follow application logs
docker-logs:
	@docker compose logs -f grpcsso

# Docker: Restart application container
docker-restart:
	@docker compose restart grpcsso

# Help
help:
	@echo "Available commands:"
	@echo "  make run            - Run application locally"
	@echo "  make build          - Build binary locally"
	@echo "  make test           - Run tests"
	@echo "  make tidy           - Run go mod tidy"
	@echo "  make clean          - Remove built binary"
	@echo "  make docker-build   - Build Docker images"
	@echo "  make docker-run     - Build and start all containers in background"
	@echo "  make docker-down    - Stop all containers"
	@echo "  make docker-down-v  - Stop containers and remove volumes (database reset)"
	@echo "  make docker-logs    - Follow application logs in Docker"
	@echo "  make docker-restart - Restart application container"

.PHONY: build run test tidy clean docker-build docker-run docker-down docker-down-v docker-logs docker-restart help