# ============================================================
#  Project Management - Makefile (local development, no docker)
# ============================================================

APP_NAME  = project-management
MAIN_PATH = ./cmd/server
MIGRATE_DIR = db/migration
DB_URL  = postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)

# Load .env values if present
ifneq (,$(wildcard .env))
  include .env
  export
endif

.PHONY: run build tidy migrate-up migrate-down sqlc-gen create-db drop-db help

## run: start the server
run:
	go run $(MAIN_PATH)/main.go

## build: compile the binary
build:
	go build -o bin/$(APP_NAME) $(MAIN_PATH)/main.go

## tidy: download and tidy dependencies
tidy:
	go mod tidy

## create-db: create the PostgreSQL database
create-db:
	createdb --username=$(DB_USER) --owner=$(DB_USER) $(DB_NAME)

## drop-db: drop the PostgreSQL database
drop-db:
	dropdb --username=$(DB_USER) $(DB_NAME)

## migrate-up: apply all up migrations (requires golang-migrate CLI)
migrate-up:
	migrate -path $(MIGRATE_DIR) -database "$(DB_URL)" -verbose up

## migrate-down: revert all migrations
migrate-down:
	migrate -path $(MIGRATE_DIR) -database "$(DB_URL)" -verbose down

## migrate-version: show current migration version
migrate-version:
	migrate -path $(MIGRATE_DIR) -database "$(DB_URL)" version

## sqlc-gen: regenerate SQLC code
sqlc-gen:
	sqlc generate

## help: list available targets
help:
	@grep -E '^##' Makefile | sed 's/## //'
