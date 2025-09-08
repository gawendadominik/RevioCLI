.PHONY: dev build build-all run docker-build docker-run clean help shell test

# Default target
help:
	@echo "Available targets:"
	@echo "  dev          - Start development environment with Docker Compose"
	@echo "  shell        - Open shell in development container"
	@echo "  build        - Build revio binary for current platform"
	@echo "  build-all    - Build revio binaries for all platforms in dist/"
	@echo "  run          - Run revio binary"
	@echo "  test         - Run tests in Docker container"
	@echo "  clean        - Clean build artifacts and containers"
	@echo "  help         - Show this help message"

# Start development environment
dev:
	docker compose up -d revio-dev
	@echo "Development environment started. Use 'make shell' to enter the container."

# Open shell in development container
shell:
	docker compose exec revio-dev bash

# Build for current platform
build:
	docker compose exec revio-dev go build -o revio ./cmd/main.go
	@echo "Binary built successfully!"

# Build for all platforms
build-all:
	docker compose exec revio-dev chmod +x build.sh
	docker compose exec revio-dev ./build.sh

# Run revio
run: build
	./revio

# Run tests
test:
	docker compose exec revio-dev go test ./...

# Clean build artifacts and containers
clean:
	docker compose down
	docker compose rm -f
	rm -f revio
	rm -rf dist/
	docker rmi revio-cli_revio-dev revio-cli_revio-build 2>/dev/null || true
