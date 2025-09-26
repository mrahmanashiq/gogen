package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/spf13/cobra"

	"gogen/internal/templates"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List available project templates",
	Long:  "Display all available project templates with descriptions",
	Run:   runList,
}

func runList(cmd *cobra.Command, args []string) {
	color.Cyan("📋 Available Project Templates:\n")

	templateInfo := templates.GetTemplateInfo()

	for _, template := range templateInfo {
		color.Green("• %s", template.Name)
		fmt.Printf("  %s\n", template.Description)

		if len(template.Features) > 0 {
			color.Yellow("  Features: %s", fmt.Sprintf("%v", template.Features))
		}
		fmt.Println()
	}

	color.Cyan("💡 Usage:")
	fmt.Println("  gogen generate myproject --template web")
	fmt.Println("  gogen generate --interactive")
}
