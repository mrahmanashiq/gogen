package generator

import (
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"gogen/internal/templates"
)

type ProjectConfig struct {
	ProjectName          string
	ProjectPath          string
	TemplateType         string
	ModulePrefix         string
	Description          string
	IncludeDocker        bool
	IncludeGitHubActions bool
	IncludeMakefile      bool
	Author               string
	Email                string
}

type Generator struct {
	templateRegistry *templates.Registry
}

func New() *Generator {
	return &Generator{
		templateRegistry: templates.NewRegistry(),
	}
}

func (g *Generator) Generate(config ProjectConfig) error {
	// Set defaults
	if config.ModulePrefix == "" {
		config.ModulePrefix = "github.com/username"
	}
	if config.Description == "" {
		config.Description = "A new Go project"
	}
	if config.Author == "" {
		config.Author = "Developer"
	}

	// Create project directory
	if err := os.MkdirAll(config.ProjectPath, 0755); err != nil {
		return err
	}

	// Get template
	tmpl, err := g.templateRegistry.GetTemplate(config.TemplateType)
	if err != nil {
		return err
	}

	// Generate files from template
	return g.generateFromTemplate(tmpl, config)
}

func (g *Generator) generateFromTemplate(tmpl *templates.Template, config ProjectConfig) error {
	templateData := map[string]interface{}{
		"ProjectName":          config.ProjectName,
		"ModuleName":           strings.ReplaceAll(filepath.Join(config.ModulePrefix, config.ProjectName), "\\", "/"),
		"Description":          config.Description,
		"Author":               config.Author,
		"Email":                config.Email,
		"IncludeDocker":        config.IncludeDocker,
		"IncludeGitHubActions": config.IncludeGitHubActions,
		"IncludeMakefile":      config.IncludeMakefile,
		"ProjectNameLower":     strings.ToLower(config.ProjectName),
		"ProjectNameTitle":     strings.Title(config.ProjectName),
	}

	for _, file := range tmpl.Files {
		// Skip optional files based on configuration
		if g.shouldSkipFile(file, config) {
			continue
		}

		destPath := filepath.Join(config.ProjectPath, file.Path)

		// Create directory if needed
		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return err
		}

		// Parse and execute template
		t, err := template.New(file.Path).Parse(file.Content)
		if err != nil {
			return err
		}

		// Create file
		f, err := os.Create(destPath)
		if err != nil {
			return err
		}
		defer f.Close()

		// Execute template
		if err := t.Execute(f, templateData); err != nil {
			return err
		}

		// Set file permissions if specified
		if file.Executable {
			if err := os.Chmod(destPath, 0755); err != nil {
				return err
			}
		}
	}

	return nil
}

func (g *Generator) shouldSkipFile(file templates.TemplateFile, config ProjectConfig) bool {
	// Skip Docker files if not included
	if strings.Contains(file.Path, "Dockerfile") || strings.Contains(file.Path, "docker-compose") {
		return !config.IncludeDocker
	}

	// Skip GitHub Actions if not included
	if strings.Contains(file.Path, ".github/workflows") {
		return !config.IncludeGitHubActions
	}

	// Skip Makefile if not included
	if strings.Contains(file.Path, "Makefile") {
		return !config.IncludeMakefile
	}

	return false
}
