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
	dlv debug .

build: ## Compile the binary into bin/ for this machine
	go build -o $(BIN_DIR)/$(BINARY) .

TARGET_OS := linux windows darwin
TARGET_ARCH := arm64 amd64
build-all: ## Compile the binary into bin/ for every architecture
	@for os in $(TARGET_OS); do \
		for arch in $(TARGET_ARCH); do \
			ext=""; \
			if [ "$$os" = "windows" ]; then ext=".exe"; fi; \
			echo "we are building for os: $$os and arch: $$arch"; \
			GOOS=$$os GOARCH=$$arch go build -o $(BIN_DIR)/$(BINARY)-$$os-$$arch$$ext .; \
		done; \
	done

test: ## Run vet and then tests
	go vet ./...
	go test ./internal/...

dev-up: ## Start the development containers
	go run ./cmd/dev up

dev-down: ## Stop the development containers
	go run ./cmd/dev down
