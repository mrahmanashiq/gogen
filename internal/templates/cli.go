package templates

func GetCLITemplate() *Template {
	return &Template{
		Name:        "CLI Application",
		Type:        "cli",
		Description: "Command-line application with Cobra",
		Features:    []string{"Cobra CLI", "Subcommands", "Flags", "Configuration"},
		Files: []TemplateFile{
			{
				Path: "go.mod",
				Content: `module {{.ModuleName}}

go 1.21

require (
	github.com/spf13/cobra v1.8.0
	github.com/spf13/viper v1.18.2
	github.com/fatih/color v1.16.0
)
`,
			},
			{
				Path: "main.go",
				Content: `package main

import "{{.ModuleName}}/cmd"

func main() {
	cmd.Execute()
}
`,
			},
			{
				Path: "cmd/root.go",
				Content: `package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/fatih/color"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:   "{{.ProjectNameLower}}",
	Short: "{{.Description}}",
	Long: color.New(color.FgCyan).Sprint(` + "`" + `
╔═══════════════════════════════════════════╗
║            {{.ProjectName}}             	║
║        	 {{.Description}}              	║
╚═══════════════════════════════════════════╝
` + "`" + `),
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.{{.ProjectNameLower}}.yaml)")
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		viper.AddConfigPath(home)
		viper.SetConfigType("yaml")
		viper.SetConfigName(".{{.ProjectNameLower}}")
	}

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}
}
`,
			},
			{
				Path: "cmd/version.go",
				Content: `package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/fatih/color"
)

var Version = "1.0.0"
var BuildTime = "unknown"
var GitCommit = "unknown"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number",
	Long:  "All software has versions. This is {{.ProjectName}}'s",
	Run: func(cmd *cobra.Command, args []string) {
		color.Cyan("{{.ProjectName}} version information:")
		fmt.Printf("Version: %s\n", Version)
		fmt.Printf("Build Time: %s\n", BuildTime)
		fmt.Printf("Git Commit: %s\n", GitCommit)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
`,
			},
			{
				Path: "cmd/hello.go",
				Content: `package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/fatih/color"
)

var name string

var helloCmd = &cobra.Command{
	Use:   "hello",
	Short: "Say hello to someone",
	Long:  "A simple command to demonstrate CLI functionality",
	Run: func(cmd *cobra.Command, args []string) {
		if name == "" {
			name = "World"
		}
		
		color.Green("🎉 Hello, %s!", name)
		fmt.Printf("Welcome to {{.ProjectName}}!\n")
	},
}

func init() {
	rootCmd.AddCommand(helloCmd)
	helloCmd.Flags().StringVarP(&name, "name", "n", "", "Name to greet")
}
`,
			},
			{
				Path: "cmd/config.go",
				Content: `package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/fatih/color"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage configuration",
	Long:  "Commands for managing {{.ProjectName}} configuration",
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	Run: func(cmd *cobra.Command, args []string) {
		color.Cyan("Current Configuration:")
		
		if viper.ConfigFileUsed() != "" {
			fmt.Printf("Config file: %s\n", viper.ConfigFileUsed())
		} else {
			fmt.Println("No config file found")
		}
		
		settings := viper.AllSettings()
		if len(settings) == 0 {
			fmt.Println("No configuration settings found")
			return
		}
		
		for key, value := range settings {
			fmt.Printf("%s: %v\n", key, value)
		}
	},
}

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize configuration file",
	Run: func(cmd *cobra.Command, args []string) {
		home, err := os.UserHomeDir()
		if err != nil {
			color.Red("Error getting home directory: %v", err)
			return
		}
		
		configPath := home + "/.{{.ProjectNameLower}}.yaml"
		
		// Check if config already exists
		if _, err := os.Stat(configPath); err == nil {
			color.Yellow("Config file already exists at %s", configPath)
			return
		}
		
		// Create default config
		viper.Set("app.name", "{{.ProjectName}}")
		viper.Set("app.version", "1.0.0")
		viper.Set("user.default_name", "World")
		
		err = viper.WriteConfigAs(configPath)
		if err != nil {
			color.Red("Error creating config file: %v", err)
			return
		}
		
		color.Green("✅ Configuration file created at %s", configPath)
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configShowCmd)
	configCmd.AddCommand(configInitCmd)
}
`,
			},
			{
				Path: "README.md",
				Content: `# {{.ProjectName}}

{{.Description}}

## 🚀 Features

- Command-line interface with Cobra
- Configuration management with Viper
- Colorized output
- Subcommands and flags
- Configuration file support

## 📋 Prerequisites

- Go 1.21 or later

## 🛠️ Installation

1. Clone the repository:
` + "```bash" + `
git clone <repository-url>
cd {{.ProjectName}}
` + "```" + `

2. Build the application:
` + "```bash" + `
go build -o bin/{{.ProjectNameLower}}
` + "```" + `

3. (Optional) Install globally:
` + "```bash" + `
go install
` + "```" + `

## 📖 Usage

### Basic Commands

` + "```bash" + `
# Show help
./bin/{{.ProjectNameLower}} --help

# Say hello
./bin/{{.ProjectNameLower}} hello

# Say hello to someone specific
./bin/{{.ProjectNameLower}} hello --name "Alice"

# Show version
./bin/{{.ProjectNameLower}} version
` + "```" + `

### Configuration

` + "```bash" + `
# Initialize configuration file
./bin/{{.ProjectNameLower}} config init

# Show current configuration
./bin/{{.ProjectNameLower}} config show
` + "```" + `

## 🏗️ Project Structure

` + "```" + `
{{.ProjectName}}/
├── main.go                 # Application entry point
├── cmd/                    # Command definitions
│   ├── root.go            # Root command and configuration
│   ├── version.go         # Version command
│   ├── hello.go           # Hello command (example)
│   └── config.go          # Configuration commands
├── go.mod                 # Go modules file
└── README.md             # Project documentation
` + "```" + `

## 🔧 Development

### Building

` + "```bash" + `
# Build for current platform
go build -o bin/{{.ProjectNameLower}}

# Build with version information
go build -ldflags "-X '{{.ModuleName}}/cmd.Version=1.0.0' -X '{{.ModuleName}}/cmd.BuildTime=$(date)' -X '{{.ModuleName}}/cmd.GitCommit=$(git rev-parse HEAD)'" -o bin/{{.ProjectNameLower}}
` + "```" + `

### Testing

` + "```bash" + `
# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...
` + "```" + `

### Adding New Commands

1. Create a new file in the ` + "`cmd/`" + ` directory
2. Define your command using Cobra
3. Add the command to the root command in ` + "`init()`" + `

Example:
` + "```go" + `
var myCmd = &cobra.Command{
    Use:   "mycmd",
    Short: "My new command",
    Run: func(cmd *cobra.Command, args []string) {
        // Command logic here
    },
}

func init() {
    rootCmd.AddCommand(myCmd)
}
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

