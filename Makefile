.PHONY: help up down db-stop run-backend test-backend seed

export PATH := $(shell pwd)/.toolchain/go/bin:$(PATH)

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-16s\033[0m %s\n", $$1, $$2}'

up: ## Start the Postgres container
	docker compose up -d

down: ## Stop the Postgres container
	docker compose down

db-stop: ## Stop and remove the database volume
	docker compose down -v

run-backend: ## Run the Go backend (requires .env)
	./backend/bin/server

build-backend: ## Build the Go binary
	cd backend && go build -ldflags="-linkmode=external -extldflags=-mmacosx-version-min=14.0" -o bin/server ./cmd/server && codesign --force --sign - bin/server

test-backend: ## Run backend tests
	cd backend && go test ./...

seed: ## Apply schema and seed data
	PGPASSWORD=uber_secret psql -h localhost -U uber -d uber_clone -f backend/migrations/001_init.sql -f backend/migrations/002_seed.sql