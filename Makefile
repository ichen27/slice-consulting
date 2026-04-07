.PHONY: dev build test dev-web build-web dev-all build-cli

dev:
	cd cmd/server && go run .

build:
	go build -o bin/slice-server ./cmd/server

test:
	go test ./... -v

dev-web:
	cd web && npm run dev

build-web:
	cd web && npm run build

build-cli:
	go build -o bin/slice-cli ./cmd/slice-cli

dev-all:
	$(MAKE) dev & $(MAKE) dev-web & wait
