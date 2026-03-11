.PHONY: build run test clean docker-build docker-run docker-stop

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Binary name
BINARY_NAME=kbdeviation
BINARY_UNIX=$(BINARY_NAME)_unix

# Main package
MAIN_PACKAGE=./cmd/server

# Build directory
BUILD_DIR=./build

# Version info
VERSION?=$(shell git rev-parse --short HEAD 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

# Build flags
LDFLAGS=-ldflags "-w -s -X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"

# Docker
DOCKER=docker
DOCKER_COMPOSE=docker compose

# Default target
all: test build

# Build the binary
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=1 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PACKAGE)

# Build for development
build-dev:
	@echo "Building $(BINARY_NAME) (development)..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=1 $(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PACKAGE)

# Run the binary
run: build
	@echo "Running $(BINARY_NAME)..."
	@$(BUILD_DIR)/$(BINARY_NAME)

# Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v -race ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@$(GOCLEAN)
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

# Docker build
docker-build:
	@echo "Building Docker image..."
	$(DOCKER) build -t kbdeviation-backend:$(VERSION) -t kbdeviation-backend:latest .

# Docker run
docker-run:
	@echo "Running Docker container..."
	$(DOCKER) run -d --name kbdeviation-backend \
		-p 8080:8080 \
		-e GOENV=development \
		-e LOG_LEVEL=debug \
		kbdeviation-backend:latest

# Docker stop
docker-stop:
	@echo "Stopping Docker container..."
	$(DOCKER) stop kbdeviation-backend || true
	$(DOCKER) rm kbdeviation-backend || true

# Docker compose up
compose-up:
	@echo "Starting services with Docker Compose..."
	cd .. && $(DOCKER_COMPOSE) up -d

# Docker compose down
compose-down:
	@echo "Stopping services..."
	cd .. && $(DOCKER_COMPOSE) down

# Docker compose logs
compose-logs:
	cd .. && $(DOCKER_COMPOSE) logs -f backend

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Lint
lint:
	@echo "Linting..."
	@which golangci-lint > /dev/null || go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	golangci-lint run ./...

# Development server with auto-reload
dev:
	@echo "Starting development server..."
	@which air > /dev/null || go install github.com/cosmtrek/air@latest
	air

# Help
help:
	@echo "Available targets:"
	@echo "  build          - Build the binary"
	@echo "  build-dev      - Build the binary (development, no optimizations)"
	@echo "  run            - Build and run the binary"
	@echo "  test           - Run tests"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  clean          - Clean build artifacts"
	@echo "  deps           - Download dependencies"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-run     - Run Docker container"
	@echo "  docker-stop    - Stop Docker container"
	@echo "  compose-up     - Start services with Docker Compose"
	@echo "  compose-down   - Stop services"
	@echo "  compose-logs   - Show service logs"
	@echo "  fmt            - Format code"
	@echo "  lint           - Lint code"
	@echo "  dev            - Start development server with auto-reload"
