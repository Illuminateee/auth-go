.PHONY: help build run test clean docker-up docker-down migrate

# Variables
APP_NAME=auth-go
BINARY_NAME=server
DOCKER_COMPOSE_FILE=docker-compose.yml

# Default target
help: ## Show this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# Build the application
build: ## Build the application binary
	@echo "Building $(APP_NAME)..."
	@go build -o bin/$(BINARY_NAME) cmd/server/main.go
	@echo "Build complete: bin/$(BINARY_NAME)"

# Run the application
run: ## Run the application
	@echo "Running $(APP_NAME)..."
	@go run cmd/server/main.go

# Run tests
test: ## Run all tests
	@echo "Running tests..."
	@go test -v ./...

# Run tests with coverage
test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	@go test -v -cover ./...
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Clean built binaries
clean: ## Clean built binaries and temporary files
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@echo "Clean complete"

# Start Docker services
docker-up: ## Start Docker services (PostgreSQL, Redis)
	@echo "Starting Docker services..."
	@docker-compose -f $(DOCKER_COMPOSE_FILE) up -d
	@echo "Docker services started"

# Stop Docker services
docker-down: ## Stop Docker services
	@echo "Stopping Docker services..."
	@docker-compose -f $(DOCKER_COMPOSE_FILE) down
	@echo "Docker services stopped"

# View Docker logs
docker-logs: ## View Docker service logs
	@docker-compose -f $(DOCKER_COMPOSE_FILE) logs -f

# Restart Docker services
docker-restart: docker-down docker-up ## Restart Docker services

# Install dependencies
deps: ## Install Go dependencies
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies installed"

# Format code
fmt: ## Format Go code
	@echo "Formatting code..."
	@go fmt ./...
	@echo "Code formatted"

# Lint code
lint: ## Lint Go code (requires golangci-lint)
	@echo "Linting code..."
	@golangci-lint run
	@echo "Linting complete"

# Development setup
dev-setup: deps docker-up ## Set up development environment
	@echo "Development environment ready!"
	@echo "You can now run: make run"

# Production build
build-prod: ## Build production binary
	@echo "Building production binary..."
	@CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags '-extldflags "-static"' -o bin/$(BINARY_NAME) cmd/server/main.go
	@echo "Production build complete: bin/$(BINARY_NAME)"

# Create migration file
migrate-create: ## Create a new migration file (usage: make migrate-create NAME=migration_name)
	@if [ -z "$(NAME)" ]; then \
		echo "Please provide a migration name: make migrate-create NAME=migration_name"; \
		exit 1; \
	fi
	@TIMESTAMP=$$(date +%Y%m%d%H%M%S); \
	FILENAME="migrations/$${TIMESTAMP}_$(NAME).sql"; \
	echo "-- Migration: $(NAME)" > $$FILENAME; \
	echo "-- Created: $$(date)" >> $$FILENAME; \
	echo "" >> $$FILENAME; \
	echo "-- Add your SQL statements here" >> $$FILENAME; \
	echo "Created migration file: $$FILENAME"

# Check service health
health-check: ## Check if services are healthy
	@echo "Checking service health..."
	@curl -f http://localhost:8000/health || echo "API service is not responding"
	@docker-compose ps