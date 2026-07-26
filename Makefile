all: build

build: build-collector build-analyzer build-ui build-migrate

build-collector:
	go build -o bin/collector ./cmd/collector

build-migrate:
	go build -o bin/migrate ./cmd/migrate

build-analyzer:
	go build -o bin/analyzer ./cmd/analyzer

build-ui:
	go build -o bin/ui ./cmd/ui

run-collector: build-collector
	@mkdir -p data/logs
	./bin/collector 2>&1 | tee -a data/logs/collector.log

run-analyzer: build-analyzer
	@mkdir -p data/logs
	./bin/analyzer -limit $(LIMIT) -v 2>&1 | tee -a data/logs/analyzer.log

LIMIT ?= 10

test-all:
	go test ./...

test-markup:
	go test ./internal/markup

infra-up:
	docker compose -f deployments/docker-compose.yml up -d

infra-down:
	docker compose -f deployments/docker-compose.yml down

infra-reset:
	docker compose -f deployments/docker-compose.yml down -v

# Each store migrates independently; DB selects one (collection, events, all).
DB ?= all

migrate: build-migrate
	./bin/migrate -db $(DB) -action up

migrate-down: build-migrate
	./bin/migrate -db $(DB) -action down

migrate-status: build-migrate
	./bin/migrate -db $(DB) -action status

psql-events:
	docker exec -it postgres psql -U postgres -d events

psql-collection:
	docker exec -it postgres psql -U postgres -d collection

grafana:
	@echo "http://localhost:3000/explore?left=%7B%22datasource%22:%22loki%22%7D"

.PHONY: all build build-collector build-analyzer build-ui \
        run-collector run-analyzer test-all test-markup \
        build-migrate migrate migrate-down migrate-status \
        infra-up infra-down infra-reset psql-events psql-collection
