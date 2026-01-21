.PHONY: build run clean install test fmt vet help

# Binary name
BINARY_NAME=webscraper
# Build directory
BUILD_DIR=.
# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOFMT=$(GOCMD) fmt
GOVET=$(GOCMD) vet

# Build the application
build:
	@echo "🔨 Building..."
	$(GOBUILD) -o $(BINARY_NAME) -v

# Run the application (example)
run: build
	@echo "🚀 Running..."
	./$(BINARY_NAME) -search "laptop" -limit 5

# Clean build files
clean:
	@echo "🧹 Cleaning..."
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -rf output/

# Install dependencies
install:
	@echo "📦 Installing dependencies..."
	$(GOGET) -v -t -d ./...
	go mod tidy

# Run tests
test:
	@echo "🧪 Running tests..."
	$(GOTEST) -v ./...

# Format code
fmt:
	@echo "✨ Formatting code..."
	$(GOFMT) ./...
	gofmt -w .

# Run go vet
vet:
	@echo "🔍 Vetting code..."
	$(GOVET) ./...

# Run all checks
check: fmt vet
	@echo "✅ All checks passed"

# Build for multiple platforms
build-all:
	@echo "🔨 Building for multiple platforms..."
	GOOS=darwin GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME)-darwin-amd64
	GOOS=darwin GOARCH=arm64 $(GOBUILD) -o $(BINARY_NAME)-darwin-arm64
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME)-linux-amd64
	GOOS=windows GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME)-windows-amd64.exe

# Show help
help:
	@echo "Available commands:"
	@echo "  make build      - Build the application"
	@echo "  make run        - Build and run example"
	@echo "  make clean      - Remove build files"
	@echo "  make install    - Install dependencies"
	@echo "  make test       - Run tests"
	@echo "  make fmt        - Format code"
	@echo "  make vet        - Run go vet"
	@echo "  make check      - Run fmt and vet"
	@echo "  make build-all  - Build for all platforms"
	@echo "  make help       - Show this help"

# Default target
.DEFAULT_GOAL := help
