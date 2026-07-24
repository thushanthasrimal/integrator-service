# Cross-platform note: prefer scripts/package-lambda.ps1 on Windows.
.PHONY: run build test tidy lambda package-lambda

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

lambda:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -ldflags="-s -w" -o bin/bootstrap ./cmd/lambda

package-lambda: lambda
	cd bin && zip -j bootstrap.zip bootstrap

test:
	go test ./...

tidy:
	go mod tidy
