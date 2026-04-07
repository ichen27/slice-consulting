.PHONY: dev build test dev-web build-web dev-all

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

dev-all:
	$(MAKE) dev & $(MAKE) dev-web & wait
