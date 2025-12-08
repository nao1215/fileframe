# Contributing Guide

## Introduction

Thank you for considering contributing to the fileframe project! This document explains how to contribute to the project. We welcome all forms of contributions, including code contributions, documentation improvements, bug reports, and feature suggestions.

## Setting Up Development Environment

### Prerequisites

#### Installing Go

fileframe development requires Go 1.24 or later.

**macOS (using Homebrew)**
```bash
brew install go
```

**Linux (for Ubuntu)**
```bash
# Using snap
sudo snap install go --classic

# Or download from official site
wget https://go.dev/dl/go1.24.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.24.0.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.profile
source ~/.profile
```

**Windows**
Download and run the installer from the [official Go website](https://go.dev/dl/).

Verify installation:
```bash
go version
```

### Cloning the Project

```bash
git clone https://github.com/nao1215/fileframe.git
cd fileframe
```

### Verification

To verify that your development environment is set up correctly, run the following commands:

```bash
# Run tests
go test ./...

# Run linter
golangci-lint run
```

## Development Workflow

### Branch Strategy

- `main` branch is the latest stable version
- Create new branches from `main` for new features or bug fixes
- Branch naming examples:
  - `feature/add-join-support` - New feature
  - `fix/issue-123` - Bug fix
  - `docs/update-readme` - Documentation update

### Coding Standards

This project follows these standards:

1. **Conform to [Effective Go](https://go.dev/doc/effective_go)**
2. **Avoid using global variables**
3. **Always add comments to public functions, variables, and structs**
4. **Keep functions as small as possible**
5. **Writing tests is encouraged**
6. **Maintain DataFrame immutability**: All operations should return new DataFrames without modifying the original

### Writing Tests

Tests are important. Please follow these guidelines:

1. **Unit tests**: Aim for 80% or higher coverage
2. **Test readability**: Write clear test cases
3. **Parallel execution**: Use `t.Parallel()` whenever possible

Test example:
```go
func TestDataFrame_Filter(t *testing.T) {
    t.Parallel()

    t.Run("filters rows based on predicate", func(t *testing.T) {
        t.Parallel()

        df := NewDataFrameFromRecords([]map[string]any{
            {"name": "Alice", "age": int64(30)},
            {"name": "Bob", "age": int64(25)},
            {"name": "Charlie", "age": int64(35)},
        })

        filtered := df.Filter(func(row map[string]any) bool {
            age, ok := row["age"].(int64)
            return ok && age >= 30
        })

        assert.Equal(t, 2, filtered.Len())
    })
}
```

### Adding New DataFrame Operations

When adding a new DataFrame operation:

1. Implement the method in the appropriate file (`dataframe.go` or `groupby.go`)
2. Ensure the operation returns a new DataFrame (immutability)
3. Pass `copyRow(row)` to any user-provided callbacks to prevent mutation
4. Add comprehensive tests
5. Update the README with documentation and examples

### Adding New File Format Support

When adding support for a new file format:

1. Add the file type constant in `filetype.go`
2. Implement parsing logic using the `filesql/parser` package
3. Add export functionality if applicable (like `ToCSV`, `ToTSV`)
4. Add comprehensive tests with sample data files
5. Update the README with the new format documentation

## Using AI Assistants (LLMs)

We actively encourage the use of AI coding assistants to improve productivity and code quality. Tools like Claude Code, GitHub Copilot, and Cursor are welcome for:

- Writing boilerplate code
- Generating comprehensive test cases
- Improving documentation
- Refactoring existing code
- Finding potential bugs
- Suggesting performance optimizations
- Translating documentation

### Guidelines for AI-Assisted Development

1. **Review all generated code**: Always review and understand AI-generated code before committing
2. **Maintain consistency**: Ensure AI-generated code follows our coding standards
3. **Test thoroughly**: AI-generated code must pass all tests and linting
4. **Use project configuration**: We provide configuration files to help AI assistants understand our project standards

## Creating Pull Requests

### Preparation

1. **Check or Create Issues**
   - Check if there are existing issues
   - For major changes, we recommend discussing the approach in an issue first

2. **Write Tests**
   - Always add tests for new features
   - For bug fixes, create tests that reproduce the bug
   - AI tools can help generate comprehensive test cases

3. **Quality Check**
   ```bash
   # Ensure all tests pass
   go test ./...

   # Linter check
   golangci-lint run

   # Check coverage (80% or higher)
   go test -cover ./...
   ```

### Submitting Pull Request

1. Create a Pull Request from your forked repository to the main repository
2. PR title should briefly describe the changes
3. Include the following in PR description:
   - Purpose and content of changes
   - Related issue number (if any)
   - Test method
   - Reproduction steps for bug fixes

### About CI/CD

GitHub Actions automatically checks the following items:

- **Cross-platform testing**: Test execution on Linux, macOS, and Windows
- **Linter check**: Static analysis with golangci-lint
- **Test coverage**: Maintain 80% or higher coverage
- **Build verification**: Successful builds on each platform

Merging is not possible unless all checks pass.

## Bug Reports

When you find a bug, please create an issue with the following information:

1. **Environment Information**
   - OS (Linux/macOS/Windows) and version
   - Go version
   - fileframe version

2. **Reproduction Steps**
   - Minimal code example to reproduce the bug
   - Sample data files (if applicable)

3. **Expected and Actual Behavior**

4. **Error Messages or Stack Traces** (if any)

## Contributing Outside of Coding

The following activities are also greatly welcomed:

### Activities that Boost Motivation

- **Give a GitHub Star**: Show your interest in the project
- **Promote the Project**: Introduce it in blogs, social media, study groups, etc.
- **Become a GitHub Sponsor**: Support available at [https://github.com/sponsors/nao1215](https://github.com/sponsors/nao1215)

### Other Ways to Contribute

- **Documentation Improvements**: Fix typos, improve clarity of explanations
- **Translations**: Translate documentation to new languages
- **Add Examples**: Provide practical sample code in `example_test.go`
- **Feature Suggestions**: Share new feature ideas (new operations, file formats) in issues

## Community

### Code of Conduct

Please refer to [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md). We expect all contributors to treat each other with respect.

### Questions and Reports

- **GitHub Issues**: Bug reports and feature suggestions

## License

Contributions to this project are considered to be released under the project's license (MIT License).

---

Thank you again for considering contributing! We sincerely look forward to your participation.
