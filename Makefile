# Go build settings
GO ?= go
GO_TAGS ?= 
GO_FILES = $(shell find . -name \*.go)
GOBUILDFLAGS ?= -v -trimpath$(if $(GO_TAGS), -tags $(GO_TAGS),)
BINARY_NAME ?= notification
BUILD_DIR ?= .bin

# Main targets
all: generate build

# Build binary
build:
	@echo "Building binary..."
	@mkdir -p $(BUILD_DIR)
	@$(GO) build $(GOBUILDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) .
	@echo "✨ Binary built: $(BUILD_DIR)/$(BINARY_NAME)"

# Code generation
generate: pregenerate
	@echo "Running go generate..."
	@$(GO) generate ./...

pregenerate: tidy
	@echo "Running pregenerate script..."
	@./pregenerate

# Tidy go modules
tidy:
	@echo "Running go mod tidy..."
	@$(GO) mod tidy

# Run locally
local: start_deps
	@echo "🚀 Starting notification service..."
	@$(GO) run main.go

# Migrate local database
migrate: start_deps
	@echo "📦 Running local database migration..."
	@$(GO) run localmigration/main.go
	@echo "✅ Migration completed!"

# Testing
test: start_deps clean test-unit test-integration coverage
	@echo "✅ All tests completed!"

test-unit:
	@echo "Running unit tests..."
	@$(GO) test -coverprofile=coverage-unit.out -covermode=atomic $$(go list ./... | grep -v /ittest/) || true
	@printf "📊 Unit coverage: "; $(GO) tool cover -func=coverage-unit.out | tail -1 | awk '{print $$NF}'

test-integration: start_deps
	@echo "Running integration tests..."
	@$(GO) test -coverprofile=coverage-integration.out -covermode=atomic -coverpkg=$$(go list ./... | grep -v /ittest/ | tr '\n' ',' | sed 's/,$$//') ./ittest/... || true
	@printf "📊 Integration coverage: "; $(GO) tool cover -func=coverage-integration.out | tail -1 | awk '{print $$NF}'

coverage:
	@echo "Generating combined coverage report..."
	@echo "mode: atomic" > coverage.out
	@tail -n +2 coverage-unit.out >> coverage.out 2>/dev/null || true
	@tail -n +2 coverage-integration.out >> coverage.out 2>/dev/null || true
	@$(GO) tool cover -html=coverage.out -o coverage.html
	@printf "📊 Total coverage: "; $(GO) tool cover -func=coverage.out | tail -1 | awk '{print $$NF}'
	@echo "✨ Coverage report: coverage.html"

clean:
	@echo "Cleaning build artifacts and coverage files..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage*.out coverage.html

# Integration test dependencies
COMPOSE_PROJECT=notification
COMPOSE_FILE=docker/docker-compose.yaml

start_deps:
	docker-compose -p $(COMPOSE_PROJECT) -f $(COMPOSE_FILE) up -d

stop_deps:
	docker-compose -p $(COMPOSE_PROJECT) -f $(COMPOSE_FILE) down

restart_deps:
	docker-compose -p $(COMPOSE_PROJECT) -f $(COMPOSE_FILE) down
	docker-compose -p $(COMPOSE_PROJECT) -f $(COMPOSE_FILE) up -d
