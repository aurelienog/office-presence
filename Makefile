.PHONY: help build run test test-race vet fmt check

GO := go
SERVER_BINARY := bin/server
CLIENT_BINARY := bin/client

help: ## Show available commands
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  %-12s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build server and client
	@mkdir -p bin
	$(GO) build -o $(SERVER_BINARY) ./cmd/server
	$(GO) build -o $(CLIENT_BINARY) ./cmd/client

run: ## Run the server
	$(GO) run ./cmd/server

test: ## Run all tests
	$(GO) test ./...

test-race: ## Run all tests with the race detector
	$(GO) test ./... -race -count=1

vet: ## Run go vet
	$(GO) vet ./...

fmt: ## Format Go source files
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')

check: fmt test vet ## Format, test and vet the project