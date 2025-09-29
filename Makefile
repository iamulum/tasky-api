.PHONY: build run test test-coverage dev-deps generate-mocks migrate-up migrate-down dev dev-down dev-logs lint clean setup

# Build the application
build:
	@echo "Building application..."
	@go build -o bin/tasky-api ./cmd/api/main.go

# Run the application
run: build
	@echo "Starting application..."
	@./bin/tasky-api

# Run tests
test:
	@echo "Running tests..."
	@go test -v -cover ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated at coverage.html"

# Install development dependencies
dev-deps:
	@echo "Installing development dependencies..."
	@go install github.com/golang/mock/mockgen@latest
	@go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.2
	@go install github.com/air-verse/air@latest

# Setup development environment
setup: dev-deps
	@echo "Development environment is ready!"

# Generate mocks
generate-mocks:
	@echo "Generating mocks..."
	@mockgen -source=internal/service/task.go -destination=internal/mocks/mock_task_service.go -package=mocks
	@mockgen -source=internal/service/auth.go -destination=internal/mocks/mock_auth_service.go -package=mocks

# Database migrations
migrate-up:
	@echo "Running database migrations..."
	@migrate -path migrations -database "mysql://tasky:tasky123@tcp(localhost:3306)/tasky" -verbose up

migrate-down:
	@echo "Rolling back the most recent migration..."
	@migrate -path migrations -database "mysql://tasky:tasky123@tcp(localhost:3306)/tasky" -verbose down

# Development with Docker
dev:
	@echo "Starting development environment with Docker..."
	@docker-compose -f docker/development/docker-compose.yml up --build

dev-down:
	@echo "Stopping development environment..."
	@docker-compose -f docker/development/docker-compose.yml down

dev-logs:
	@docker-compose -f docker/development/docker-compose.yml logs -f

# Code quality
lint:
	@echo "Running linter..."
	@golangci-lint run

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/ tmp/ coverage.out coverage.html
