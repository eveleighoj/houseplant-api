.PHONY: help setup init upgrade run dev test

help: ## Show available make targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

setup: ## Install all development dependencies
	./scripts/setup.sh

init: setup .env ## Initialise the repo — install dependencies and create .env
	go mod download

run: .env ## Run the development server
	go run ./cmd/server

dev: .env ## Run the development server with live reload
	air

test: ## Run all tests
	go test ./...

upgrade: ## Upgrade all Go dependencies to their latest minor/patch versions
	go get -u ./...
	go mod tidy

.env: ## Copy .env.example to .env if .env does not exist
	cp .env.example .env
