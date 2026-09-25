.PHONY: dev build test dev-web build-web dev-all build-cli demo check

dev:
	go run ./cmd/server

build:
	go build -o bin/ekb-server ./cmd/server

test:
	go test ./... -v

dev-web:
	cd web && npm run dev

build-web:
	cd web && npm run build

build-cli:
	go build -o bin/ekb ./cmd/slice-cli

dev-all:
	$(MAKE) dev & $(MAKE) dev-web & wait

demo:
	./scripts/demo.sh

check:
	go test ./...
	cd web && npm test -- --run && npm run build
