# ============================================================
# TaskFlow backend Makefile
# ============================================================
.DEFAULT_GOAL := help

BINARY := bin/api

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

.PHONY: tidy
tidy: ## Sync go.mod/go.sum
	go mod tidy

.PHONY: run
run: ## Run the API server
	go run ./cmd/api

.PHONY: seed
seed: ## Seed a demo user (demo@taskflow.app / Password123!) and sample tasks
	go run ./cmd/seed

.PHONY: build
build: ## Compile the API binary
	go build -o $(BINARY) ./cmd/api

.PHONY: test
test: ## Run unit tests with race detector
	go test -race -cover ./...

.PHONY: test-integration
test-integration: ## Run integration tests (spins Postgres+Redis via testcontainers; needs Docker)
	go test -tags=integration -race -cover ./...

.PHONY: lint
lint: ## Run golangci-lint (requires golangci-lint installed)
	golangci-lint run ./...

.PHONY: fmt
fmt: ## Format code
	go fmt ./...

# ---- Database (golang-migrate) — wired in Fase 1 ----
.PHONY: migrate-up
migrate-up: ## Apply DB migrations
	migrate -path db/migrations -database "$(DATABASE_URL)" up

.PHONY: migrate-down
migrate-down: ## Roll back last migration
	migrate -path db/migrations -database "$(DATABASE_URL)" down 1

# ---- sqlc — wired in Fase 1 ----
.PHONY: sqlc
sqlc: ## Generate type-safe DB code from SQL
	sqlc generate

.PHONY: swagger
swagger: ## Regenerate the OpenAPI/Swagger docs from handler annotations
	swag init -g cmd/api/main.go -o docs --parseInternal --parseDependency
