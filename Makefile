# Ergonnection Go Makefile

# Variables
BINARY_NAME := ergonnection
BINARY_DIR := bin
CMD_DIR := cmd/ergonnection
GO := go
GOFLAGS := -v

# Build flags for production (strip debug info)
LDFLAGS := -ldflags="-s -w"

# Default target
.PHONY: all
all: build

# Build the binary
.PHONY: build
build:
	@mkdir -p $(BINARY_DIR)
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BINARY_DIR)/$(BINARY_NAME) ./$(CMD_DIR)
	@echo "Built $(BINARY_DIR)/$(BINARY_NAME)"

# Build for development (with debug info)
.PHONY: build-dev
build-dev:
	@mkdir -p $(BINARY_DIR)
	$(GO) build $(GOFLAGS) -o $(BINARY_DIR)/$(BINARY_NAME) ./$(CMD_DIR)
	@echo "Built $(BINARY_DIR)/$(BINARY_NAME) (with debug info)"

# Run the application
.PHONY: run
run: build
	./$(BINARY_DIR)/$(BINARY_NAME)

# Run tests
.PHONY: test
test:
	$(GO) test $(GOFLAGS) ./...

# Run tests with coverage
.PHONY: test-coverage
test-coverage:
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Format code
.PHONY: fmt
fmt:
	$(GO) fmt ./...

# Lint code (requires golangci-lint)
.PHONY: lint
lint:
	golangci-lint run ./...

# Tidy dependencies
.PHONY: tidy
tidy:
	$(GO) mod tidy

# Download dependencies
.PHONY: deps
deps:
	$(GO) mod download

# Clean build artifacts
.PHONY: clean
clean:
	rm -rf $(BINARY_DIR)
	rm -f coverage.out coverage.html
	@echo "Cleaned build artifacts"

# Docker build
.PHONY: docker-build
docker-build:
	docker build -t $(BINARY_NAME):latest .

# Docker run
.PHONY: docker-run
docker-run:
	docker-compose up

# Docker clean
.PHONY: docker-clean
docker-clean:
	docker-compose down
	docker rmi $(BINARY_NAME):latest 2>/dev/null || true

# Show help
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  build          - Build the production binary"
	@echo "  build-dev      - Build with debug info"
	@echo "  run            - Build and run"
	@echo "  test           - Run tests"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  fmt            - Format code"
	@echo "  lint           - Lint code (requires golangci-lint)"
	@echo "  tidy           - Tidy go.mod"
	@echo "  deps           - Download dependencies"
	@echo "  clean          - Remove build artifacts"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-run     - Run with docker-compose"
	@echo "  docker-clean   - Clean Docker resources"
	@echo "  help           - Show this help"


