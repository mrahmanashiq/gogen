package templates

// GetCommonMakefile returns a Makefile template that can be used across projects
func GetCommonMakefile(projectType string) TemplateFile {
	content := `# {{.ProjectName}} Makefile

.PHONY: help build run test clean fmt lint

# Default target
help:
	@echo "Available targets:"
	@echo "  build    - Build the application"
	@echo "  run      - Run the application"
	@echo "  test     - Run tests"
	@echo "  clean    - Clean build artifacts"
	@echo "  fmt      - Format Go code"
	@echo "  lint     - Run linter"
	@echo "  deps     - Install dependencies"

# Build the application
build:
	go build -o bin/{{.ProjectNameLower}} ./...

# Run the application
run:`

	if projectType == "cli" {
		content += `
	go run main.go`
	} else if projectType == "web" || projectType == "microservice" {
		content += `
	go run main.go`
	} else if projectType == "grpc" {
		content += `
	go run main.go`
	} else {
		content += `
	go run ./examples/basic/main.go`
	}

	content += `

# Run tests
test:
	go test ./...

# Run tests with coverage
test-coverage:
	go test -cover ./...

# Clean build artifacts
clean:
	rm -rf bin/
	go clean

# Format Go code
fmt:
	go fmt ./...

# Run linter (requires golangci-lint)
lint:
	golangci-lint run

# Install dependencies
deps:
	go mod tidy
	go mod download

# Install development tools
dev-tools:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Docker targets
docker-build:
	docker build -t {{.ProjectNameLower}} .

docker-run:
	docker run -p 8080:8080 {{.ProjectNameLower}}
`

	return TemplateFile{
		Path:    "Makefile",
		Content: content,
	}
}

// GetCommonDockerfile returns a Dockerfile template
func GetCommonDockerfile(projectType string) TemplateFile {
	content := `# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install git (needed for go mod download)
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/main .

# Create non-root user
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

USER appuser

# Expose port`

	if projectType == "web" || projectType == "microservice" {
		content += `
EXPOSE 8080`
	} else if projectType == "grpc" {
		content += `
EXPOSE 50051`
	} else {
		content += `
EXPOSE 8080`
	}

	if projectType == "web" || projectType == "microservice" {
		content += `

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1`
	}

	content += `

# Run the application
CMD ["./main"]
`

	return TemplateFile{
		Path:    "Dockerfile",
		Content: content,
	}
}

// GetGitHubActions returns GitHub Actions CI/CD workflow
func GetGitHubActions() TemplateFile {
	return TemplateFile{
		Path: ".github/workflows/ci.yml",
		Content: `name: CI

on:
  push:
    branches: [ main, develop ]
  pull_request:
    branches: [ main ]

jobs:
  test:
    runs-on: ubuntu-latest
    
    strategy:
      matrix:
        go-version: [1.20, 1.21]

    steps:
    - uses: actions/checkout@v4

    - name: Set up Go
      uses: actions/setup-go@v4
      with:
        go-version: ${{ matrix.go-version }}

    - name: Cache Go modules
      uses: actions/cache@v3
      with:
        path: ~/go/pkg/mod
        key: ${{ runner.os }}-go-${{ hashFiles('**/go.sum') }}
        restore-keys: |
          ${{ runner.os }}-go-

    - name: Download dependencies
      run: go mod download

    - name: Run tests
      run: go test -v ./...

    - name: Run tests with race condition detection
      run: go test -race -short ./...

    - name: Run tests with coverage
      run: go test -coverprofile=coverage.out ./...

    - name: Upload coverage to Codecov
      uses: codecov/codecov-action@v3
      with:
        file: ./coverage.out

  lint:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v4
    
    - name: Set up Go
      uses: actions/setup-go@v4
      with:
        go-version: 1.21

    - name: golangci-lint
      uses: golangci/golangci-lint-action@v3
      with:
        version: latest

  build:
    runs-on: ubuntu-latest
    needs: [test, lint]
    
    steps:
    - uses: actions/checkout@v4

    - name: Set up Go
      uses: actions/setup-go@v4
      with:
        go-version: 1.21

    - name: Build
      run: go build -v ./...

    - name: Build for multiple platforms
      run: |
        GOOS=linux GOARCH=amd64 go build -o {{.ProjectNameLower}}-linux-amd64 .
        GOOS=windows GOARCH=amd64 go build -o {{.ProjectNameLower}}-windows-amd64.exe .
        GOOS=darwin GOARCH=amd64 go build -o {{.ProjectNameLower}}-darwin-amd64 .

    - name: Upload artifacts
      uses: actions/upload-artifact@v3
      with:
        name: binaries
        path: |
          {{.ProjectNameLower}}-*

  docker:
    runs-on: ubuntu-latest
    needs: [test, lint]
    if: github.ref == 'refs/heads/main'
    
    steps:
    - uses: actions/checkout@v4

    - name: Set up Docker Buildx
      uses: docker/setup-buildx-action@v3

    - name: Log in to Docker Hub
      uses: docker/login-action@v3
      with:
        username: ${{ secrets.DOCKER_USERNAME }}
        password: ${{ secrets.DOCKER_PASSWORD }}

    - name: Extract metadata
      id: meta
      uses: docker/metadata-action@v5
      with:
        images: ${{ secrets.DOCKER_USERNAME }}/{{.ProjectNameLower}}

    - name: Build and push
      uses: docker/build-push-action@v5
      with:
        context: .
        push: true
        tags: ${{ steps.meta.outputs.tags }}
        labels: ${{ steps.meta.outputs.labels }}
`,
	}
}

// GetGitIgnore returns a .gitignore file for Go projects
func GetGitIgnore() TemplateFile {
	return TemplateFile{
		Path: ".gitignore",
		Content: `# Binaries for programs and plugins
*.exe
*.exe~
*.dll
*.so
*.dylib

# Test binary, built with ` + "`go test -c`" + `
*.test

# Output of the go coverage tool
*.out
coverage.txt

# Dependency directories
vendor/

# Go workspace file
go.work

# IDE files
.vscode/
.idea/
*.swp
*.swo
*~

# OS generated files
.DS_Store
.DS_Store?
._*
.Spotlight-V100
.Trashes
ehthumbs.db
Thumbs.db

# Local environment files
.env
.env.local
.env.production

# Build artifacts
bin/
dist/
build/

# Logs
*.log
logs/

# Temporary files
tmp/
temp/

# Database files
*.db
*.sqlite

# Config files with secrets
config.yaml
config.json
!config.example.yaml
!config.example.json
`,
	}
}

// GetEditorConfig returns an .editorconfig file
func GetEditorConfig() TemplateFile {
	return TemplateFile{
		Path: ".editorconfig",
		Content: `root = true

[*]
charset = utf-8
end_of_line = lf
insert_final_newline = true
trim_trailing_whitespace = true
indent_style = space
indent_size = 2

[*.go]
indent_style = tab
indent_size = 4

[*.{yaml,yml}]
indent_size = 2

[*.{json,js,ts}]
indent_size = 2

[Makefile]
indent_style = tab
`,
	}
}

// GetLicense returns an MIT license file
func GetLicense() TemplateFile {
	return TemplateFile{
		Path: "LICENSE",
		Content: `MIT License

Copyright (c) 2024 {{.Author}}

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
`,
	}
}

