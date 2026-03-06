.PHONY: run build tidy lint test

## run: start the server in development mode
run:
	go run ./cmd/server/main.go

## build: compile binary to ./bin/server
build:
	go build -o bin/server ./cmd/server/main.go

## tidy: tidy and verify go modules
tidy:
	go mod tidy
	go mod verify

## lint: run golangci-lint
lint:
	golangci-lint run ./...

## test: run all tests
test:
	go test -v -race ./...
