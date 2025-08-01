# Task Manager API - Production Makefile
# Follows Go project standards used by Kubernetes, Docker, HashiCorp, etc.

.PHONY: help dev build test test-race test-coverage clean install-tools docker-build fmt vet lint

# Default target
help: ## Show this help message
	@echo "Task Manager API - Available Commands:"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

# Development Tools
install-tools: ## Install development tools
	@echo "Installing development tools..."
	go install github.com/air-verse/air@latest
	@echo "✅ Development tools installed"

# Development
dev: install-tools ## Start development server with hot reload
	@echo "🚀 Starting development server with hot reload..."
	air

run: ## Run the application directly (no hot reload)
	@echo "🚀 Starting server..."
	go run main.go

# Building
build: ## Build production binary
	@echo "🔨 Building production binary..."
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -installsuffix cgo -ldflags="-w -s" -o bin/task-manager-api .
	@echo "✅ Production binary built: bin/task-manager-api"

build-local: ## Build binary for local OS
	@echo "🔨 Building local binary..."
	go build -o bin/task-manager-api .
	@echo "✅ Local binary built: bin/task-manager-api"

# Testing
test: ## Run all tests
	@echo "🧪 Running tests..."
	go test -v ./...

test-race: ## Run tests with race detection
	@echo "🧪 Running tests with race detection..."
	go test -v -race ./...

test-coverage: ## Run tests with coverage report
	@echo "🧪 Running tests with coverage..."
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "✅ Coverage report generated: coverage.html"

test-watch: install-tools ## Run tests in watch mode
	@echo "🧪 Running tests in watch mode..."
	air -c .air-test.toml

# Code Quality
fmt: ## Format Go code
	@echo "🎨 Formatting code..."
	go fmt ./...

vet: ## Run go vet
	@echo "🔍 Running go vet..."
	go vet ./...

# Clean
clean: ## Clean build artifacts and cache
	@echo "🧹 Cleaning build artifacts..."
	go clean
	rm -rf bin/
	rm -rf tmp/
	rm -f coverage.out coverage.html build-errors.log
	@echo "✅ Clean complete"

# Docker
docker-build: ## Build Docker image
	@echo "🐳 Building Docker image..."
	docker build -t task-manager-api:latest .
	@echo "✅ Docker image built: task-manager-api:latest"

# Dependencies
deps: ## Download and tidy dependencies
	@echo "📦 Managing dependencies..."
	go mod download
	go mod tidy
	@echo "✅ Dependencies updated"

# Production Commands
prod-build: test vet build ## Full production build pipeline
	@echo "🚀 Production build complete!"

# Development workflow
check: fmt vet test ## Run all code quality checks
	@echo "✅ All checks passed!"

# Quick development setup
setup: deps install-tools ## Setup development environment
	@echo "🎉 Development environment ready!"
	@echo "Run 'make dev' to start development server"