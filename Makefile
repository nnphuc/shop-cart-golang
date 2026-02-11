.PHONY: run test lint build

run:
	go run cmd/api/main.go

test:
	go test ./...

lint:
	golangci-lint run

build:
	go build -o bin/api cmd/api/main.go
