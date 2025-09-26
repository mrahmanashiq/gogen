package templates

func GetLibraryTemplate() *Template {
	return &Template{
		Name:        "Library",
		Type:        "library",
		Description: "Go library/package template",
		Features:    []string{"Public API", "Tests", "Documentation", "Examples"},
		Files: []TemplateFile{
			{
				Path: "go.mod",
				Content: `module {{.ModuleName}}

go 1.21
`,
			},
			{
				Path: "{{.ProjectNameLower}}.go",
				Content: `// Package {{.ProjectNameLower}} provides {{.Description}}.
package {{.ProjectNameLower}}

import (
	"fmt"
)

// Version represents the library version
const Version = "1.0.0"

// Client represents the main client for {{.ProjectName}}
type Client struct {
	config *Config
}

// Config holds the configuration for the client
type Config struct {
	Debug   bool
	Timeout int // in seconds
}

// New creates a new {{.ProjectName}} client with the given configuration
func New(cfg *Config) *Client {
	if cfg == nil {
		cfg = &Config{
			Debug:   false,
			Timeout: 30,
		}
	}
	
	return &Client{
		config: cfg,
	}
}

// Hello returns a greeting message
func (c *Client) Hello(name string) string {
	if name == "" {
		name = "World"
	}
	
	if c.config.Debug {
		fmt.Printf("Debug: Generating greeting for %s\n", name)
	}
	
	return fmt.Sprintf("Hello, %s! Welcome to {{.ProjectName}}.", name)
}

// GetVersion returns the library version
func (c *Client) GetVersion() string {
	return Version
}

// IsDebugEnabled returns whether debug mode is enabled
func (c *Client) IsDebugEnabled() bool {
	return c.config.Debug
}
`,
			},
			{
				Path: "{{.ProjectNameLower}}_test.go",
				Content: `package {{.ProjectNameLower}}

import (
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name   string
		config *Config
		want   *Client
	}{
		{
			name:   "with nil config",
			config: nil,
			want: &Client{
				config: &Config{
					Debug:   false,
					Timeout: 30,
				},
			},
		},
		{
			name: "with custom config",
			config: &Config{
				Debug:   true,
				Timeout: 60,
			},
			want: &Client{
				config: &Config{
					Debug:   true,
					Timeout: 60,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := New(tt.config)
			
			if got.config.Debug != tt.want.config.Debug {
				t.Errorf("New().config.Debug = %v, want %v", got.config.Debug, tt.want.config.Debug)
			}
			
			if got.config.Timeout != tt.want.config.Timeout {
				t.Errorf("New().config.Timeout = %v, want %v", got.config.Timeout, tt.want.config.Timeout)
			}
		})
	}
}

func TestClient_Hello(t *testing.T) {
	client := New(&Config{Debug: false})

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "with name",
			input:    "Alice",
			expected: "Hello, Alice! Welcome to {{.ProjectName}}.",
		},
		{
			name:     "with empty name",
			input:    "",
			expected: "Hello, World! Welcome to {{.ProjectName}}.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.Hello(tt.input)
			if result != tt.expected {
				t.Errorf("Hello(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestClient_GetVersion(t *testing.T) {
	client := New(nil)
	version := client.GetVersion()
	
	if version != Version {
		t.Errorf("GetVersion() = %q, want %q", version, Version)
	}
}

func TestClient_IsDebugEnabled(t *testing.T) {
	tests := []struct {
		name   string
		debug  bool
		want   bool
	}{
		{
			name:  "debug enabled",
			debug: true,
			want:  true,
		},
		{
			name:  "debug disabled",
			debug: false,
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := New(&Config{Debug: tt.debug})
			got := client.IsDebugEnabled()
			
			if got != tt.want {
				t.Errorf("IsDebugEnabled() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Benchmark tests
func BenchmarkClient_Hello(b *testing.B) {
	client := New(&Config{Debug: false})
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		client.Hello("Benchmark")
	}
}
`,
			},
			{
				Path: "examples/basic/main.go",
				Content: `package main

import (
	"fmt"
	"log"

	"{{.ModuleName}}"
)

func main() {
	fmt.Println("{{.ProjectName}} Library Example")
	fmt.Println("================================")

	// Create a new client with default configuration
	client := {{.ProjectNameLower}}.New(nil)

	// Basic usage
	greeting := client.Hello("Developer")
	fmt.Println(greeting)

	// Show version
	fmt.Printf("Library version: %s\n", client.GetVersion())

	// Example with debug enabled
	fmt.Println("\nWith debug enabled:")
	debugClient := {{.ProjectNameLower}}.New(&{{.ProjectNameLower}}.Config{
		Debug:   true,
		Timeout: 60,
	})

	debugGreeting := debugClient.Hello("Debug User")
	fmt.Println(debugGreeting)

	fmt.Printf("Debug mode: %t\n", debugClient.IsDebugEnabled())

	log.Println("Example completed successfully!")
}
`,
			},
			{
				Path: "examples/advanced/main.go",
				Content: `package main

import (
	"fmt"
	"time"

	"{{.ModuleName}}"
)

func main() {
	fmt.Println("{{.ProjectName}} Advanced Example")
	fmt.Println("=================================")

	// Configuration examples
	configs := []*{{.ProjectNameLower}}.Config{
		{Debug: false, Timeout: 30},
		{Debug: true, Timeout: 60},
		nil, // Test default config
	}

	names := []string{"Alice", "Bob", "", "Charlie"}

	fmt.Println("Testing different configurations and inputs:")
	for i, cfg := range configs {
		fmt.Printf("\n--- Configuration %d ---\n", i+1)
		
		if cfg == nil {
			fmt.Println("Using default configuration")
		} else {
			fmt.Printf("Debug: %t, Timeout: %d\n", cfg.Debug, cfg.Timeout)
		}

		client := {{.ProjectNameLower}}.New(cfg)

		for _, name := range names {
			start := time.Now()
			result := client.Hello(name)
			duration := time.Since(start)

			fmt.Printf("Input: %q -> %s (took %v)\n", name, result, duration)
		}
	}

	// Performance demonstration
	fmt.Println("\n--- Performance Test ---")
	client := {{.ProjectNameLower}}.New(&{{.ProjectNameLower}}.Config{Debug: false})
	
	iterations := 10000
	start := time.Now()
	
	for i := 0; i < iterations; i++ {
		client.Hello("Performance Test")
	}
	
	duration := time.Since(start)
	fmt.Printf("Completed %d operations in %v (%.2f ops/sec)\n", 
		iterations, duration, float64(iterations)/duration.Seconds())
}
`,
			},
			{
				Path: "doc.go",
				Content: `/*
Package {{.ProjectNameLower}} provides {{.Description}}.

This library offers a simple and efficient way to work with {{.ProjectName}}.

Basic Usage:

	client := {{.ProjectNameLower}}.New(nil)
	message := client.Hello("World")
	fmt.Println(message)

Configuration:

The library can be configured with custom settings:

	config := &{{.ProjectNameLower}}.Config{
		Debug:   true,
		Timeout: 60,
	}
	client := {{.ProjectNameLower}}.New(config)

Features:

• Simple and intuitive API
• Configurable debug mode
• Comprehensive test coverage
• Performance optimized
• Well documented

For more examples, see the examples/ directory.
*/
package {{.ProjectNameLower}}
`,
			},
			{
				Path: "README.md",
				Content: `# {{.ProjectName}}

{{.Description}}

[![Go Reference](https://pkg.go.dev/badge/{{.ModuleName}}.svg)](https://pkg.go.dev/{{.ModuleName}})
[![Go Report Card](https://goreportcard.com/badge/{{.ModuleName}})](https://goreportcard.com/report/{{.ModuleName}})

## 🚀 Features

- Simple and intuitive API
- Configurable options
- Comprehensive test coverage
- Performance optimized
- Well documented with examples

## 📦 Installation

` + "```bash" + `
go get {{.ModuleName}}
` + "```" + `

## 📖 Quick Start

` + "```go" + `
package main

import (
    "fmt"
    "{{.ModuleName}}"
)

func main() {
    // Create a new client
    client := {{.ProjectNameLower}}.New(nil)
    
    // Use the library
    message := client.Hello("World")
    fmt.Println(message)
    
    // Get version
    fmt.Println("Version:", client.GetVersion())
}
` + "```" + `

## ⚙️ Configuration

You can customize the behavior by providing a configuration:

` + "```go" + `
config := &{{.ProjectNameLower}}.Config{
    Debug:   true,
    Timeout: 60,
}

client := {{.ProjectNameLower}}.New(config)
` + "```" + `

### Configuration Options

- ` + "`Debug`" + `: Enable debug output (default: false)
- ` + "`Timeout`" + `: Operation timeout in seconds (default: 30)

## 📚 Examples

Check out the [examples](examples/) directory for more detailed usage examples:

- [Basic Usage](examples/basic/main.go)
- [Advanced Usage](examples/advanced/main.go)

To run the examples:

` + "```bash" + `
go run examples/basic/main.go
go run examples/advanced/main.go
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

Run benchmarks:

` + "```bash" + `
go test -bench=.
` + "```" + `

## 📊 API Reference

### Types

#### Client
` + "```go" + `
type Client struct {
    // contains filtered or unexported fields
}
` + "```" + `

The main client for interacting with {{.ProjectName}}.

#### Config
` + "```go" + `
type Config struct {
    Debug   bool
    Timeout int
}
` + "```" + `

Configuration options for the client.

### Functions

#### New
` + "```go" + `
func New(cfg *Config) *Client
` + "```" + `

Creates a new {{.ProjectName}} client with the given configuration.

#### (*Client) Hello
` + "```go" + `
func (c *Client) Hello(name string) string
` + "```" + `

Returns a greeting message for the given name.

#### (*Client) GetVersion
` + "```go" + `
func (c *Client) GetVersion() string
` + "```" + `

Returns the library version.

#### (*Client) IsDebugEnabled
` + "```go" + `
func (c *Client) IsDebugEnabled() bool
` + "```" + `

Returns whether debug mode is enabled.

## 🏗️ Project Structure

` + "```" + `
{{.ProjectName}}/
├── {{.ProjectNameLower}}.go       # Main library code
├── {{.ProjectNameLower}}_test.go  # Tests
├── doc.go                  # Package documentation
├── examples/               # Usage examples
│   ├── basic/
│   └── advanced/
├── go.mod                  # Go modules file
└── README.md              # This file
` + "```" + `

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (` + "`git checkout -b feature/amazing-feature`" + `)
3. Commit your changes (` + "`git commit -m 'Add some amazing feature'`" + `)
4. Push to the branch (` + "`git push origin feature/amazing-feature`" + `)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 📞 Support

If you have any questions or need help, please open an issue on GitHub.
`,
			},
		},
	}
}

