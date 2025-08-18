# Makefile for Salary Advance Loan Service

.PHONY: help build run test clean deps lint generate-mocks docker-build docker-run

# Variables
APP_NAME=loan-service
MAIN_PATH=cmd/server/main.go
BUILD_DIR=bin
DOCKER_IMAGE=loan-service:latest

# Default target
help:
	@echo "Available targets:"
	@echo "  build         - Build the application"
	@echo "  run           - Run the application"
	@echo "  test          - Run tests"
	@echo "  clean         - Clean build artifacts"
	@echo "  deps          - Download dependencies"
	@echo "  lint          - Run linter"
	@echo "  generate-mocks - Generate mocks"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-run    - Run Docker container"
	@echo "  docker-compose-up - Start services with Docker Compose"
	@echo "  docker-compose-down - Stop services with Docker Compose"

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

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

# Database operations
db-setup:
	@echo "Setting up database..."
	./scripts/setup-db.sh

db-migrate:
	@echo "Running database migrations..."
	psql -h localhost -U postgres -d loan-service -f database/schema.sql

db-reset:
	@echo "Resetting database..."
	dropdb --if-exists loan-service
	createdb loan-service
	psql -d loan-service -f database/schema.sql

db-connect:
	@echo "Connecting to database..."
	psql -h localhost -U postgres -d loan-service

# Load sample data
load-data:
	@echo "Loading sample data..."
	@echo "This would load the provided JSON/CSV files into the database"

# Development setup
dev-setup: install-tools deps generate-mocks
	@echo "Development environment setup complete"

# Production build
prod-build: clean deps
	@echo "Building for production..."
	CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH) 

# # Docker Compose commands
# docker-compose-up:
#     @echo "Starting services with docker-compose..."
#     docker-compose up -d

# docker-compose-down:
#     @echo "Stopping services with docker-compose..."
#     docker-compose down

# docker-compose-logs:
#     @echo "Showing logs for docker-compose services..."
#     docker-compose logs -f