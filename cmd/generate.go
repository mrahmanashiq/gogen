package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/fatih/color"
	"github.com/spf13/cobra"

	"gogen/internal/generator"
	"gogen/internal/templates"
)

var generateCmd = &cobra.Command{
	Use:   "generate [project-name]",
	Short: "Generate a new Go project from templates",
	Long:  "Generate a new Go project with the specified template and configuration",
	Args:  cobra.MaximumNArgs(1),
	Run:   runGenerate,
}

var (
	templateType string
	projectPath  string
	interactive  bool
	force        bool
)

func init() {
	generateCmd.Flags().StringVarP(&templateType, "template", "t", "", "Template type (web, cli, library, microservice, grpc)")
	generateCmd.Flags().StringVarP(&projectPath, "path", "p", "", "Project path (defaults to current directory)")
	generateCmd.Flags().BoolVarP(&interactive, "interactive", "i", true, "Use interactive mode")
	generateCmd.Flags().BoolVarP(&force, "force", "f", false, "Force creation even if directory exists")
}

func runGenerate(cmd *cobra.Command, args []string) {
	var config generator.ProjectConfig

	// Get project name
	if len(args) > 0 {
		config.ProjectName = args[0]
	}

	if interactive {
		if err := runInteractiveWizard(&config); err != nil {
			color.Red("Error running interactive wizard: %v", err)
			os.Exit(1)
		}
	} else {
		if config.ProjectName == "" {
			color.Red("Project name is required when not in interactive mode")
			os.Exit(1)
		}
		config.TemplateType = templateType
		if config.TemplateType == "" {
			config.TemplateType = "web" // default
		}
	}

	// Set default project path if not specified
	if projectPath == "" {
		projectPath = config.ProjectName
	}

	// Validate template type
	if !templates.IsValidTemplate(config.TemplateType) {
		color.Red("Invalid template type: %s", config.TemplateType)
		fmt.Println("Available templates:", strings.Join(templates.GetAvailableTemplates(), ", "))
		os.Exit(1)
	}

	// Check if directory exists
	if _, err := os.Stat(projectPath); err == nil && !force {
		color.Red("Directory '%s' already exists. Use --force to overwrite.", projectPath)
		os.Exit(1)
	}

	// Generate project
	gen := generator.New()
	config.ProjectPath = projectPath

	color.Cyan("🚀 Generating project '%s' with template '%s'...", config.ProjectName, config.TemplateType)

	if err := gen.Generate(config); err != nil {
		color.Red("Error generating project: %v", err)
		os.Exit(1)
	}

	// Success message
	color.Green("✅ Project '%s' generated successfully!", config.ProjectName)

	absPath, _ := filepath.Abs(projectPath)
	fmt.Printf("\n📁 Project created at: %s\n", absPath)

	color.Cyan("\n🔧 Next steps:")
	fmt.Printf("  cd %s\n", projectPath)
	fmt.Println("  go mod tidy")

	if config.TemplateType == "web" || config.TemplateType == "microservice" {
		fmt.Println("  go run main.go")
	} else if config.TemplateType == "cli" {
		fmt.Println("  go build -o bin/app")
	}
}

func runInteractiveWizard(config *generator.ProjectConfig) error {
	color.Cyan("🧙 Welcome to GoGen Interactive Project Generator!")
	fmt.Println()

	questions := []*survey.Question{
		{
			Name: "projectName",
			Prompt: &survey.Input{
				Message: "Project name:",
				Default: config.ProjectName,
			},
			Validate: survey.Required,
		},
		{
			Name: "templateType",
			Prompt: &survey.Select{
				Message: "Choose a template:",
				Options: templates.GetAvailableTemplates(),
				Default: "web",
			},
		},
		{
			Name: "modulePrefix",
			Prompt: &survey.Input{
				Message: "Go module prefix (e.g., github.com/username):",
				Default: "github.com/username",
			},
		},
		{
			Name: "description",
			Prompt: &survey.Input{
				Message: "Project description:",
				Default: "A new Go project",
			},
		},
		{
			Name: "includeDocker",
			Prompt: &survey.Confirm{
				Message: "Include Docker configuration?",
				Default: true,
			},
		},
		{
			Name: "includeGitHubActions",
			Prompt: &survey.Confirm{
				Message: "Include GitHub Actions CI/CD?",
				Default: true,
			},
		},
		{
			Name: "includeMakefile",
			Prompt: &survey.Confirm{
				Message: "Include Makefile?",
				Default: true,
			},
		},
	}

	answers := struct {
		ProjectName          string `survey:"projectName"`
		TemplateType         string `survey:"templateType"`
		ModulePrefix         string `survey:"modulePrefix"`
		Description          string `survey:"description"`
		IncludeDocker        bool   `survey:"includeDocker"`
		IncludeGitHubActions bool   `survey:"includeGitHubActions"`
		IncludeMakefile      bool   `survey:"includeMakefile"`
	}{}

	if err := survey.Ask(questions, &answers); err != nil {
		return err
	}

	*config = generator.ProjectConfig{
		ProjectName:          answers.ProjectName,
		TemplateType:         answers.TemplateType,
		ModulePrefix:         answers.ModulePrefix,
		Description:          answers.Description,
		IncludeDocker:        answers.IncludeDocker,
		IncludeGitHubActions: answers.IncludeGitHubActions,
		IncludeMakefile:      answers.IncludeMakefile,
	}

	return nil
}
