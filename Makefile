.PHONY: build clean install help

BINARY=task-cli

.DEFAULT_GOAL := help

build:
	@echo "Building $(BINARY)..."
	@go build -o $(BINARY) .
	@echo "Build complete!"

clean:
	@echo "Cleaning..."
	@rm -f $(BINARY)
	@echo "Clean complete!"

install: build
	@echo "Installing $(BINARY)..."
	@sudo cp $(BINARY) /usr/local/bin/
	@echo "Installation complete!"

test:
	@echo "Running tests..."
	@go test ./...

fmt:
	@echo "Formatting code..."
	@go fmt ./...

lint:
	@echo "Running linter..."
	@golangci-lint run || echo "golangci-lint not installed, skipping..."

help:
	@echo "Available commands:"
	@echo "  make build    - Build the project"
	@echo "  make clean    - Remove generated files"
	@echo "  make install  - Build and install to /usr/local/bin"
	@echo "  make test     - Run tests"
	@echo "  make fmt      - Format code"
	@echo "  make lint     - Run linter (if installed)"
	@echo "  make help     - Show this help message"

