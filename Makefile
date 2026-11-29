GO ?= go
GOLANGCI_LINT ?= golangci-lint
BINARY ?= xray-builder
ARGS ?= --help

.DEFAULT_GOAL := build

.PHONY: help build run test test-integration vet check lint lint-fix fmt deps tidy install clean

help:
	@printf '%s\n' \
		'make build    Build ./xray-builder (default)' \
		'make run      Run from source; pass CLI arguments with ARGS="..."' \
		'make test     Run tests with the default build tags' \
		'make test-integration  Run the integration tests in ./test/...' \
		'make vet      Run Go static analysis' \
		'make check    Run tests and static analysis' \
		'make lint     Apply available linter and formatter fixes' \
		'make lint-fix Run available linter without fixes' \
		'make fmt      Format Go source files' \
		'make deps     Download Go module dependencies' \
		'make tidy     Update go.mod and go.sum' \
		'make install  Build and install the binary and templates (requires root)' \
		'make clean    Remove the local binary' \
		'' \
		'Override GO or BINARY as needed, e.g. make build BINARY=/tmp/xray-builder.'

build:
	$(GO) build -o "$(BINARY)" ./cmd/xray-builder

run:
	$(GO) run ./cmd/xray-builder $(ARGS)

test:
	$(GO) test -count=1 ./...

test-integration:
	$(GO) test -count=1 -tags=integration ./test/...

vet:
	$(GO) vet ./...

check: test vet

lint:
	$(GOLANGCI_LINT) run --config .golangci.yml --fix ./...

lint-dry:
	$(GOLANGCI_LINT) run --config .golangci.yml ./...

fmt:
	$(GO) fmt ./...

deps:
	$(GO) mod download

tidy:
	$(GO) mod tidy

install:
	bash ./install.sh

clean:
	$(RM) -- "$(BINARY)"
