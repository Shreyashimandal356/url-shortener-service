.PHONY: run build test tidy

run:
	go run ./cmd/server

build:
	go build -o bin/url-shortener ./cmd/server

test:
	go test ./... -v

tidy:
	go mod tidy
