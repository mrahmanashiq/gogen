# GoGen Makefile

.PHONY: help build run test clean fmt lint install

# Default target
help:
	@echo "Available targets:"
	@echo "  build        - Build the DevStream binary"
	@echo "  run          - Run DevStream"
	@echo "  test         - Run tests"
	@echo "  test-cover   - Run tests with coverage"
	@echo "  clean        - Clean build artifacts"
	@echo "  fmt          - Format Go code"
	@echo "  lint         - Run linter"
	@echo "  install      - Install GoGen globally"
	@echo "  build-all    - Build for multiple platforms"

# Build the application
build:
	go build -o bin/gogen .

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 go build -o bin/gogen-linux-amd64 .
	GOOS=windows GOARCH=amd64 go build -o bin/gogen-windows-amd64.exe .
	GOOS=darwin GOARCH=amd64 go build -o bin/gogen-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build -o bin/gogen-darwin-arm64 .

# Run the application
run:
	go run main.go

# Run tests
test:
	go test ./...

# Run tests with coverage
test-cover:
	go test -cover ./...
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html
	go clean

# Format Go code
fmt:
	go fmt ./...

# Run linter (requires golangci-lint)
lint:
	golangci-lint run

# Install GoGen globally
install: build
	sudo cp bin/gogen /usr/local/bin/

# Install development tools
dev-tools:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Generate a sample project for testing
test-web:
	mkdir -p examples
	./bin/gogen generate examples/sample-web --template web --interactive=false --force

test-cli:
	mkdir -p examples  
	./bin/gogen generate examples/sample-cli --template cli --interactive=false --force

# Run integration tests
integration-test: build test-web test-cli
	cd examples/sample-web && go mod tidy && go build
	cd examples/sample-cli && go mod tidy && go build
	rm -rf examples/

# Install dependencies
deps:
	go mod tidy
	go mod download
