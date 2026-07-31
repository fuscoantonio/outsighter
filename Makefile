all: build

build: build-collector build-analysis build-event build-ui build-migrate

build-collector:
	go build -o bin/collector ./cmd/collector

build-migrate:
	go build -o bin/migrate ./cmd/migrate

build-analysis:
	go build -o bin/analysis ./cmd/analysis

build-event:
	go build -o bin/event ./cmd/event

build-ui:
	go build -o bin/ui ./cmd/ui

# The binaries take every setting from the environment and refuse to start
# without one, so pointing them at the local stack is this file's job. Deployment
# sets the same variables to whatever it actually runs.
LOCAL_ENV = \
	COLLECTION_DATABASE_HOST=localhost \
	COLLECTION_DATABASE_PORT=5432 \
	COLLECTION_DATABASE_USER=postgres \
	COLLECTION_DATABASE_PASSWORD=postgres \
	COLLECTION_DATABASE_NAME=collection \
	COLLECTION_DATABASE_SSLMODE=disable \
	EVENTS_DATABASE_HOST=localhost \
	EVENTS_DATABASE_PORT=5432 \
	EVENTS_DATABASE_USER=postgres \
	EVENTS_DATABASE_PASSWORD=postgres \
	EVENTS_DATABASE_NAME=events \
	EVENTS_DATABASE_SSLMODE=disable \
	NATS_HOST=localhost \
	NATS_PORT=4222 \
	GEOCODER_USER_AGENT="local-dev-events-collector (set a real contact address before deploying)"

# The three stages are long-running and hand off through the broker, so they want
# their own terminals: none of them exits on its own.
run-collector: build-collector
	@mkdir -p data/logs
	$(LOCAL_ENV) ./bin/collector 2>&1 | tee -a data/logs/collector.log

run-analysis: build-analysis
	@mkdir -p data/logs
	$(LOCAL_ENV) ./bin/analysis -v 2>&1 | tee -a data/logs/analysis.log

run-event: build-event
	@mkdir -p data/logs
	$(LOCAL_ENV) ./bin/event 2>&1 | tee -a data/logs/event.log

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

# What each stage is holding: documents waiting on the analyzer, and what came
# out the far end.
pipeline-status:
	@docker exec postgres psql -U postgres -d collection -tAc \
		"SELECT 'documents: ' || count(*) || ' (' || count(*) FILTER (WHERE analyzed_at IS NULL) || ' pending)' FROM document"
	@docker exec postgres psql -U postgres -d events -tAc \
		"SELECT 'events: ' || count(*) FROM event"
	@docker exec postgres psql -U postgres -d events -tAc \
		"SELECT 'mentions: ' || count(*) FROM event_mention"

grafana:
	@echo "http://localhost:3000/explore?left=%7B%22datasource%22:%22loki%22%7D"

.PHONY: all build build-collector build-analysis build-event build-ui \
        run-collector run-analysis run-event test-all test-markup \
        build-migrate migrate migrate-down migrate-status \
        infra-up infra-down infra-reset psql-events psql-collection \
        pipeline-status
