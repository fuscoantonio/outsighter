all: build

build: build-collector build-analyzer build-ui

build-collector:
	go build -o bin/collector ./cmd/collector

build-analyzer:
	go build -o bin/analyzer ./cmd/analyzer

build-ui:
	go build -o bin/ui ./cmd/ui

run-collector: build-collector
	./bin/collector

run-analyzer: build-analyzer
	./bin/analyzer -limit $(LIMIT) -v

LIMIT ?= 10

test-all:
	go test ./...

test-markup:
	go test ./internal/markup

.PHONY: all build build-collector build-analyzer build-ui \
        run-collector run-analyzer test-all test-markup
