GO ?= go
GOLANGCI_LINT ?= golangci-lint
BINARY ?= xray-builder
ARGS ?= --help

.DEFAULT_GOAL := build

.PHONY: help build run test test-integration coverage vet check lint lint-fix fmt deps tidy install clean nilaway

help:
	@printf '%s\n' \
		'make build             Build ./xray-builder (default)' \
		'make run               Run from source; pass CLI arguments with ARGS="..."' \
		'make test              Run tests with the default build tags' \
		'make test-integration  Run the integration tests in ./test/...' \
		'make coverage          Run all tests and write combined coverage to coverage.out' \
		'make vet               Run Go static analysis' \
		'make nilaway           Run NilAway nil-flow analysis' \
		'make check             Run tests and static analysis' \
		'make lint              Apply available linter and formatter fixes, run NilAway' \
		'make lint-fix          Run available linter without fixes' \
		'make fmt               Format Go source files' \
		'make deps              Download Go module dependencies' \
		'make tidy              Update go.mod and go.sum' \
		'make install           Build and install the binary and templates (requires root)' \
		'make clean             Remove the local binary' \
		'' \
		'Override GO or BINARY as needed, e.g. make build BINARY=/tmp/xray-builder.'

build:
	$(GO) build -o "$(BINARY)" ./cmd/xray-builder

run:
	$(GO) run ./cmd/xray-builder $(ARGS)

test:
	$(GO) test -count=1 ./...

# Instrument CLI binaries built by the integration tests and collect their counters.
coverage:
	@set -eu; \
		dir=$$(mktemp -d .coverage.XXXXXX); \
		trap 'rm -rf -- "$$dir"' EXIT; \
		go_flags=$$($(GO) env GOFLAGS); \
		GOFLAGS="$$go_flags -covermode=atomic -coverpkg=./..." \
			XRAY_BUILDER_TEST_COVERDIR="$$(pwd)/$$dir" \
			$(GO) test -count=1 -tags=integration -coverprofile="$$dir/tests.out" ./...; \
		cli_dirs=$$(printf '%s\n' "$$dir"/cli-* | paste -sd, -); \
		$(GO) tool covdata textfmt -i="$$cli_dirs" -o="$$dir/cli.out"; \
		{ cat "$$dir/tests.out" && tail -n +2 "$$dir/cli.out"; } > "$$dir/coverage.out"; \
		$(GO) tool cover -func="$$dir/coverage.out"; \
		mv -f -- "$$dir/coverage.out" coverage.out

vet:
	$(GO) vet ./...

nilaway:
	$(GO) tool nilaway ./...

check: test vet

lint:
	$(GOLANGCI_LINT) run --config .golangci.yml --fix ./...
	$(GO) tool nilaway ./...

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
