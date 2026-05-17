.PHONY: run build test tidy lambda

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

lambda:
	go build -o bin/bootstrap ./cmd/lambda

test:
	go test ./...

tidy:
	go mod tidy
