# Makefile — common developer tasks as single commands.
# Run `make help` to see all targets.

.PHONY: help run build test test-integration lint fmt tidy docker-up docker-down \
        migrate-up migrate-down swag seed clean

# Default target
.DEFAULT_GOAL := help

# ── Variables ─────────────────────────────────────────────────────────────────
BINARY_NAME    := taskflow
BUILD_DIR      := ./bin
CMD_PATH       := ./cmd/api
MIGRATIONS_DIR := ./internal/database/migrations
DB_URL         := postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)

# Colours for output
GREEN  := \033[0;32m
YELLOW := \033[0;33m
RESET  := \033[0m

## help: Show this help message
help:
	@echo "$(GREEN)TaskFlow Pro — Available Commands$(RESET)"
	@grep -E '^## ' Makefile | sed 's/## /  /'

## run: Run the API locally (requires .env)
run:
	@go run $(CMD_PATH)/main.go

## build: Compile the binary into ./bin/
build:
	@echo "$(YELLOW)Building...$(RESET)"
	@mkdir -p $(BUILD_DIR)
	@CGO_ENABLED=0 go build -ldflags="-s -w" -trimpath -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_PATH)
	@echo "$(GREEN)Binary: $(BUILD_DIR)/$(BINARY_NAME)$(RESET)"

## test: Run unit tests with race detector
test:
	@echo "$(YELLOW)Running unit tests...$(RESET)"
	@go test -race -cover ./internal/...

## test-integration: Run integration tests (requires running Docker services)
test-integration:
	@echo "$(YELLOW)Running integration tests...$(RESET)"
	@go test -race -cover -tags=integration ./tests/integration/...

## lint: Run golangci-lint
lint:
	@golangci-lint run ./...

## fmt: Format all Go code
fmt:
	@gofmt -w .
	@goimports -w .

## tidy: Tidy and verify go.mod
tidy:
	@go mod tidy
	@go mod verify

## docker-up: Start all services with Docker Compose
docker-up:
	@docker-compose up --build -d
	@echo "$(GREEN)Services started. API: http://localhost:8080$(RESET)"

## docker-down: Stop all Docker Compose services
docker-down:
	@docker-compose down

## docker-logs: Follow API service logs
docker-logs:
	@docker-compose logs -f api

## migrate-up: Run database migrations
migrate-up:
	@migrate -path $(MIGRATIONS_DIR) -database "$(DB_URL)" up

## migrate-down: Roll back the last migration
migrate-down:
	@migrate -path $(MIGRATIONS_DIR) -database "$(DB_URL)" down 1

## migrate-version: Show current migration version
migrate-version:
	@migrate -path $(MIGRATIONS_DIR) -database "$(DB_URL)" version

## swag: Generate Swagger documentation
swag:
	@swag init -g cmd/api/main.go -o docs/

## seed: Seed the database with sample data
seed:
	@go run ./scripts/seed.go

## clean: Remove build artifacts
clean:
	@rm -rf $(BUILD_DIR)
	@echo "$(GREEN)Cleaned.$(RESET)"

## check: Run fmt, lint, and test in sequence (pre-PR check)
check: fmt lint test
