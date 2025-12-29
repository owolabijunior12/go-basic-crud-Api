.PHONY: help build run test clean setup install-deps fmt lint

# Variables
BINARY_NAME=crud-api
MAIN_FILE=main.go

help:
	@echo "================================"
	@echo "Go CRUD API - Makefile Commands"
	@echo "================================"
	@echo ""
	@echo "Available commands:"
	@echo "  make install-deps    - Download Go dependencies"
	@echo "  make build          - Build the application"
	@echo "  make run            - Run the application"
	@echo "  make test           - Run tests"
	@echo "  make clean          - Remove build artifacts"
	@echo "  make fmt            - Format code"
	@echo "  make lint           - Run linter"
	@echo "  make setup          - Complete setup (deps + build)"
	@echo "  make dev            - Build and run (development)"
	@echo ""

install-deps:
	@echo "📦 Installing dependencies..."
	go mod download
	go mod tidy
	@echo "✓ Dependencies installed"

build: install-deps
	@echo "🔨 Building application..."
	go build -o $(BINARY_NAME) $(MAIN_FILE)
	@echo "✓ Build successful: $(BINARY_NAME)"

run:
	@echo "🚀 Starting server..."
	./$(BINARY_NAME)

dev: build run

test:
	@echo "🧪 Running tests..."
	go test -v ./... -cover
	@echo "✓ Tests completed"

clean:
	@echo "🧹 Cleaning up..."
	rm -f $(BINARY_NAME)
	rm -f *.db
	go clean
	@echo "✓ Cleanup complete"

fmt:
	@echo "📝 Formatting code..."
	go fmt ./...
	@echo "✓ Code formatted"

lint:
	@echo "🔍 Running linter..."
	@if ! command -v golangci-lint &> /dev/null; then \
		echo "Installing golangci-lint..."; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
	fi
	golangci-lint run
	@echo "✓ Linting complete"

setup: install-deps build
	@echo "✓ Setup complete!"
	@echo "To start the server, run: make run"

# Docker commands (if Docker is installed)
docker-build:
	@echo "🐳 Building Docker image..."
	docker build -t $(BINARY_NAME):latest .
	@echo "✓ Docker image built"

docker-run:
	@echo "🐳 Running Docker container..."
	docker run -p 8080:8080 \
		-e PORT=8080 \
		-e JWT_SECRET=dev-secret \
		$(BINARY_NAME):latest

# Development helpers
watch:
	@echo "👀 Watching for changes..."
	@if ! command -v air &> /dev/null; then \
		echo "Installing air (live reload)..."; \
		go install github.com/cosmtrek/air@latest; \
	fi
	air

# Generate API documentation (Swagger)
docs:
	@echo "📖 Generating API documentation..."
	@if ! command -v swag &> /dev/null; then \
		echo "Installing swag..."; \
		go install github.com/swaggo/swag/cmd/swag@latest; \
	fi
	swag init
	@echo "✓ Documentation generated (visit /swagger/index.html)"

# Database helpers
db-reset:
	@echo "🗄️  Resetting database..."
	rm -f api.db
	@echo "✓ Database reset on next run"

# Performance profiling
profile:
	@echo "📊 Running profiler (requires pprof)..."
	go tool pprof http://localhost:6060/debug/pprof/profile

# Security scanning
security:
	@echo "🔒 Scanning for security issues..."
	@if ! command -v gosec &> /dev/null; then \
		echo "Installing gosec..."; \
		go install github.com/securego/gosec/v2/cmd/gosec@latest; \
	fi
	gosec ./...
	@echo "✓ Security scan complete"

# All in one
all: fmt lint build test
	@echo "✓ All checks passed!"
