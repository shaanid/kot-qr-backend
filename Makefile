# .env is read only to build DATABASE_URL for the migrate CLI (not exported:
# the Go programs load .env themselves via godotenv, which handles quoting).
-include .env

DB_HOST    ?= 127.0.0.1
DB_PORT    ?= 5432
DB_SSLMODE ?= disable
DATABASE_URL := postgres://$(DB_USERNAME):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_DATABASE)?sslmode=$(DB_SSLMODE)
MIGRATE := migrate -path migrations -database "$(DATABASE_URL)"

.PHONY: run build seed db-setup migrate-up migrate-down migrate-version migrate-new migrate-fresh

run:   ; go run ./cmd/api
build: ; go build -o bin/api ./cmd/api
# Seed reference data (idempotent, safe to re-run)
seed:  ; go run ./cmd/seed

migrate-up:      ; $(MIGRATE) up
migrate-down:    ; $(MIGRATE) down 1
migrate-version: ; $(MIGRATE) version
# usage: make migrate-new name=add_something
migrate-new:     ; migrate create -ext sql -dir migrations -seq $(name)

# Drop every table (ALL DATA IS LOST), re-run all migrations, then seed
migrate-fresh: ; $(MIGRATE) drop -f && $(MIGRATE) up && go run ./cmd/seed

db-setup: migrate-up seed
