BINARY := docker-auto-patcher
BIN_DIR := bin

.DEFAULT_GOAL := help
.PHONY: help build run test debug dev-up dev-down

help: ## List the available targets
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  %-10s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

hello:
	echo "hi from make"

run: ## Runs the app
	go run .

debug: ## Runs the app using delve
	# TODO: Configure delve for this project

build: ## Compile the binary into bin/
	go build -o $(BIN_DIR)/$(BINARY) .

test: ## Run vet and then tests
	go vet ./...
	go test ./internal/...

dev-up: ## Start the development containers
	go run ./cmd/dev up

dev-down: ## Stop the development containers
	go run ./cmd/dev down
