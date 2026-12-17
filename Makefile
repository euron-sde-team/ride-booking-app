.PHONY: help up down db-stop run-backend test-backend seed

export PATH := $(shell pwd)/.toolchain/go/bin:$(PATH)
export CGO_ENABLED := 0

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-16s\033[0m %s\n", $$1, $$2}'

up: ## Start the Postgres container
	docker compose up -d

down: ## Stop the Postgres container
	docker compose down

db-stop: ## Stop and remove the database volume
	docker compose down -v

run-backend: ## Run the Go backend (requires .env and make build-backend)
	go run ./backend/cmd/server

test-backend: ## Run backend tests
	cd backend && CGO_ENABLED=0 go test ./... -count=1

build-backend: ## Build the Go binary
	cd backend && CGO_ENABLED=0 go build -o bin/server ./cmd/server

seed: ## Apply schema and seed data
	PGPASSWORD=goroute_secret psql -h localhost -U goroute -d goroute -f backend/migrations/001_init.sql -f backend/migrations/002_seed.sql