all: build-collector

build-collector:
	go build -o bin/collector ./cmd/collector

run-collector: build-collector
	./bin/collector

test-all:
	go test ./...

test-markup:
	go test ./internal/markup

.PHONY: all build-collector run-collector test-all test-markup
