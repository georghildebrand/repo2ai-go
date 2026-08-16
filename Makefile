SHELL           := bash
.SHELLFLAGS     := -eu -o pipefail -c
.DELETE_ON_ERROR:
MAKEFLAGS      += --warn-undefined-variables
MAKEFLAGS      += --no-builtin-rules
.DEFAULT_GOAL := help

BINARY := repo2ai
GOCACHE ?= $(CURDIR)/.gocache

help: ## Show this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-22s\033[0m %s\n", $$1, $$2}'

setup: ## Set up development environment
	go mod tidy

install: ## Install dependencies
	go mod download

format: ## Auto-format code
	gofmt -w ./cmd ./internal

format-check: ## Check formatting
	test -z "$$(gofmt -l ./cmd ./internal)"

lint: ## Run go vet
	GOCACHE=$(GOCACHE) go vet ./...

test: ## Run tests
	GOCACHE=$(GOCACHE) go test ./...

build: ## Build binary
	mkdir -p dist
	GOCACHE=$(GOCACHE) go build -o dist/$(BINARY) ./cmd/repo2ai

run-help: ## Show CLI help
	GOCACHE=$(GOCACHE) go run ./cmd/repo2ai --help

run: ## Run CLI on current directory
	GOCACHE=$(GOCACHE) go run ./cmd/repo2ai .

demo: ## Generate demo output
	GOCACHE=$(GOCACHE) go run ./cmd/repo2ai . --max-file-size 1000 --output demo.md

clean: ## Remove build artifacts
	rm -rf dist/ coverage.out demo.md .gocache

check: format-check lint test ## Canonical quality gate

ci: check ## Alias for CI systems

all: check build ## Full pipeline

.PHONY: help setup install format format-check lint test build run-help run demo clean check ci all
