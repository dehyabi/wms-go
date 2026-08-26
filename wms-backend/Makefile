.PHONY: run build test lint migrate docs seed tidy

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./...

lint:
	golangci-lint run ./...

tidy:
	go mod tidy

migrate:
	go run ./scripts/migrate.go up

docs:
	swag init -g cmd/api/main.go -o docs

seed:
	go run ./scripts/seed.go
