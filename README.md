# Nightshift

A Go library for working with conventional commit messages.

## Features

- **Parse** conventional commit messages into structured data
- **Validate** commit messages against conventional commits specification
- **Normalize** commit messages to standard format
- **Format** commit messages with proper structure

## Installation

```bash
go get github.com/marcus/nightshift
```

## Usage

### Parse a commit message

```go
package main

import (
    "fmt"
    "github.com/marcus/nightshift/pkg/commit"
)

func main() {
    msg := "feat(api): add user authentication"

    cm, err := commit.Parse(msg)
    if err != nil {
        panic(err)
    }

    fmt.Printf("Type: %s\n", cm.Type)
    fmt.Printf("Scope: %s\n", cm.Scope)
    fmt.Printf("Subject: %s\n", cm.Subject)
}
```

### Validate a commit message

```go
cm := &commit.CommitMessage{
    Type:    commit.TypeFeat,
    Subject: "add new feature",
}

if err := cm.Validate(); err != nil {
    fmt.Printf("Validation error: %v\n", err)
}
```

### Normalize a commit message

```go
normalized, err := commit.Normalize("feat: add feature")
if err != nil {
    panic(err)
}
fmt.Println(normalized)
```

## Conventional Commits Format

This library follows the [Conventional Commits](https://www.conventionalcommits.org/) specification:

```
<type>(<scope>): <subject>

<body>

<footer>
```

### Supported Types

- `feat`: New features
- `fix`: Bug fixes
- `docs`: Documentation changes
- `style`: Code style changes (formatting, etc.)
- `refactor`: Code refactoring
- `perf`: Performance improvements
- `test`: Adding or updating tests
- `build`: Build system changes
- `ci`: CI/CD changes
- `chore`: Other changes that don't modify src or test files
- `revert`: Reverting previous commits

### Validation Rules

- Subject must start with lowercase letter
- Subject must not end with a period
- Maximum subject line length: 72 characters
- Maximum body line length: 100 characters
- Type must be one of the supported types

### Breaking Changes

Breaking changes can be indicated in two ways:

1. Using `!` after the type/scope: `feat(api)!: redesign endpoints`
2. Using `BREAKING CHANGE:` in the footer

## Examples

### Simple commit

```
feat: add user login
```

### Commit with scope

```
fix(auth): resolve JWT token validation
```

### Commit with body

```
docs: update installation guide

Add detailed instructions for Docker setup and
environment configuration.
```

### Breaking change

```
feat(api)!: redesign REST endpoints

BREAKING CHANGE: API v1 endpoints have been removed
```

### Commit with footer

```
fix(security): patch XSS vulnerability

Fixes: CVE-2023-1234
Closes: #123
```

## License

MIT
