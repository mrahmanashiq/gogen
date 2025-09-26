package templates

func GetMicroserviceTemplate() *Template {
	return &Template{
		Name:        "Microservice",
		Type:        "microservice",
		Description: "Microservice with Docker and health checks",
		Features:    []string{"Docker", "Health endpoints", "Metrics", "Logging"},
		Files: []TemplateFile{
			{
				Path: "go.mod",
				Content: `module {{.ModuleName}}

go 1.21

require (
	github.com/gin-gonic/gin v1.9.1
	github.com/prometheus/client_golang v1.17.0
	github.com/sirupsen/logrus v1.9.3
	github.com/joho/godotenv v1.5.1
)
`,
			},
			{
				Path: "main.go",
				Content: `package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"{{.ModuleName}}/internal/api"
	"{{.ModuleName}}/internal/config"
	"{{.ModuleName}}/internal/logger"
	"{{.ModuleName}}/internal/metrics"

	"github.com/joho/godotenv"
	log "github.com/sirupsen/logrus"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Info("No .env file found")
	}

	// Load configuration
	cfg := config.Load()

	// Initialize logger
	logger.Init(cfg.LogLevel, cfg.LogFormat)

	// Initialize metrics
	metrics.Init()

	// Initialize API server
	server := api.NewServer(cfg)

	// Start server in a goroutine
	go func() {
		log.WithField("port", cfg.Port).Info("🚀 Starting {{.ProjectName}} microservice")
		if err := server.Start(); err != nil && err != http.ErrServerClosed {
			log.WithError(err).Fatal("Failed to start server")
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("🛑 Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.WithError(err).Error("Server forced to shutdown")
	}

	log.Info("✅ Server exited")
}
`,
			},
			{
				Path: "internal/config/config.go",
				Content: `package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port        string
	Environment string
	LogLevel    string
	LogFormat   string
	Debug       bool
	
	// Service info
	ServiceName    string
	ServiceVersion string
	
	// Monitoring
	MetricsPort string
}

func Load() *Config {
	return &Config{
		Port:           getEnv("PORT", "8080"),
		Environment:    getEnv("ENVIRONMENT", "development"),
		LogLevel:       getEnv("LOG_LEVEL", "info"),
		LogFormat:      getEnv("LOG_FORMAT", "json"),
		Debug:          getEnvBool("DEBUG", true),
		ServiceName:    getEnv("SERVICE_NAME", "{{.ProjectNameLower}}"),
		ServiceVersion: getEnv("SERVICE_VERSION", "1.0.0"),
		MetricsPort:    getEnv("METRICS_PORT", "9090"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseBool(value); err == nil {
			return parsed
		}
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

func Init(level, format string) {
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

	// Set log format
	switch format {
	case "json":
		log.SetFormatter(&log.JSONFormatter{
			TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
		})
	case "text":
		log.SetFormatter(&log.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
		})
	default:
		log.SetFormatter(&log.JSONFormatter{})
	}

	// Set output
	log.SetOutput(os.Stdout)

	// Add default fields
	log.WithFields(log.Fields{
		"service": "{{.ProjectNameLower}}",
		"version": "1.0.0",
	}).Info("Logger initialized")
}
`,
			},
			{
				Path: "internal/metrics/metrics.go",
				Content: `package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// HTTP metrics
	HTTPRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "endpoint", "status"},
	)

	HTTPRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint"},
	)

	// Business metrics
	OperationsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "operations_total",
			Help: "Total number of operations performed",
		},
		[]string{"operation", "status"},
	)

	ActiveConnections = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "active_connections",
			Help: "Number of active connections",
		},
	)
)

func Init() {
	// Initialize metrics with default values
	ActiveConnections.Set(0)
}
`,
			},
			{
				Path: "internal/api/server.go",
				Content: `package api

import (
	"context"
	"net/http"
	"time"

	"{{.ModuleName}}/internal/config"
	"{{.ModuleName}}/internal/api/handlers"
	"{{.ModuleName}}/internal/api/middleware"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Server struct {
	config     *config.Config
	router     *gin.Engine
	httpServer *http.Server
}

func NewServer(cfg *config.Config) *Server {
	// Set gin mode
	if !cfg.Debug {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	
	// Add middleware
	router.Use(middleware.Logger())
	router.Use(middleware.Recovery())
	router.Use(middleware.CORS())
	router.Use(middleware.Metrics())

	server := &Server{
		config: cfg,
		router: router,
	}

	server.setupRoutes()
	server.setupMetricsServer()
	
	server.httpServer = &http.Server{
		Addr:           ":" + cfg.Port,
		Handler:        router,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	return server
}

func (s *Server) setupRoutes() {
	// Health and readiness checks
	s.router.GET("/health", handlers.HealthCheck)
	s.router.GET("/ready", handlers.ReadinessCheck)
	
	// Service info
	s.router.GET("/info", handlers.ServiceInfo(s.config))

	// API v1 routes
	v1 := s.router.Group("/api/v1")
	{
		v1.GET("/hello", handlers.HelloWorld)
		v1.GET("/users", handlers.GetUsers)
		v1.POST("/users", handlers.CreateUser)
		v1.GET("/users/:id", handlers.GetUser)
		v1.PUT("/users/:id", handlers.UpdateUser)
		v1.DELETE("/users/:id", handlers.DeleteUser)
	}
}

func (s *Server) setupMetricsServer() {
	// Separate metrics server on different port
	metricsRouter := gin.New()
	metricsRouter.GET("/metrics", gin.WrapH(promhttp.Handler()))
	
	go func() {
		metricsServer := &http.Server{
			Addr:    ":" + s.config.MetricsPort,
			Handler: metricsRouter,
		}
		metricsServer.ListenAndServe()
	}()
}

func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}
`,
			},
			{
				Path: "internal/api/handlers/health.go",
				Content: `package handlers

import (
	"net/http"
	"time"

	"{{.ModuleName}}/internal/config"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func HealthCheck(c *gin.Context) {
	log.Debug("Health check requested")
	
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().UTC(),
		"service":   "{{.ProjectName}}",
	})
}

func ReadinessCheck(c *gin.Context) {
	log.Debug("Readiness check requested")
	
	// Add actual readiness checks here (database, external services, etc.)
	ready := true
	
	if ready {
		c.JSON(http.StatusOK, gin.H{
			"status":    "ready",
			"timestamp": time.Now().UTC(),
			"service":   "{{.ProjectName}}",
		})
	} else {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":    "not ready",
			"timestamp": time.Now().UTC(),
			"service":   "{{.ProjectName}}",
		})
	}
}

func ServiceInfo(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"service": gin.H{
				"name":        cfg.ServiceName,
				"version":     cfg.ServiceVersion,
				"environment": cfg.Environment,
				"uptime":      time.Since(time.Now()).String(), // This should be calculated from start time
			},
			"build": gin.H{
				"timestamp": "{{.Timestamp}}",
				"commit":    "{{.GitCommit}}",
			},
		})
	}
}
`,
			},
			{
				Path: "internal/api/handlers/users.go",
				Content: `package handlers

import (
	"net/http"
	"strconv"

	"{{.ModuleName}}/internal/metrics"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

type User struct {
	ID    int    ` + "`" + `json:"id"` + "`" + `
	Name  string ` + "`" + `json:"name"` + "`" + `
	Email string ` + "`" + `json:"email"` + "`" + `
}

// In-memory storage for demo purposes
var users = []User{
	{ID: 1, Name: "John Doe", Email: "john@example.com"},
	{ID: 2, Name: "Jane Smith", Email: "jane@example.com"},
}

func HelloWorld(c *gin.Context) {
	log.Info("Hello endpoint called")
	metrics.OperationsTotal.WithLabelValues("hello", "success").Inc()
	
	c.JSON(http.StatusOK, gin.H{
		"message": "Hello from {{.ProjectName}} microservice!",
		"version": "1.0.0",
	})
}

func GetUsers(c *gin.Context) {
	log.WithField("count", len(users)).Info("Getting all users")
	metrics.OperationsTotal.WithLabelValues("get_users", "success").Inc()
	
	c.JSON(http.StatusOK, gin.H{
		"users": users,
		"total": len(users),
	})
}

func GetUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		log.WithField("id", idParam).Warn("Invalid user ID")
		metrics.OperationsTotal.WithLabelValues("get_user", "error").Inc()
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	for _, user := range users {
		if user.ID == id {
			log.WithField("user_id", id).Info("User found")
			metrics.OperationsTotal.WithLabelValues("get_user", "success").Inc()
			c.JSON(http.StatusOK, user)
			return
		}
	}

	log.WithField("user_id", id).Warn("User not found")
	metrics.OperationsTotal.WithLabelValues("get_user", "not_found").Inc()
	c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
}

func CreateUser(c *gin.Context) {
	var newUser User
	if err := c.ShouldBindJSON(&newUser); err != nil {
		log.WithError(err).Warn("Invalid user data")
		metrics.OperationsTotal.WithLabelValues("create_user", "error").Inc()
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate new ID
	newUser.ID = len(users) + 1
	users = append(users, newUser)

	log.WithFields(log.Fields{
		"user_id": newUser.ID,
		"name":    newUser.Name,
	}).Info("User created")
	metrics.OperationsTotal.WithLabelValues("create_user", "success").Inc()

	c.JSON(http.StatusCreated, newUser)
}

func UpdateUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		log.WithField("id", idParam).Warn("Invalid user ID for update")
		metrics.OperationsTotal.WithLabelValues("update_user", "error").Inc()
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var updatedUser User
	if err := c.ShouldBindJSON(&updatedUser); err != nil {
		log.WithError(err).Warn("Invalid user data for update")
		metrics.OperationsTotal.WithLabelValues("update_user", "error").Inc()
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for i, user := range users {
		if user.ID == id {
			updatedUser.ID = id
			users[i] = updatedUser
			
			log.WithFields(log.Fields{
				"user_id": id,
				"name":    updatedUser.Name,
			}).Info("User updated")
			metrics.OperationsTotal.WithLabelValues("update_user", "success").Inc()
			
			c.JSON(http.StatusOK, updatedUser)
			return
		}
	}

	log.WithField("user_id", id).Warn("User not found for update")
	metrics.OperationsTotal.WithLabelValues("update_user", "not_found").Inc()
	c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
}

func DeleteUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		log.WithField("id", idParam).Warn("Invalid user ID for deletion")
		metrics.OperationsTotal.WithLabelValues("delete_user", "error").Inc()
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	for i, user := range users {
		if user.ID == id {
			users = append(users[:i], users[i+1:]...)
			
			log.WithField("user_id", id).Info("User deleted")
			metrics.OperationsTotal.WithLabelValues("delete_user", "success").Inc()
			
			c.JSON(http.StatusOK, gin.H{"message": "User deleted successfully"})
			return
		}
	}

	log.WithField("user_id", id).Warn("User not found for deletion")
	metrics.OperationsTotal.WithLabelValues("delete_user", "not_found").Inc()
	c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
}
`,
			},
			{
				Path: "internal/api/middleware/middleware.go",
				Content: `package middleware

import (
	"time"

	"{{.ModuleName}}/internal/metrics"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func Logger() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		log.WithFields(log.Fields{
			"client_ip":   param.ClientIP,
			"timestamp":   param.TimeStamp.Format(time.RFC3339),
			"method":      param.Method,
			"path":        param.Path,
			"status_code": param.StatusCode,
			"latency":     param.Latency,
			"user_agent":  param.Request.UserAgent(),
		}).Info("HTTP request")
		return ""
	})
}

func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		log.WithField("error", recovered).Error("Panic recovered")
		c.AbortWithStatus(500)
	})
}

func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Header("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

func Metrics() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		duration := time.Since(start)
		status := c.Writer.Status()

		metrics.HTTPRequestsTotal.WithLabelValues(
			c.Request.Method,
			c.FullPath(),
			string(rune(status)),
		).Inc()

		metrics.HTTPRequestDuration.WithLabelValues(
			c.Request.Method,
			c.FullPath(),
		).Observe(duration.Seconds())
	}
}
`,
			},
			{
				Path: "Dockerfile",
				Content: `# Build stage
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

# Expose port
EXPOSE 8080 9090

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the application
CMD ["./main"]
`,
			},
			{
				Path: "docker-compose.yml",
				Content: `version: '3.8'

services:
  {{.ProjectNameLower}}:
    build: .
    ports:
      - "8080:8080"  # Main service
      - "9090:9090"  # Metrics
    environment:
      - PORT=8080
      - METRICS_PORT=9090
      - ENVIRONMENT=docker
      - LOG_LEVEL=info
      - LOG_FORMAT=json
      - DEBUG=false
    volumes:
      - ./.env:/root/.env:ro
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:8080/health"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 40s

  # Optional: Add monitoring stack
  prometheus:
    image: prom/prometheus:latest
    ports:
      - "9091:9090"
    volumes:
      - ./monitoring/prometheus.yml:/etc/prometheus/prometheus.yml:ro
    command:
      - '--config.file=/etc/prometheus/prometheus.yml'
      - '--storage.tsdb.path=/prometheus'
      - '--web.console.libraries=/etc/prometheus/console_libraries'
      - '--web.console.templates=/etc/prometheus/consoles'
      - '--web.enable-lifecycle'
    depends_on:
      - {{.ProjectNameLower}}

  grafana:
    image: grafana/grafana:latest
    ports:
      - "3000:3000"
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=admin
    volumes:
      - grafana-storage:/var/lib/grafana
    depends_on:
      - prometheus

volumes:
  grafana-storage:
`,
			},
			{
				Path: "monitoring/prometheus.yml",
				Content: `global:
  scrape_interval: 15s

scrape_configs:
  - job_name: '{{.ProjectNameLower}}'
    static_configs:
      - targets: ['{{.ProjectNameLower}}:9090']
    scrape_interval: 5s
    metrics_path: /metrics
`,
			},
			{
				Path: ".env.example",
				Content: `# Server Configuration
PORT=8080
METRICS_PORT=9090
ENVIRONMENT=development
LOG_LEVEL=info
LOG_FORMAT=json
DEBUG=true

# Service Information
SERVICE_NAME={{.ProjectNameLower}}
SERVICE_VERSION=1.0.0
`,
			},
			{
				Path: "README.md",
				Content: `# {{.ProjectName}} Microservice

{{.Description}}

## 🚀 Features

- RESTful API with Gin framework
- Prometheus metrics integration
- Structured logging with Logrus
- Docker containerization
- Health and readiness checks
- Graceful shutdown
- CORS middleware
- Request/response logging
- Monitoring with Prometheus and Grafana

## 📋 Prerequisites

- Go 1.21 or later
- Docker and Docker Compose (optional)

## 🛠️ Installation

### Local Development

1. Clone the repository:
` + "```bash" + `
git clone <repository-url>
cd {{.ProjectName}}
` + "```" + `

2. Install dependencies:
` + "```bash" + `
go mod tidy
` + "```" + `

3. Copy environment file:
` + "```bash" + `
cp .env.example .env
` + "```" + `

4. Run the application:
` + "```bash" + `
go run main.go
` + "```" + `

### Docker Deployment

1. Build and run with Docker Compose:
` + "```bash" + `
docker-compose up --build
` + "```" + `

2. Or build and run Docker container manually:
` + "```bash" + `
docker build -t {{.ProjectNameLower}} .
docker run -p 8080:8080 -p 9090:9090 {{.ProjectNameLower}}
` + "```" + `

## 📡 API Endpoints

### Health and Monitoring
- ` + "`GET /health`" + ` - Health check
- ` + "`GET /ready`" + ` - Readiness check
- ` + "`GET /info`" + ` - Service information
- ` + "`GET /metrics`" + ` - Prometheus metrics (port 9090)

### Users API
- ` + "`GET /api/v1/hello`" + ` - Hello world endpoint
- ` + "`GET /api/v1/users`" + ` - Get all users
- ` + "`POST /api/v1/users`" + ` - Create a new user
- ` + "`GET /api/v1/users/:id`" + ` - Get user by ID
- ` + "`PUT /api/v1/users/:id`" + ` - Update user by ID
- ` + "`DELETE /api/v1/users/:id`" + ` - Delete user by ID

## 📊 Monitoring

### Metrics

The service exposes Prometheus metrics on port 9090:

- ` + "`http_requests_total`" + ` - Total HTTP requests by method, endpoint, and status
- ` + "`http_request_duration_seconds`" + ` - HTTP request duration histogram
- ` + "`operations_total`" + ` - Business operations counter
- ` + "`active_connections`" + ` - Current active connections

### Grafana Dashboard

When using Docker Compose, Grafana is available at http://localhost:3000
- Username: admin
- Password: admin

### Health Checks

The service provides comprehensive health checks:

` + "```bash" + `
# Health check
curl http://localhost:8080/health

# Readiness check
curl http://localhost:8080/ready

# Service info
curl http://localhost:8080/info
` + "```" + `

## 🧪 Testing

Run the test suite:

` + "```bash" + `
go test ./...
` + "```" + `

Run tests with coverage:

` + "```bash" + `
go test -cover ./...
` + "```" + `

## 🏗️ Project Structure

` + "```" + `
{{.ProjectName}}/
├── main.go                           # Application entry point
├── internal/
│   ├── api/                         # API layer
│   │   ├── handlers/                # HTTP handlers
│   │   ├── middleware/              # HTTP middleware
│   │   └── server.go                # Server setup
│   ├── config/                      # Configuration
│   ├── logger/                      # Logging setup
│   └── metrics/                     # Prometheus metrics
├── monitoring/                      # Monitoring configuration
│   └── prometheus.yml               # Prometheus config
├── Dockerfile                       # Docker configuration
├── docker-compose.yml              # Docker Compose setup
├── .env.example                     # Environment variables template
├── go.mod                          # Go modules file
└── README.md                       # Project documentation
` + "```" + `

## ⚙️ Configuration

Environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| PORT | 8080 | Main server port |
| METRICS_PORT | 9090 | Metrics server port |
| ENVIRONMENT | development | Environment name |
| LOG_LEVEL | info | Log level (debug, info, warn, error) |
| LOG_FORMAT | json | Log format (json, text) |
| DEBUG | true | Enable debug mode |
| SERVICE_NAME | {{.ProjectNameLower}} | Service name |
| SERVICE_VERSION | 1.0.0 | Service version |

## 🚀 Deployment

### Production Deployment

1. Build the Docker image:
` + "```bash" + `
docker build -t {{.ProjectNameLower}}:latest .
` + "```" + `

2. Run in production mode:
` + "```bash" + `
docker run -d \
  --name {{.ProjectNameLower}} \
  -p 8080:8080 \
  -p 9090:9090 \
  -e ENVIRONMENT=production \
  -e DEBUG=false \
  -e LOG_LEVEL=warn \
  {{.ProjectNameLower}}:latest
` + "```" + `

### Kubernetes Deployment

Example Kubernetes deployment (create ` + "`k8s.yaml`" + `):

` + "```yaml" + `
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.ProjectNameLower}}
spec:
  replicas: 3
  selector:
    matchLabels:
      app: {{.ProjectNameLower}}
  template:
    metadata:
      labels:
        app: {{.ProjectNameLower}}
    spec:
      containers:
      - name: {{.ProjectNameLower}}
        image: {{.ProjectNameLower}}:latest
        ports:
        - containerPort: 8080
        - containerPort: 9090
        env:
        - name: ENVIRONMENT
          value: "production"
        - name: DEBUG
          value: "false"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
---
apiVersion: v1
kind: Service
metadata:
  name: {{.ProjectNameLower}}-service
spec:
  selector:
    app: {{.ProjectNameLower}}
  ports:
    - name: http
      port: 80
      targetPort: 8080
    - name: metrics
      port: 9090
      targetPort: 9090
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

