# Build variables
BINARY_NAME=glimmy
BUILD_DIR=bin
CMD_DIR=cmd/glimmy
VERSION?=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS=-ldflags "-X main.version=$(VERSION) -s -w"

# Go variables
GOOS?=$(shell go env GOOS)
GOARCH?=$(shell go env GOARCH)

.PHONY: all build clean test dev run install help

## all: Default target - build the application
all: build

## build: Build the application for current platform
build:
	@echo "Building $(BINARY_NAME) v$(VERSION) for $(GOOS)/$(GOARCH)..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./$(CMD_DIR)
	@echo "Built $(BUILD_DIR)/$(BINARY_NAME)"

## dev: Compile and run
dev:
	@echo "Starting development server..."
	go run ./$(CMD_DIR)

## run: Run the built binary
run: build
	@echo "Running $(BINARY_NAME)..."
	./$(BUILD_DIR)/$(BINARY_NAME)

## test: Run all tests
test:
	@echo "Running tests..."
	go test -v -race -coverprofile=coverage.out ./...
	@echo "Tests completed"

## test-coverage: Run tests with coverage report
test-coverage: test
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

## clean: Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html
	@echo "Cleaned"

## install: Install the binary to $GOPATH/bin
install: build
	@echo "Installing $(BINARY_NAME) to $$GOPATH/bin..."
	cp $(BUILD_DIR)/$(BINARY_NAME) $$GOPATH/bin/
	@echo "Installed $(BINARY_NAME)"

## deps: Download and tidy dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy
	@echo "Dependencies updated"


## help: Show this help message
help:
	@echo "Glimmy - Homelab magic in the terminal"
	@echo ""
	@echo "Available targets:"
	@awk '/^##/ { \
		if ($$2 == "") { print "" } \
		else { \
			target = $$2; \
			sub(/:$$/, "", target); \
			desc = substr($$0, index($$0, $$3)); \
			printf "  \033[36m%-12s\033[0m %s\n", target, desc \
		} \
	}' $(MAKEFILE_LIST)
