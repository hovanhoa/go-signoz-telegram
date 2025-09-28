# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_NAME=webhook
BINARY_UNIX=$(BINARY_NAME)_unix
MAIN_PATH=cmd/webhook/main.go

# Default target
.PHONY: all
all: clean deps test build

# Install dependencies
.PHONY: deps
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Run the application
.PHONY: run
run:
	$(GOCMD) run $(MAIN_PATH)

# Run with live reload (requires air: go install github.com/cosmtrek/air@latest)
.PHONY: dev
dev:
	air

# Build the application
.PHONY: build
build:
	$(GOBUILD) -o bin/$(BINARY_NAME) $(MAIN_PATH)

# Build for Linux
.PHONY: build-linux
build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -o bin/$(BINARY_UNIX) $(MAIN_PATH)

# Run tests
.PHONY: test
test:
	$(GOTEST) -v ./...

# Run tests with coverage
.PHONY: test-coverage
test-coverage:
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
.PHONY: clean
clean:
	$(GOCLEAN)
	rm -rf bin/
	rm -f coverage.out coverage.html

# Format code
.PHONY: fmt
fmt:
	$(GOCMD) fmt ./...

# Lint code (requires golangci-lint: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
.PHONY: lint
lint:
	golangci-lint run

# Docker build
.PHONY: docker-build
docker-build:
	docker build -t $(BINARY_NAME) .

# Docker run
.PHONY: docker-run
docker-run:
	docker run -p 8080:8080 --env-file .env $(BINARY_NAME)

# Help
.PHONY: help
help:
	@echo "Available commands:"
	@echo "  all          - Clean, install deps, test, and build"
	@echo "  deps         - Download and tidy dependencies"
	@echo "  run          - Run the application"
	@echo "  dev          - Run with live reload (requires air)"
	@echo "  build        - Build the application"
	@echo "  build-linux  - Build for Linux"
	@echo "  test         - Run tests"
	@echo "  test-coverage- Run tests with coverage report"
	@echo "  clean        - Clean build artifacts"
	@echo "  fmt          - Format code"
	@echo "  lint         - Lint code (requires golangci-lint)"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-run   - Run Docker container"
	@echo "  help         - Show this help message"
