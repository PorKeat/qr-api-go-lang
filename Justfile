.PHONY: run build tidy lint test

run:
	go run ./cmd/server/main.go

build:
	go build -o bin/server ./cmd/server/main.go

tidy:
	go mod tidy
	go mod verify

lint:
	golangci-lint run ./...

test:
	go test -v -race ./...