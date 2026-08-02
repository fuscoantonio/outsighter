SHELL := /bin/bash
COMPOSE = docker compose -f deployments/docker-compose.yml -f deployments/docker-compose.local.yml

up:
	$(COMPOSE) --profile app up -d --build

down:
	$(COMPOSE) --profile app down

dev: migrate
	@go build -o bin/ui ./cmd/ui
	@trap 'kill 0' EXIT; \
		EVENTS_DATABASE_SSLMODE=disable SERVER_PORT=8080 ./bin/ui & \
		cd web && npm run dev

DB ?= all
migrate:
	@$(COMPOSE) up -d postgres
	@go build -o bin/migrate ./cmd/migrate
	POSTGRES_SSLMODE=disable ./bin/migrate -db $(DB) -action up

test:
	go vet ./...
	go test ./...
	cd web && npx oxlint && npm run build

.PHONY: up down dev migrate test
