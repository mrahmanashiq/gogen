package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "gogen",
	Short: "GoGen - A modern Go project template generator",
	Long: color.New(color.FgCyan).Sprint(`
╔═══════════════════════════════════════════╗
║               GoGen v1.0                  ║
║     Go Project Template Generator         ║
╚═══════════════════════════════════════════╝

GoGen helps you quickly scaffold new Go projects with
best practices, common tools, and proper project structure.

Available project templates:
• Web Service (REST API with Gin/Echo)
• CLI Application (with Cobra)
• Library/Package
• Microservice (with Docker & CI/CD)
• gRPC Service
`),
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(cmd.Long)
		fmt.Println("\nUse 'gogen generate' to create a new project")
		fmt.Println("Use 'gogen --help' for more information")
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(generateCmd)
	rootCmd.AddCommand(listCmd)
}
