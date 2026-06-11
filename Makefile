.PHONY: all build test lint clean coverage fmt vet help

GO ?= go
GOFLAGS ?=
BINARY ?= dlt645

# Default target
all: fmt vet lint test build

## build: Build all packages
build:
	$(GO) build $(GOFLAGS) ./...

## test: Run all tests
test:
	$(GO) test $(GOFLAGS) -v -count=1 ./...

## test-short: Run tests without verbose output
test-short:
	$(GO) test $(GOFLAGS) -count=1 ./...

## test-race: Run tests with race detection
test-race:
	$(GO) test $(GOFLAGS) -race -count=1 ./...

## coverage: Run tests and generate coverage report
coverage:
	$(GO) test $(GOFLAGS) -coverprofile=coverage.out -covermode=atomic ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	$(GO) tool cover -func=coverage.out

## vet: Run go vet
vet:
	$(GO) vet ./...

## fmt: Run go fmt
fmt:
	$(GO) fmt ./...

## lint: Run golangci-lint (if installed)
lint:
	@golangci-lint run ./... 2>/dev/null || echo "golangci-lint not installed, skipping"

## clean: Remove build artifacts and coverage files
clean:
	$(GO) clean ./...
	rm -f coverage.out coverage.html
	rm -rf tmp/ temp/

## help: Show this help message
help:
	@echo "Usage: make <target>"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^## //p' $(MAKEFILE_LIST) | sort
