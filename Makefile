.PHONY: dev build test

dev:
	cd cmd/server && go run .

build:
	go build -o bin/slice-server ./cmd/server

test:
	go test ./... -v
