package templates

func GetWebServiceTemplate() *Template {
	return &Template{
		Name:        "Web Service",
		Type:        "web",
		Description: "RESTful web service with Gin framework",
		Features:    []string{"Gin router", "Middleware", "API endpoints", "JSON responses"},
		Files: append([]TemplateFile{
			{
				Path: "go.mod",
				Content: `module {{.ModuleName}}

go 1.21

require (
	github.com/gin-gonic/gin v1.9.1
	github.com/joho/godotenv v1.5.1
)
`,
			},
			{
				Path: "main.go",
				Content: `package main

import (
	"log"
	"os"

	"{{.ModuleName}}/internal/api"
	"{{.ModuleName}}/internal/config"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Load configuration
	cfg := config.Load()

	// Initialize API server
	server := api.NewServer(cfg)

	// Start server
	log.Printf("🚀 Starting server on port %s", cfg.Port)
	if err := server.Start(); err != nil {
		log.Fatal("Failed to start server:", err)
	}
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
	Port        string
	Environment string
	Debug       bool
}

func Load() *Config {
	return &Config{
		Port:        getEnv("PORT", "8080"),
		Environment: getEnv("ENVIRONMENT", "development"),
		Debug:       getEnv("DEBUG", "true") == "true",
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
				Path: "internal/api/server.go",
				Content: `package api

import (
	"{{.ModuleName}}/internal/config"
	"{{.ModuleName}}/internal/api/handlers"
	"{{.ModuleName}}/internal/api/middleware"

	"github.com/gin-gonic/gin"
)

type Server struct {
	config *config.Config
	router *gin.Engine
}

func NewServer(cfg *config.Config) *Server {
	// Set gin mode
	if !cfg.Debug {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	
	// Add middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.CORS())

	server := &Server{
		config: cfg,
		router: router,
	}

	server.setupRoutes()
	return server
}

func (s *Server) setupRoutes() {
	// Health check
	s.router.GET("/health", handlers.HealthCheck)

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

func (s *Server) Start() error {
	return s.router.Run(":" + s.config.Port)
}
`,
			},
			{
				Path: "internal/api/handlers/health.go",
				Content: `package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().UTC(),
		"service":   "{{.ProjectName}}",
	})
}
`,
			},
			{
				Path: "internal/api/handlers/users.go",
				Content: `package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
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
	c.JSON(http.StatusOK, gin.H{
		"message": "Hello from {{.ProjectName}}!",
		"version": "1.0.0",
	})
}

func GetUsers(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"users": users,
		"total": len(users),
	})
}

func GetUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	for _, user := range users {
		if user.ID == id {
			c.JSON(http.StatusOK, user)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
}

func CreateUser(c *gin.Context) {
	var newUser User
	if err := c.ShouldBindJSON(&newUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate new ID
	newUser.ID = len(users) + 1
	users = append(users, newUser)

	c.JSON(http.StatusCreated, newUser)
}

func UpdateUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var updatedUser User
	if err := c.ShouldBindJSON(&updatedUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for i, user := range users {
		if user.ID == id {
			updatedUser.ID = id
			users[i] = updatedUser
			c.JSON(http.StatusOK, updatedUser)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
}

func DeleteUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	for i, user := range users {
		if user.ID == id {
			users = append(users[:i], users[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"message": "User deleted successfully"})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
}
`,
			},
			{
				Path: "internal/api/middleware/cors.go",
				Content: `package middleware

import (
	"github.com/gin-gonic/gin"
)

func CORS() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Header("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})
}
`,
			},
			{
				Path: ".env.example",
				Content: `# Server Configuration
PORT=8080
ENVIRONMENT=development
DEBUG=true

# Database Configuration (example)
# DB_HOST=localhost
# DB_PORT=5432
# DB_NAME={{.ProjectNameLower}}
# DB_USER=postgres
# DB_PASSWORD=password

# JWT Configuration (example)
# JWT_SECRET=your-secret-key
`,
			},
			{
				Path: "README.md",
				Content: `# {{.ProjectName}}

{{.Description}}

## 🚀 Features

- RESTful API with Gin framework
- Clean architecture structure
- Environment-based configuration
- CORS middleware
- Health check endpoint
- User CRUD operations (example)

## 📋 Prerequisites

- Go 1.21 or later
- Git

## 🛠️ Installation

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

## 📡 API Endpoints

### Health Check
- ` + "`GET /health`" + ` - Service health check

### Users API
- ` + "`GET /api/v1/hello`" + ` - Hello world endpoint
- ` + "`GET /api/v1/users`" + ` - Get all users
- ` + "`POST /api/v1/users`" + ` - Create a new user
- ` + "`GET /api/v1/users/:id`" + ` - Get user by ID
- ` + "`PUT /api/v1/users/:id`" + ` - Update user by ID
- ` + "`DELETE /api/v1/users/:id`" + ` - Delete user by ID

## 🧪 Testing

` + "```bash" + `
# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...
` + "```" + `

## 🏗️ Project Structure

` + "```" + `
{{.ProjectName}}/
├── main.go                 # Application entry point
├── internal/
│   ├── api/                # API layer
│   │   ├── handlers/       # HTTP handlers
│   │   ├── middleware/     # HTTP middleware
│   │   └── server.go       # Server setup
│   └── config/             # Configuration
├── .env.example            # Environment variables template
├── go.mod                  # Go modules file
└── README.md              # Project documentation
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
		}, []TemplateFile{
			GetCommonMakefile("web"),
			GetCommonDockerfile("web"),
			GetGitHubActions(),
			GetGitIgnore(),
			GetEditorConfig(),
			GetLicense(),
		}...),
	}
}
