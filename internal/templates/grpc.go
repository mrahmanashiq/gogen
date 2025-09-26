package templates

func GetGRPCTemplate() *Template {
	return &Template{
		Name:        "gRPC Service",
		Type:        "grpc",
		Description: "gRPC service with Protocol Buffers",
		Features:    []string{"gRPC server", "Protocol Buffers", "Client stub", "Interceptors"},
		Files: []TemplateFile{
			{
				Path: "go.mod",
				Content: `module {{.ModuleName}}

go 1.21

require (
	google.golang.org/grpc v1.59.0
	google.golang.org/protobuf v1.31.0
	github.com/grpc-ecosystem/go-grpc-middleware v1.4.0
	github.com/sirupsen/logrus v1.9.3
)
`,
			},
			{
				Path: "main.go",
				Content: `package main

import (
	"log"
	"net"

	"{{.ModuleName}}/internal/server"
	"{{.ModuleName}}/internal/config"
	"{{.ModuleName}}/internal/logger"

	"google.golang.org/grpc"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize logger
	logger.Init(cfg.LogLevel)

	// Create gRPC server
	s := server.New(cfg)

	// Listen on port
	lis, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	log.Printf("🚀 Starting {{.ProjectName}} gRPC server on port %s", cfg.Port)
	
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
`,
			},
			{
				Path: "proto/{{.ProjectNameLower}}/v1/{{.ProjectNameLower}}.proto",
				Content: `syntax = "proto3";

package {{.ProjectNameLower}}.v1;

option go_package = "{{.ModuleName}}/proto/{{.ProjectNameLower}}/v1;{{.ProjectNameLower}}v1";

// {{.ProjectName}} service definition
service {{.ProjectNameTitle}}Service {
  // Say hello
  rpc SayHello(HelloRequest) returns (HelloResponse);
  
  // User management
  rpc CreateUser(CreateUserRequest) returns (User);
  rpc GetUser(GetUserRequest) returns (User);
  rpc ListUsers(ListUsersRequest) returns (ListUsersResponse);
  rpc UpdateUser(UpdateUserRequest) returns (User);
  rpc DeleteUser(DeleteUserRequest) returns (DeleteUserResponse);
}

// Hello messages
message HelloRequest {
  string name = 1;
}

message HelloResponse {
  string message = 1;
  string timestamp = 2;
}

// User messages
message User {
  int32 id = 1;
  string name = 2;
  string email = 3;
  string created_at = 4;
  string updated_at = 5;
}

message CreateUserRequest {
  string name = 1;
  string email = 2;
}

message GetUserRequest {
  int32 id = 1;
}

message ListUsersRequest {
  int32 page_size = 1;
  string page_token = 2;
}

message ListUsersResponse {
  repeated User users = 1;
  string next_page_token = 2;
  int32 total_count = 3;
}

message UpdateUserRequest {
  int32 id = 1;
  string name = 2;
  string email = 3;
}

message DeleteUserRequest {
  int32 id = 1;
}

message DeleteUserResponse {
  bool success = 1;
  string message = 2;
}
`,
			},
			{
				Path: "internal/config/config.go",
				Content: `package config

import (
	"os"
)

type Config struct {
	Port     string
	LogLevel string
	Debug    bool
}

func Load() *Config {
	return &Config{
		Port:     getEnv("PORT", "50051"),
		LogLevel: getEnv("LOG_LEVEL", "info"),
		Debug:    getEnv("DEBUG", "true") == "true",
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
`,
			},
			{
				Path: "internal/logger/logger.go",
				Content: `package logger

import (
	"os"

	log "github.com/sirupsen/logrus"
)

func Init(level string) {
	// Set log level
	switch level {
	case "debug":
		log.SetLevel(log.DebugLevel)
	case "info":
		log.SetLevel(log.InfoLevel)
	case "warn":
		log.SetLevel(log.WarnLevel)
	case "error":
		log.SetLevel(log.ErrorLevel)
	default:
		log.SetLevel(log.InfoLevel)
	}

	// Set JSON formatter
	log.SetFormatter(&log.JSONFormatter{
		TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
	})

	// Set output
	log.SetOutput(os.Stdout)

	log.WithFields(log.Fields{
		"service": "{{.ProjectNameLower}}",
		"version": "1.0.0",
	}).Info("Logger initialized")
}
`,
			},
			{
				Path: "internal/server/server.go",
				Content: `package server

import (
	"{{.ModuleName}}/internal/config"
	"{{.ModuleName}}/internal/services"
	pb "{{.ModuleName}}/proto/{{.ProjectNameLower}}/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	
	grpc_middleware "github.com/grpc-ecosystem/go-grpc-middleware"
	grpc_logrus "github.com/grpc-ecosystem/go-grpc-middleware/logging/logrus"
	grpc_recovery "github.com/grpc-ecosystem/go-grpc-middleware/recovery"
	log "github.com/sirupsen/logrus"
)

func New(cfg *config.Config) *grpc.Server {
	// Create logrus entry
	logrusEntry := log.NewEntry(log.StandardLogger())

	// gRPC server options with interceptors
	opts := []grpc.ServerOption{
		grpc_middleware.WithUnaryServerChain(
			grpc_logrus.UnaryServerInterceptor(logrusEntry),
			grpc_recovery.UnaryServerInterceptor(),
		),
		grpc_middleware.WithStreamServerChain(
			grpc_logrus.StreamServerInterceptor(logrusEntry),
			grpc_recovery.StreamServerInterceptor(),
		),
	}

	// Create gRPC server
	s := grpc.NewServer(opts...)

	// Register services
	{{.ProjectNameLower}}Service := services.New{{.ProjectNameTitle}}Service()
	pb.Register{{.ProjectNameTitle}}ServiceServer(s, {{.ProjectNameLower}}Service)

	// Enable reflection for development
	if cfg.Debug {
		reflection.Register(s)
		log.Info("gRPC reflection enabled")
	}

	log.Info("gRPC server initialized")
	return s
}
`,
			},
			{
				Path: "internal/services/{{.ProjectNameLower}}.go",
				Content: `package services

import (
	"context"
	"fmt"
	"time"

	pb "{{.ModuleName}}/proto/{{.ProjectNameLower}}/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	log "github.com/sirupsen/logrus"
)

type {{.ProjectNameTitle}}Service struct {
	pb.Unimplemented{{.ProjectNameTitle}}ServiceServer
	users map[int32]*pb.User
	nextID int32
}

func New{{.ProjectNameTitle}}Service() *{{.ProjectNameTitle}}Service {
	// Initialize with some sample data
	users := map[int32]*pb.User{
		1: {
			Id:        1,
			Name:      "John Doe",
			Email:     "john@example.com",
			CreatedAt: time.Now().Format(time.RFC3339),
			UpdatedAt: time.Now().Format(time.RFC3339),
		},
		2: {
			Id:        2,
			Name:      "Jane Smith", 
			Email:     "jane@example.com",
			CreatedAt: time.Now().Format(time.RFC3339),
			UpdatedAt: time.Now().Format(time.RFC3339),
		},
	}

	return &{{.ProjectNameTitle}}Service{
		users:  users,
		nextID: 3,
	}
}

func (s *{{.ProjectNameTitle}}Service) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloResponse, error) {
	name := req.GetName()
	if name == "" {
		name = "World"
	}

	log.WithField("name", name).Info("SayHello called")

	return &pb.HelloResponse{
		Message:   fmt.Sprintf("Hello, %s! Welcome to {{.ProjectName}} gRPC service.", name),
		Timestamp: time.Now().Format(time.RFC3339),
	}, nil
}

func (s *{{.ProjectNameTitle}}Service) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.User, error) {
	if req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	if req.GetEmail() == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}

	user := &pb.User{
		Id:        s.nextID,
		Name:      req.GetName(),
		Email:     req.GetEmail(),
		CreatedAt: time.Now().Format(time.RFC3339),
		UpdatedAt: time.Now().Format(time.RFC3339),
	}

	s.users[s.nextID] = user
	s.nextID++

	log.WithFields(log.Fields{
		"user_id": user.Id,
		"name":    user.Name,
	}).Info("User created")

	return user, nil
}

func (s *{{.ProjectNameTitle}}Service) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
	user, exists := s.users[req.GetId()]
	if !exists {
		return nil, status.Error(codes.NotFound, "user not found")
	}

	log.WithField("user_id", req.GetId()).Info("User retrieved")
	return user, nil
}

func (s *{{.ProjectNameTitle}}Service) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	var users []*pb.User
	for _, user := range s.users {
		users = append(users, user)
	}

	log.WithField("count", len(users)).Info("Users listed")

	return &pb.ListUsersResponse{
		Users:      users,
		TotalCount: int32(len(users)),
	}, nil
}

func (s *{{.ProjectNameTitle}}Service) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.User, error) {
	user, exists := s.users[req.GetId()]
	if !exists {
		return nil, status.Error(codes.NotFound, "user not found")
	}

	if req.GetName() != "" {
		user.Name = req.GetName()
	}
	if req.GetEmail() != "" {
		user.Email = req.GetEmail()
	}
	user.UpdatedAt = time.Now().Format(time.RFC3339)

	s.users[req.GetId()] = user

	log.WithFields(log.Fields{
		"user_id": user.Id,
		"name":    user.Name,
	}).Info("User updated")

	return user, nil
}

func (s *{{.ProjectNameTitle}}Service) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*pb.DeleteUserResponse, error) {
	_, exists := s.users[req.GetId()]
	if !exists {
		return nil, status.Error(codes.NotFound, "user not found")
	}

	delete(s.users, req.GetId())

	log.WithField("user_id", req.GetId()).Info("User deleted")

	return &pb.DeleteUserResponse{
		Success: true,
		Message: "User deleted successfully",
	}, nil
}
`,
			},
			{
				Path: "cmd/client/main.go",
				Content: `package main

import (
	"context"
	"log"
	"time"

	pb "{{.ModuleName}}/proto/{{.ProjectNameLower}}/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Connect to server
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	// Create client
	client := pb.New{{.ProjectNameTitle}}ServiceClient(conn)

	// Set timeout
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	// Test SayHello
	log.Println("=== Testing SayHello ===")
	helloResp, err := client.SayHello(ctx, &pb.HelloRequest{
		Name: "gRPC Client",
	})
	if err != nil {
		log.Fatalf("SayHello failed: %v", err)
	}
	log.Printf("Hello Response: %s", helloResp.GetMessage())

	// Test CreateUser
	log.Println("\n=== Testing CreateUser ===")
	user, err := client.CreateUser(ctx, &pb.CreateUserRequest{
		Name:  "Alice Johnson",
		Email: "alice@example.com",
	})
	if err != nil {
		log.Fatalf("CreateUser failed: %v", err)
	}
	log.Printf("Created User: ID=%d, Name=%s, Email=%s", user.GetId(), user.GetName(), user.GetEmail())

	// Test GetUser
	log.Println("\n=== Testing GetUser ===")
	getUserResp, err := client.GetUser(ctx, &pb.GetUserRequest{
		Id: user.GetId(),
	})
	if err != nil {
		log.Fatalf("GetUser failed: %v", err)
	}
	log.Printf("Retrieved User: ID=%d, Name=%s, Email=%s", getUserResp.GetId(), getUserResp.GetName(), getUserResp.GetEmail())

	// Test ListUsers
	log.Println("\n=== Testing ListUsers ===")
	listResp, err := client.ListUsers(ctx, &pb.ListUsersRequest{})
	if err != nil {
		log.Fatalf("ListUsers failed: %v", err)
	}
	log.Printf("Total Users: %d", listResp.GetTotalCount())
	for _, u := range listResp.GetUsers() {
		log.Printf("  User: ID=%d, Name=%s, Email=%s", u.GetId(), u.GetName(), u.GetEmail())
	}

	// Test UpdateUser
	log.Println("\n=== Testing UpdateUser ===")
	updatedUser, err := client.UpdateUser(ctx, &pb.UpdateUserRequest{
		Id:    user.GetId(),
		Name:  "Alice Cooper",
		Email: "alice.cooper@example.com",
	})
	if err != nil {
		log.Fatalf("UpdateUser failed: %v", err)
	}
	log.Printf("Updated User: ID=%d, Name=%s, Email=%s", updatedUser.GetId(), updatedUser.GetName(), updatedUser.GetEmail())

	// Test DeleteUser
	log.Println("\n=== Testing DeleteUser ===")
	deleteResp, err := client.DeleteUser(ctx, &pb.DeleteUserRequest{
		Id: user.GetId(),
	})
	if err != nil {
		log.Fatalf("DeleteUser failed: %v", err)
	}
	log.Printf("Delete Response: Success=%t, Message=%s", deleteResp.GetSuccess(), deleteResp.GetMessage())

	log.Println("\n✅ All tests completed successfully!")
}
`,
			},
			{
				Path: "scripts/protoc.sh",
				Content: `#!/bin/bash

# Generate Go code from protobuf files

# Check if protoc is installed
if ! command -v protoc &> /dev/null; then
    echo "protoc is not installed. Please install Protocol Buffers compiler."
    echo "Visit: https://grpc.io/docs/protoc-installation/"
    exit 1
fi

# Check if protoc-gen-go is installed
if ! command -v protoc-gen-go &> /dev/null; then
    echo "Installing protoc-gen-go..."
    go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
fi

# Check if protoc-gen-go-grpc is installed
if ! command -v protoc-gen-go-grpc &> /dev/null; then
    echo "Installing protoc-gen-go-grpc..."
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
fi

# Create output directory
mkdir -p proto/{{.ProjectNameLower}}/v1

# Generate Go code
echo "Generating Go code from protobuf files..."
protoc \
    --go_out=. \
    --go_opt=paths=source_relative \
    --go-grpc_out=. \
    --go-grpc_opt=paths=source_relative \
    proto/{{.ProjectNameLower}}/v1/*.proto

echo "✅ Protobuf generation completed!"
`,
				Executable: true,
			},
			{
				Path: "Makefile",
				Content: `# {{.ProjectName}} Makefile

.PHONY: help build run test clean proto client

# Default target
help:
	@echo "Available targets:"
	@echo "  build    - Build the server binary"
	@echo "  run      - Run the server"
	@echo "  client   - Run the test client"
	@echo "  test     - Run tests"
	@echo "  proto    - Generate protobuf files"
	@echo "  clean    - Clean build artifacts"

# Build the server
build:
	go build -o bin/server main.go

# Build the client
build-client:
	go build -o bin/client cmd/client/main.go

# Run the server
run:
	go run main.go

# Run the test client
client:
	go run cmd/client/main.go

# Run tests
test:
	go test ./...

# Generate protobuf files
proto:
	chmod +x scripts/protoc.sh
	./scripts/protoc.sh

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f proto/{{.ProjectNameLower}}/v1/*.pb.go

# Install dependencies
deps:
	go mod tidy
	go mod download

# Docker build
docker-build:
	docker build -t {{.ProjectNameLower}}-grpc .

# Docker run
docker-run:
	docker run -p 50051:50051 {{.ProjectNameLower}}-grpc
`,
			},
			{
				Path: "Dockerfile",
				Content: `# Build stage
FROM golang:1.21-alpine AS builder

# Install protoc
RUN apk add --no-cache protobuf-dev

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Install protoc plugins
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Copy source code
COPY . .

# Generate protobuf files
RUN chmod +x scripts/protoc.sh && ./scripts/protoc.sh

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Final stage
FROM alpine:latest

# Install ca-certificates
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary
COPY --from=builder /app/main .

# Create non-root user
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

USER appuser

# Expose port
EXPOSE 50051

# Run the application
CMD ["./main"]
`,
			},
			{
				Path: ".env.example",
				Content: `# Server Configuration
PORT=50051
LOG_LEVEL=info
DEBUG=true
`,
			},
			{
				Path: "README.md",
				Content: `# {{.ProjectName}} gRPC Service

{{.Description}}

## 🚀 Features

- gRPC server with Protocol Buffers
- Structured logging with Logrus
- gRPC middleware (logging, recovery)
- Docker containerization
- Reflection support for development
- Client example code
- Comprehensive error handling

## 📋 Prerequisites

- Go 1.21 or later
- Protocol Buffers compiler (protoc)
- Docker (optional)

## 🛠️ Installation

### 1. Install Protocol Buffers

#### macOS
` + "```bash" + `
brew install protobuf
` + "```" + `

#### Ubuntu/Debian
` + "```bash" + `
sudo apt update
sudo apt install protobuf-compiler
` + "```" + `

#### Windows
Download from [Protocol Buffers releases](https://github.com/protocolbuffers/protobuf/releases)

### 2. Install Go plugins
` + "```bash" + `
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
` + "```" + `

### 3. Clone and setup
` + "```bash" + `
git clone <repository-url>
cd {{.ProjectName}}
go mod tidy
` + "```" + `

### 4. Generate protobuf files
` + "```bash" + `
make proto
# or
chmod +x scripts/protoc.sh && ./scripts/protoc.sh
` + "```" + `

## 🚀 Usage

### Start the server
` + "```bash" + `
make run
# or
go run main.go
` + "```" + `

### Test with client
` + "```bash" + `
# In another terminal
make client
# or
go run cmd/client/main.go
` + "```" + `

## 📡 gRPC Service Definition

The service provides the following RPC methods:

### {{.ProjectNameTitle}}Service

- ` + "`SayHello(HelloRequest) returns (HelloResponse)`" + ` - Simple greeting
- ` + "`CreateUser(CreateUserRequest) returns (User)`" + ` - Create a new user
- ` + "`GetUser(GetUserRequest) returns (User)`" + ` - Get user by ID
- ` + "`ListUsers(ListUsersRequest) returns (ListUsersResponse)`" + ` - List all users
- ` + "`UpdateUser(UpdateUserRequest) returns (User)`" + ` - Update user
- ` + "`DeleteUser(DeleteUserRequest) returns (DeleteUserResponse)`" + ` - Delete user

## 🧪 Testing with grpcurl

Install grpcurl:
` + "```bash" + `
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest
` + "```" + `

Test the service:
` + "```bash" + `
# List services (requires reflection)
grpcurl -plaintext localhost:50051 list

# Call SayHello
grpcurl -plaintext -d '{"name": "World"}' localhost:50051 {{.ProjectNameLower}}.v1.{{.ProjectNameTitle}}Service/SayHello

# Create a user
grpcurl -plaintext -d '{"name": "John Doe", "email": "john@example.com"}' localhost:50051 {{.ProjectNameLower}}.v1.{{.ProjectNameTitle}}Service/CreateUser

# List users
grpcurl -plaintext -d '{}' localhost:50051 {{.ProjectNameLower}}.v1.{{.ProjectNameTitle}}Service/ListUsers
` + "```" + `

## 🏗️ Project Structure

` + "```" + `
{{.ProjectName}}/
├── main.go                           # Server entry point
├── cmd/
│   └── client/                       # Test client
│       └── main.go
├── internal/
│   ├── config/                       # Configuration
│   ├── logger/                       # Logging setup
│   ├── server/                       # gRPC server setup
│   └── services/                     # Service implementations
├── proto/{{.ProjectNameLower}}/v1/              # Protocol buffer definitions
│   ├── {{.ProjectNameLower}}.proto              # Proto file
│   ├── {{.ProjectNameLower}}.pb.go              # Generated Go structs
│   └── {{.ProjectNameLower}}_grpc.pb.go         # Generated gRPC code
├── scripts/
│   └── protoc.sh                     # Protobuf generation script
├── Dockerfile                        # Docker configuration
├── Makefile                          # Build automation
├── .env.example                      # Environment variables template
├── go.mod                           # Go modules file
└── README.md                        # This file
` + "```" + `

## 🔧 Development

### Regenerate protobuf files
` + "```bash" + `
make proto
` + "```" + `

### Run tests
` + "```bash" + `
make test
` + "```" + `

### Build binaries
` + "```bash" + `
make build        # Build server
make build-client # Build client
` + "```" + `

### Docker

Build and run with Docker:
` + "```bash" + `
make docker-build
make docker-run
` + "```" + `

Or manually:
` + "```bash" + `
docker build -t {{.ProjectNameLower}}-grpc .
docker run -p 50051:50051 {{.ProjectNameLower}}-grpc
` + "```" + `

## ⚙️ Configuration

Environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| PORT | 50051 | gRPC server port |
| LOG_LEVEL | info | Log level (debug, info, warn, error) |
| DEBUG | true | Enable debug mode and reflection |

## 📚 Adding New RPC Methods

1. Update the ` + "`proto/{{.ProjectNameLower}}/v1/{{.ProjectNameLower}}.proto`" + ` file
2. Regenerate Go code: ` + "`make proto`" + `
3. Implement the method in ` + "`internal/services/{{.ProjectNameLower}}.go`" + `
4. Test with the client or grpcurl

Example:
` + "```protobuf" + `
service {{.ProjectNameTitle}}Service {
  rpc GetStatus(GetStatusRequest) returns (GetStatusResponse);
}

message GetStatusRequest {}

message GetStatusResponse {
  string status = 1;
  string version = 2;
}
` + "```" + `

## 🚀 Production Deployment

### Environment Variables
` + "```bash" + `
export PORT=50051
export LOG_LEVEL=warn
export DEBUG=false
` + "```" + `

### Kubernetes Example
` + "```yaml" + `
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.ProjectNameLower}}-grpc
spec:
  replicas: 3
  selector:
    matchLabels:
      app: {{.ProjectNameLower}}-grpc
  template:
    metadata:
      labels:
        app: {{.ProjectNameLower}}-grpc
    spec:
      containers:
      - name: {{.ProjectNameLower}}-grpc
        image: {{.ProjectNameLower}}-grpc:latest
        ports:
        - containerPort: 50051
        env:
        - name: DEBUG
          value: "false"
        - name: LOG_LEVEL
          value: "warn"
---
apiVersion: v1
kind: Service
metadata:
  name: {{.ProjectNameLower}}-grpc-service
spec:
  selector:
    app: {{.ProjectNameLower}}-grpc
  ports:
    - port: 50051
      targetPort: 50051
  type: LoadBalancer
` + "```" + `

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (` + "`git checkout -b feature/amazing-feature`" + `)
3. Commit your changes (` + "`git commit -m 'Add some amazing feature'`" + `)
4. Push to the branch (` + "`git push origin feature/amazing-feature`" + `)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
`,
			},
		},
	}
}

