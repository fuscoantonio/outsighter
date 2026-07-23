all: build run

build:
	go build -o bin/vita ./cmd/vita/main.go

run:
	./bin/vita
