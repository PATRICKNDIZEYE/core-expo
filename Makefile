.PHONY: help dev run build tidy templ tailwind db-up db-down migrate migrate-down seed sqlc test fmt tools

BIN      := bin/expo-hub
SEED_BIN := bin/seed
PKG      := ./...
DB_URL   := $(shell . ./.env 2>/dev/null; echo $$DATABASE_URL)

help:
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-14s %s\n", $$1, $$2}'

tools: ## Install dev tools (goose, tailwind, air)
	go install github.com/pressly/goose/v3/cmd/goose@latest
	go install github.com/air-verse/air@latest
	@echo "Also install tailwindcss standalone: https://tailwindcss.com/blog/standalone-cli"

db-up: ## Start Postgres in Docker
	docker compose up -d db

db-down: ## Stop Postgres
	docker compose down

migrate: ## Apply migrations
	GOOSE_DRIVER=postgres GOOSE_DBSTRING="$(DB_URL)" goose -dir db/migrations up

migrate-down: ## Roll back one migration
	GOOSE_DRIVER=postgres GOOSE_DBSTRING="$(DB_URL)" goose -dir db/migrations down

tailwind: ## Build Tailwind CSS (one-shot)
	tailwindcss -i web/static/css/input.css -o web/static/css/tailwind.css --minify

tailwind-watch: ## Build Tailwind in watch mode
	tailwindcss -i web/static/css/input.css -o web/static/css/tailwind.css --watch

fmt: ## Format Go code
	go fmt $(PKG)

tidy: ## Tidy go.mod
	go mod tidy

build: ## Build production binary
	@mkdir -p bin
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BIN) ./cmd/server

run: build ## Run the server
	./$(BIN)

seed: ## Seed baseline data (zones, categories, booths)
	@mkdir -p bin
	go build -o $(SEED_BIN) ./cmd/seed
	./$(SEED_BIN)

dev: ## Live-reload dev loop (needs air + tailwind installed)
	@echo "Start these in separate panes: 'make tailwind-watch', then 'air'"

test: ## Run tests
	go test -race -count=1 $(PKG)
