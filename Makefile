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

# Only what the binaries genuinely require, plus the two things whose safe
# defaults are wrong for a local container: ports, database names and the
# geocoder endpoint all default correctly and are deliberately absent here.
#
# sslmode is spelled out because the default is "require" and the local
# Postgres has no TLS - which is the intended shape, an unencrypted connection
# has to be asked for.
LOCAL_ENV = \
	COLLECTION_DATABASE_HOST=localhost \
	COLLECTION_DATABASE_USER=postgres \
	COLLECTION_DATABASE_PASSWORD=postgres \
	COLLECTION_DATABASE_SSLMODE=disable \
	EVENTS_DATABASE_HOST=localhost \
	EVENTS_DATABASE_USER=postgres \
	EVENTS_DATABASE_PASSWORD=postgres \
	EVENTS_DATABASE_SSLMODE=disable \
	NATS_HOST=localhost \
	GEOCODER_USER_AGENT="local-dev-events-collector (set a real contact address before deploying)"

# The three stages are long-running and hand off through the broker, so they want
# their own terminals: none of them exits on its own.
run-collector: build-collector
	@mkdir -p data/logs
	$(LOCAL_ENV) ./bin/collector 2>&1 | tee -a data/logs/collector.log

run-analysis: build-analysis
	@mkdir -p data/logs
	$(LOCAL_ENV) ANALYSIS_VERBOSE=true ./bin/analysis 2>&1 | tee -a data/logs/analysis.log

run-event: build-event
	@mkdir -p data/logs
	$(LOCAL_ENV) ./bin/event 2>&1 | tee -a data/logs/event.log

COMPOSE = docker compose -f deployments/docker-compose.yml -f deployments/docker-compose.local.yml

infra-up:
	$(COMPOSE) up -d

infra-down:
	$(COMPOSE) down

infra-reset:
	$(COMPOSE) down -v

stack-up:
	$(COMPOSE) --profile app up -d --build

stack-down:
	$(COMPOSE) --profile app down

# Each store migrates independently; DB selects one (collection, events, all).
DB ?= all

migrate: build-migrate
	./bin/migrate -db $(DB) -action up

migrate-down: build-migrate
	./bin/migrate -db $(DB) -action down

migrate-status: build-migrate
	./bin/migrate -db $(DB) -action status

# Drops collected documents older than BACKFILL_DAYS along with the source
# watermarks, so the next collector run starts fresh inside its backfill
# window. Only touches the collection store - extracted events are untouched.
BACKFILL_DAYS ?= 30

prune-documents:
	@docker exec postgres psql -U postgres -d collection -tAc \
		"DELETE FROM document WHERE reference_date < now() - interval '$(BACKFILL_DAYS) days'" \
		| sed 's/^/deleted: /'
	@docker exec postgres psql -U postgres -d collection -tAc "DELETE FROM source_run" >/dev/null
	@docker exec postgres psql -U postgres -d collection -tAc \
		"SELECT 'remaining: '||count(*)||' ('||count(*) FILTER (WHERE dispatched_at IS NULL)||' undispatched)' FROM document"

psql-events:
	docker exec -it postgres psql -U postgres -d events

psql-collection:
	docker exec -it postgres psql -U postgres -d collection

# What each stage has produced. "undispatched" should be zero: anything else
# means publishes are failing. How much work is queued for analysis is not here
# - that is the broker's consumer lag, at http://localhost:8222/jsz.
pipeline-status:
	@docker exec postgres psql -U postgres -d collection -tAc \
		"SELECT 'documents: ' || count(*) || ' (' || count(*) FILTER (WHERE dispatched_at IS NULL) || ' undispatched)' FROM document"
	@docker exec postgres psql -U postgres -d events -tAc \
		"SELECT 'events: ' || count(*) FROM event"
	@docker exec postgres psql -U postgres -d events -tAc \
		"SELECT 'mentions: ' || count(*) FROM event_mention"

.PHONY: all build build-collector build-analysis build-event build-ui build-migrate \
        run-collector run-analysis run-event \
        migrate migrate-down migrate-status \
        infra-up infra-down infra-reset \
        stack-up stack-down prune-documents pipeline-status psql-events psql-collection
