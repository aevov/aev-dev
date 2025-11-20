# AevovOP Makefile

.PHONY: help build run test clean docker-build docker-run install dev

# Default target
help:
	@echo "AevovOP - Aevov Optimized Platform"
	@echo ""
	@echo "Available targets:"
	@echo "  build         - Build the AevovOP binary"
	@echo "  run           - Run the AevovOP server"
	@echo "  dev           - Run in development mode with auto-reload"
	@echo "  test          - Run tests"
	@echo "  clean         - Clean build artifacts"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-run    - Run Docker container"
	@echo "  install       - Install dependencies"
	@echo "  help          - Show this help message"

# Build the binary
build:
	@echo "Building AevovOP..."
	@go build -o aevovop

# Build for production (optimized)
build-prod:
	@echo "Building AevovOP for production..."
	@CGO_ENABLED=0 go build -ldflags="-w -s" -o aevovop

# Build for multiple platforms
build-all:
	@echo "Building for Linux..."
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o aevovop-linux-amd64
	@echo "Building for macOS..."
	@CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="-w -s" -o aevovop-darwin-amd64
	@echo "Building for Windows..."
	@CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-w -s" -o aevovop-windows-amd64.exe

# Run the server
run:
	@echo "Starting AevovOP server..."
	@go run main.go serve

# Run in development mode
dev:
	@echo "Starting AevovOP in development mode..."
	@go run main.go serve --dev

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Install dependencies
install:
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -f aevovop aevovop-* coverage.out coverage.html
	@rm -rf pb_data/*.db pb_data/*.db-shm pb_data/*.db-wal

# Docker build
docker-build:
	@echo "Building Docker image..."
	@docker build -t aevovop:latest .

# Docker run
docker-run:
	@echo "Running Docker container..."
	@docker run -p 8090:8090 -v $(PWD)/pb_data:/app/pb_data aevovop:latest

# Docker compose up
docker-up:
	@echo "Starting Docker Compose..."
	@docker-compose up -d

# Docker compose down
docker-down:
	@echo "Stopping Docker Compose..."
	@docker-compose down

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Lint code
lint:
	@echo "Linting code..."
	@golangci-lint run

# Show database migrations
migrations:
	@echo "Running migrations..."
	@go run main.go migrate collections
