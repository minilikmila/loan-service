# Makefile for Salary Advance Loan Service

.PHONY: help build run test clean deps lint generate-mocks docker-build docker-run dev-setup

# Variables
APP_NAME=loan-service
MAIN_PATH=cmd/server/main.go
BUILD_DIR=bin
DOCKER_IMAGE=loan-service:latest
GO_FILES=$(shell find . -name "*.go" -not -path "./vendor/*" -not -path "./bin/*")

# Default target
help:
	@echo "Available targets:"
	@echo "  build         - Build the application"
	@echo "  run           - Run the application"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage report"
	@echo "  clean         - Clean build artifacts"
	@echo "  deps          - Download dependencies"
	@echo "  lint          - Run linter"
	@echo "  format        - Format Go code"
	@echo "  generate-mocks - Generate mocks"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-run    - Run Docker container"
	@echo "  docker-compose-up - Start services with Docker Compose"
	@echo "  docker-compose-down - Stop services with Docker Compose"
	@echo "  dev-setup     - Setup development environment"
	@echo "  install-tools - Install development tools"

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy
	go mod verify

# Format Go code
format:
	@echo "Formatting Go code..."
	gofmt -s -w $(GO_FILES)
	goimports -w $(GO_FILES)

# Build the application
build: deps
	@echo "Building application..."
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)

# Run the application
run: build
	@echo "Running application..."
	./$(BUILD_DIR)/$(APP_NAME)

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run tests with race detection
test-race:
	@echo "Running tests with race detection..."
	go test -race -v ./...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

# Run linter
lint:
	@echo "Running linter..."
	golangci-lint run

# Generate mocks
generate-mocks:
	@echo "Generating mocks..."
	go generate ./...

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE) .

# Run Docker container
docker-run:
	@echo "Running Docker container..."
	docker run -p 8080:8080 --env-file .env $(DOCKER_IMAGE)

# Install development tools
install-tools:
	@echo "Installing development tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/golang/mock/mockgen@latest
	go install golang.org/x/tools/cmd/goimports@latest

# Database operations
db-setup:
	@echo "Setting up database..."
	./scripts/setup-db.sh

db-migrate:
	@echo "Running database migrations..."
	psql -h localhost -U postgres -d loan-service -f internal/infrastructure/database/schema/001_initial_schema.sql

db-reset:
	@echo "Resetting database..."
	dropdb --if-exists loan-service
	createdb loan-service
	psql -d loan-service -f internal/infrastructure/database/schema/001_initial_schema.sql

db-connect:
	@echo "Connecting to database..."
	psql -h localhost -U postgres -d loan-service

# Development setup
dev-setup: install-tools deps generate-mocks
	@echo "Development environment setup complete"

# Production build
prod-build: clean deps
	@echo "Building for production..."
	CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)

# Docker Compose commands
docker-compose-up:
	@echo "Starting services with docker-compose..."
	docker-compose up -d

docker-compose-down:
	@echo "Stopping services with docker-compose..."
	docker-compose down

docker-compose-logs:
	@echo "Showing logs for docker-compose services..."
	docker-compose logs -f

# Code quality checks
check: format lint test
	@echo "All code quality checks passed!"

# Generate database code
db-generate:
	@echo "Generating database code with sqlc..."
	sqlc generate

# Run benchmarks
bench:
	@echo "Running benchmarks..."
	go test -bench=. -benchmem ./...

# Security checks
security-check:
	@echo "Running security checks..."
	gosec ./...
	nancy sleuth

# Update dependencies
update-deps:
	@echo "Updating dependencies..."
	go get -u ./...
	go mod tidy

# Show dependency tree
deps-tree:
	@echo "Dependency tree:"
	go mod graph | dot -Tsvg -o deps.svg
	@echo "Dependency graph saved as deps.svg"

# Performance profiling
profile:
	@echo "Starting profiling server..."
	go tool pprof -http=:8081 http://localhost:6060/debug/pprof/profile

# Health check
health:
	@echo "Checking service health..."
	curl -f http://localhost:8080/api/v1/health || echo "Service is not responding"

# Quick development cycle
dev: format lint test build
	@echo "Development cycle complete!"

# Generate protobuf code
proto-generate:
	@echo "Generating protobuf code..."
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/*.proto

# Install protobuf tools
install-proto-tools:
	@echo "Installing protobuf tools..."
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Generate all code (protobuf + sqlc)
generate-all: proto-generate db-generate
	@echo "All code generation complete!"

# Development setup with protobuf
dev-setup: install-tools install-proto-tools deps generate-all
	@echo "Development environment setup complete!"