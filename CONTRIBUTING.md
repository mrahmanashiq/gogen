# Contributing to GoGen

Thank you for your interest in contributing to **GoGen**! We welcome contributions from the community and appreciate your help in making this Go project template generator even better.

## 🚀 Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Setup](#development-setup)
- [How to Contribute](#how-to-contribute)
- [Types of Contributions](#types-of-contributions)
- [Pull Request Process](#pull-request-process)
- [Coding Standards](#coding-standards)
- [Adding New Templates](#adding-new-templates)
- [Testing Guidelines](#testing-guidelines)
- [Documentation Guidelines](#documentation-guidelines)
- [Community](#community)

## 📋 Code of Conduct

This project adheres to a code of conduct that we expect all contributors to follow. Please be respectful, inclusive, and constructive in all interactions.

### Our Standards

- **Be Respectful**: Treat everyone with respect and kindness
- **Be Inclusive**: Welcome newcomers and help them get started
- **Be Constructive**: Provide helpful feedback and suggestions
- **Be Professional**: Keep discussions focused and relevant

## 🛠️ Getting Started

### Prerequisites

- **Go 1.21+** - [Install Go](https://golang.org/doc/install)
- **Git** - [Install Git](https://git-scm.com/downloads)
- **Make** (optional but recommended) - For build automation

### Fork and Clone

1. **Fork** the repository on GitHub
2. **Clone** your fork locally:

```bash
git clone https://github.com/your-username/gogen.git
cd gogen
```

3. **Add upstream** remote:

```bash
git remote add upstream https://github.com/mrahmanashiq/gogen.git
```

## 🔧 Development Setup

1. **Install dependencies**:

```bash
go mod tidy
```

2. **Build the project**:

```bash
go build -o bin/gogen .
# or use Makefile
make build
```

3. **Run tests**:

```bash
go test ./...
# or with coverage
make test-cover
```

4. **Install development tools**:

```bash
make dev-tools
```

## 🤝 How to Contribute

### 1. Create an Issue

Before making changes, please:

- **Search existing issues** to avoid duplicates
- **Create a new issue** if none exists
- **Describe the problem** or feature request clearly
- **Add relevant labels** (bug, enhancement, documentation, etc.)

### 2. Create a Branch

```bash
git checkout -b feature/your-feature-name
# or
git checkout -b fix/issue-number-description
```

### Branch Naming Convention:
- `feature/feature-name` - New features
- `fix/issue-description` - Bug fixes
- `docs/update-description` - Documentation updates
- `refactor/component-name` - Code refactoring
- `test/test-description` - Test improvements

### 3. Make Changes

- Write clean, readable code
- Follow Go conventions and best practices
- Add tests for new functionality
- Update documentation as needed

### 4. Test Your Changes

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Test the CLI manually
go run main.go --help
go run main.go list
go run main.go generate test-project --template web --interactive=false
```

### 5. Commit Changes

```bash
git add .
git commit -m "feat: add new template for microservices"
```

#### Commit Message Format:
```
<type>(<scope>): <description>

[optional body]

[optional footer]
```

**Types:**
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code style changes (formatting, etc.)
- `refactor`: Code refactoring
- `test`: Adding or updating tests
- `chore`: Maintenance tasks

**Examples:**
```
feat(templates): add gRPC service template
fix(generator): resolve module path issue on Windows
docs(readme): update installation instructions
test(cli): add integration tests for generate command
```

## 📝 Types of Contributions

### 🐛 Bug Reports

When reporting bugs, please include:

- **Go version**: `go version`
- **Operating system**: Windows/macOS/Linux
- **GoGen version**: `gogen version` (if available)
- **Steps to reproduce** the issue
- **Expected behavior**
- **Actual behavior**
- **Error messages** (if any)
- **Sample code** or templates that cause the issue

### ✨ Feature Requests

For new features, please provide:

- **Clear description** of the feature
- **Use case**: Why is this feature needed?
- **Proposed solution**: How should it work?
- **Alternatives considered**: Other approaches you've thought about
- **Implementation notes**: Technical details (if any)

### 🎨 New Templates

We welcome new project templates! See [Adding New Templates](#adding-new-templates) for detailed guidelines.

### 📚 Documentation

Help improve our documentation:

- Fix typos and grammar
- Add examples and use cases
- Improve clarity and structure
- Translate to other languages

### 🧪 Tests

Improve our test coverage:

- Add unit tests
- Add integration tests
- Improve existing tests
- Test edge cases

## 🔄 Pull Request Process

### Before Submitting

1. **Sync with upstream**:

```bash
git fetch upstream
git checkout main
git merge upstream/main
```

2. **Rebase your branch**:

```bash
git checkout your-branch
git rebase main
```

3. **Run tests locally**:

```bash
go test ./...
go fmt ./...
go vet ./...
```

### Submitting the PR

1. **Push your branch**:

```bash
git push origin your-branch
```

2. **Create a Pull Request** on GitHub

3. **Fill out the PR template** with:
   - Clear description of changes
   - Link to related issues
   - Testing done
   - Screenshots (if UI changes)

### PR Review Process

1. **Automated checks** must pass (tests, linting)
2. **Code review** by maintainers
3. **Address feedback** if requested
4. **Approval** by at least one maintainer
5. **Merge** by maintainer

## 📏 Coding Standards

### Go Guidelines

- Follow [Effective Go](https://golang.org/doc/effective_go)
- Use [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- Run `go fmt` before committing
- Use meaningful variable and function names
- Add comments for exported functions and types

### Project Structure

```
gogen/
├── cmd/                    # CLI commands
├── internal/
│   ├── generator/          # Core generation logic
│   └── templates/          # Template definitions
├── examples/               # Generated project examples
├── docs/                   # Additional documentation
└── scripts/                # Build and development scripts
```

### Code Style

- **Package names**: Short, lowercase, no underscores
- **Function names**: CamelCase for exported, camelCase for internal
- **Variable names**: Descriptive but concise
- **Constants**: ALL_CAPS for package-level constants
- **Error handling**: Always check and handle errors appropriately

## 🎯 Adding New Templates

### Template Structure

Each template is defined in `internal/templates/` and should:

1. **Implement the Template interface**
2. **Include all necessary files** for a working project
3. **Follow Go best practices**
4. **Include comprehensive documentation**
5. **Have proper testing setup**

### Example Template

```go
func GetMyTemplate() *Template {
    return &Template{
        Name:        "My Template",
        Type:        "my-template",
        Description: "Description of what this template creates",
        Features:    []string{"feature1", "feature2"},
        Files: []TemplateFile{
            {
                Path: "main.go",
                Content: `package main

import "fmt"

func main() {
    fmt.Println("Hello from {{.ProjectName}}!")
}`,
            },
            // Add more files...
        },
    }
}
```

### Template Guidelines

1. **Use template variables** like `{{.ProjectName}}`, `{{.ModuleName}}`
2. **Include proper go.mod** with correct module path
3. **Add comprehensive README** for the generated project
4. **Include example code** and tests
5. **Add proper error handling**
6. **Follow project structure conventions**

### Register Your Template

Add your template to `internal/templates/registry.go`:

```go
func (r *Registry) loadBuiltinTemplates() {
    // Existing templates...
    r.RegisterTemplate(GetMyTemplate())
}
```

Update the available templates list:

```go
func GetAvailableTemplates() []string {
    return []string{"web", "cli", "library", "microservice", "grpc", "my-template"}
}
```

## 🧪 Testing Guidelines

### Unit Tests

- **Test file naming**: `*_test.go`
- **Function naming**: `TestFunctionName`
- **Table-driven tests** for multiple scenarios
- **Mock external dependencies**

Example:
```go
func TestGenerator_Generate(t *testing.T) {
    tests := []struct {
        name    string
        config  ProjectConfig
        wantErr bool
    }{
        // Test cases...
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Test implementation...
        })
    }
}
```

### Integration Tests

Test the full workflow:

```bash
# Test project generation
gogen generate test-project --template web --interactive=false
cd test-project
go mod tidy
go build
```

### Test Coverage

Aim for **80%+ test coverage**:

```bash
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## 📖 Documentation Guidelines

### Code Documentation

- **All exported functions** should have comments
- **Package documentation** in `doc.go` files
- **Examples** in godoc format

### User Documentation

- **Clear and concise** explanations
- **Working examples** that users can copy-paste
- **Step-by-step instructions**
- **Screenshots** for UI-related features
- **Troubleshooting sections**

### README Updates

When adding features, update:

- Feature list
- Usage examples
- Installation instructions (if needed)
- Configuration options

## 🌟 Community

### Communication Channels

- **GitHub Issues**: Bug reports and feature requests
- **GitHub Discussions**: General questions and community chat
- **Email**: mizanur.r.ashiq@gmail.com for direct contact

### Getting Help

- Check existing **GitHub Issues** and **Discussions**
- Read the **documentation** and **README**
- Ask questions in **GitHub Discussions**
- Contact maintainers via **email**

### Recognition

Contributors will be:

- **Listed in CONTRIBUTORS.md**
- **Mentioned in release notes**
- **Credited in documentation**

## 🙏 Thank You

Your contributions make GoGen better for everyone! Whether you're fixing bugs, adding features, improving documentation, or helping other users, every contribution is valuable and appreciated.

---

**Happy Contributing! 🎉**
