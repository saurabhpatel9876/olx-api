
.PHONY: build run start test tidy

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
