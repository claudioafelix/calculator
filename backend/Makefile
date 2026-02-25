.PHONY: run test coverage lint

GOCACHE ?= $(CURDIR)/.gocache

run:
	go run ./cmd/server

test:
	GOCACHE=$(GOCACHE) go test ./...

coverage:
	GOCACHE=$(GOCACHE) go test ./... -coverprofile=coverage.out
	GOCACHE=$(GOCACHE) go tool cover -func=coverage.out

lint:
	GOCACHE=$(GOCACHE) go test ./...
