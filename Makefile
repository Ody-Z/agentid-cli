BINARY := agentid
VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
LDFLAGS := -X github.com/agent-id/agentid-cli/internal/version.Version=$(VERSION) -X github.com/agent-id/agentid-cli/internal/version.Commit=$(COMMIT)

.PHONY: build test fmt sync-openapi

build:
	go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY) ./cmd/agentid

test:
	go test ./...

fmt:
	gofmt -w ./cmd ./internal

sync-openapi:
	./tools/sync_openapi.sh

