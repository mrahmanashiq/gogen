package templates

import (
	"fmt"
)

type TemplateFile struct {
	Path       string
	Content    string
	Executable bool
}

type Template struct {
	Name        string
	Type        string
	Description string
	Features    []string
	Files       []TemplateFile
}

type TemplateInfo struct {
	Name        string
	Description string
	Features    []string
}

type Registry struct {
	templates map[string]*Template
}

func NewRegistry() *Registry {
	r := &Registry{
		templates: make(map[string]*Template),
	}
	r.loadBuiltinTemplates()
	return r
}

func (r *Registry) GetTemplate(templateType string) (*Template, error) {
	tmpl, exists := r.templates[templateType]
	if !exists {
		return nil, fmt.Errorf("template '%s' not found", templateType)
	}
	return tmpl, nil
}

func (r *Registry) RegisterTemplate(tmpl *Template) {
	r.templates[tmpl.Type] = tmpl
}

func (r *Registry) loadBuiltinTemplates() {
	// Web Service Template
	r.RegisterTemplate(GetWebServiceTemplate())
	
	// CLI Application Template
	r.RegisterTemplate(GetCLITemplate())
	
	// Library Template
	r.RegisterTemplate(GetLibraryTemplate())
	
	// Microservice Template
	r.RegisterTemplate(GetMicroserviceTemplate())
	
	// gRPC Service Template
	r.RegisterTemplate(GetGRPCTemplate())
}

// Public functions for external use
func IsValidTemplate(templateType string) bool {
	registry := NewRegistry()
	_, exists := registry.templates[templateType]
	return exists
}

func GetAvailableTemplates() []string {
	return []string{"web", "cli", "library", "microservice", "grpc"}
}

func GetTemplateInfo() []TemplateInfo {
	return []TemplateInfo{
		{
			Name:        "web",
			Description: "RESTful web service with Gin framework",
			Features:    []string{"Gin router", "Middleware", "API endpoints", "JSON responses"},
		},
		{
			Name:        "cli",
			Description: "Command-line application with Cobra",
			Features:    []string{"Cobra CLI", "Subcommands", "Flags", "Configuration"},
		},
		{
			Name:        "library",
			Description: "Go library/package template",
			Features:    []string{"Public API", "Tests", "Documentation", "Examples"},
		},
		{
			Name:        "microservice",
			Description: "Microservice with Docker and health checks",
			Features:    []string{"Docker", "Health endpoints", "Metrics", "Logging"},
		},
		{
			Name:        "grpc",
			Description: "gRPC service with Protocol Buffers",
			Features:    []string{"gRPC server", "Protocol Buffers", "Client stub", "Interceptors"},
		},
	}
}

