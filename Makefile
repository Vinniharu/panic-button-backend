# Panic Button Backend Makefile

.PHONY: help build run test clean migrate setup deps

# Default target
help:
	@echo "Available commands:"
	@echo "  setup     - Initial project setup"
	@echo "  deps      - Install dependencies"
	@echo "  build     - Build the application"
	@echo "  run       - Run the application"
	@echo "  test      - Run tests"
	@echo "  migrate   - Run database migrations"
	@echo "  clean     - Clean build artifacts"

# Install dependencies
deps:
	@echo "📦 Installing dependencies..."
	go mod tidy

# Setup project
setup:
	@echo "🚀 Setting up project..."
	@if [ ! -f ".env" ]; then cp env.example .env; fi
	@echo "📝 Please edit .env file with your Supabase credentials"
	@$(MAKE) deps

# Build the application
build:
	@echo "🔨 Building application..."
	go build -o bin/server main.go

# Run the application
run:
	@echo "🚀 Starting server..."
	go run main.go

# Run tests
test:
	@echo "🧪 Running tests..."
	go test ./...

# Run database migrations
migrate:
	@echo "🗄️ Running database migrations..."
	go run cmd/migrate/main.go

# Clean build artifacts
clean:
	@echo "🧹 Cleaning build artifacts..."
	rm -rf bin/
	go clean

# Development mode with hot reload (requires air)
dev:
	@echo "🔥 Starting development server with hot reload..."
	@if command -v air > /dev/null; then air; else echo "Install air first: go install github.com/cosmtrek/air@latest"; fi

# Format code
fmt:
	@echo "🎨 Formatting code..."
	go fmt ./...

# Lint code
lint:
	@echo "🔍 Linting code..."
	@if command -v golangci-lint > /dev/null; then golangci-lint run; else echo "Install golangci-lint first"; fi

# Generate JWT secret
jwt-secret:
	@echo "🔑 Generating JWT secret..."
	@openssl rand -base64 32
