
.PHONY: build run start test tidy migrate-up migrate-down migrate-force

build:
	@go build -o bin/api.exe ./cmd/api

run:
	@go run ./cmd/api

start: build
	.\bin\api.exe

test:
	go test ./...

tidy:
	go mod tidy

migrate-up:
	@go run ./cmd/migrate up

migrate-down:
	@go run ./cmd/migrate down

migrate-force:
	@go run ./cmd/migrate force