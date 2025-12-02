# Contributing to AevovOP

Thank you for your interest in contributing to AevovOP! This document provides guidelines for contributing to the project.

---

## 📋 Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Setup](#development-setup)
- [How to Contribute](#how-to-contribute)
- [Code Style](#code-style)
- [Testing](#testing)
- [Pull Request Process](#pull-request-process)
- [Community](#community)

---

## 📜 Code of Conduct

This project adheres to a Code of Conduct. By participating, you are expected to uphold this code. Please be respectful and constructive in all interactions.

**Key Principles:**
- Be welcoming and inclusive
- Be respectful of differing viewpoints
- Accept constructive criticism gracefully
- Focus on what is best for the community
- Show empathy towards other community members

---

## 🚀 Getting Started

### Prerequisites

- **Go 1.21+**: [Install Go](https://go.dev/doc/install)
- **Git**: [Install Git](https://git-scm.com/downloads)
- **Docker** (optional): [Install Docker](https://docs.docker.com/get-docker/)

### Fork and Clone

```bash
# Fork the repository on GitHub
# Then clone your fork
git clone https://github.com/YOUR_USERNAME/aev-dev.git
cd aev-dev/aevovop

# Add upstream remote
git remote add upstream https://github.com/Jesse-wakandaisland/aev-dev.git
```

---

## 💻 Development Setup

### 1. Install Dependencies

```bash
cd aevovop
go mod download
```

### 2. Run the Application

```bash
# Development mode
go run main.go serve

# Or use Makefile
make run
```

### 3. Verify Setup

```bash
# Check health endpoint
curl http://localhost:8090/api/health

# Should return:
# {"status":"healthy","version":"2.0.0","name":"AevovOP - Aevov Optimized Platform"}
```

### 4. Database Migrations

Migrations run automatically on startup. To manually migrate:

```bash
go run main.go migrate
```

---

## 🤝 How to Contribute

### Types of Contributions

We welcome many types of contributions:

1. **🐛 Bug Reports**
   - Search existing issues first
   - Use the bug report template
   - Include reproduction steps
   - Provide system information

2. **✨ Feature Requests**
   - Check if already requested
   - Use the feature request template
   - Explain the use case
   - Describe expected behavior

3. **📝 Documentation**
   - Fix typos or errors
   - Improve clarity
   - Add examples
   - Translate documentation

4. **💻 Code Contributions**
   - Bug fixes
   - New features
   - Performance improvements
   - Test coverage

5. **🔒 Security**
   - See [SECURITY.md](SECURITY.md) for reporting vulnerabilities
   - Never open public issues for security problems

### Finding Work

- Check [Issues](../../issues) labeled `good first issue`
- Look for `help wanted` labels
- Review the [project roadmap](../../projects)
- Ask in [Discussions](../../discussions)

---

## 🎨 Code Style

### Go Style Guide

We follow the official Go style guide with some additions:

#### Formatting

```bash
# Format code
go fmt ./...
gofmt -s -w .

# Or use Makefile
make fmt
```

#### Naming Conventions

```go
// Good
func ProcessRequest(req *Request) error { }
type UserAccount struct { }
const MaxRetries = 3

// Bad
func process_request(req *Request) error { }
type user_account struct { }
const max_retries = 3
```

#### Error Handling

```go
// Good - wrap errors with context
if err != nil {
    return fmt.Errorf("failed to process request: %w", err)
}

// Bad - lose error context
if err != nil {
    return err
}
```

#### Comments

```go
// Good - explain WHY, not WHAT
// Cache the result to avoid expensive recalculation
cache.Set(key, value)

// Bad - state the obvious
// Set the cache
cache.Set(key, value)
```

#### Package Organization

```
internal/
├── handlers/    # HTTP handlers
├── pattern/     # Pattern engine
├── inference/   # Inference engine
├── security/    # Security system
├── storage/     # Storage layer
├── consensus/   # Consensus protocol
├── network/     # Network layer
├── rewards/     # Rewards system
└── analytics/   # Analytics system
```

---

## 🧪 Testing

### Running Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific package
go test ./internal/security/...

# Verbose output
go test -v ./...

# Or use Makefile
make test
make test-coverage
```

### Writing Tests

```go
package security_test

import (
    "testing"
    "github.com/aevov/aevovop/internal/security"
)

func TestScanner_DetectMemoryAnomalies(t *testing.T) {
    scanner := security.NewScanner(nil)

    proc := security.ProcessInfo{
        PID: 1234,
        MemoryRegions: []security.MemoryRegion{
            {IsExecutable: true, IsWritable: true, Protection: "RWX"},
        },
    }

    detections := scanner.DetectMemoryAnomalies(proc)

    if len(detections) == 0 {
        t.Error("Expected to detect RWX memory region")
    }

    if detections[0].Level != security.ThreatLevelHigh {
        t.Errorf("Expected high threat level, got %s", detections[0].Level)
    }
}
```

### Test Coverage Goals

- Critical paths: 80%+ coverage
- Security functions: 90%+ coverage
- API handlers: 70%+ coverage

---

## 🔄 Pull Request Process

### Before Submitting

1. **Create a branch**
   ```bash
   git checkout -b feature/my-new-feature
   # or
   git checkout -b fix/bug-description
   ```

2. **Make changes**
   - Write clean, documented code
   - Follow the style guide
   - Add tests if applicable
   - Update documentation

3. **Test locally**
   ```bash
   make test
   make fmt
   go vet ./...
   ```

4. **Commit with clear messages**
   ```bash
   git commit -m "feat: add security scan scheduling"
   git commit -m "fix: correct memory leak in process monitor"
   git commit -m "docs: update API reference for security endpoints"
   ```

   **Commit Format:**
   - `feat:` - New feature
   - `fix:` - Bug fix
   - `docs:` - Documentation only
   - `style:` - Formatting changes
   - `refactor:` - Code restructuring
   - `test:` - Adding tests
   - `chore:` - Maintenance tasks

### Submitting PR

1. **Push to your fork**
   ```bash
   git push origin feature/my-new-feature
   ```

2. **Create Pull Request**
   - Go to GitHub and create PR
   - Fill out the PR template
   - Link related issues
   - Describe changes clearly

3. **PR Checklist**
   - [ ] Tests pass locally
   - [ ] Code is formatted (`make fmt`)
   - [ ] Documentation updated
   - [ ] Commit messages are clear
   - [ ] No merge conflicts
   - [ ] Screenshots/examples (if UI change)

### Review Process

1. **Automated Checks**
   - CI/CD pipeline runs tests
   - Linting checks pass
   - Build succeeds

2. **Code Review**
   - Maintainers review code
   - Address feedback promptly
   - Discussion in PR comments

3. **Approval & Merge**
   - At least 1 maintainer approval required
   - All checks must pass
   - Maintainer will merge

---

## 🌟 Community

### Communication Channels

- **GitHub Issues**: Bug reports and feature requests
- **GitHub Discussions**: Questions, ideas, and general discussion
- **Discord**: Real-time chat (coming soon)
- **Twitter**: [@AevovOP](https://twitter.com/AevovOP) - Updates and announcements

### Getting Help

- Check [documentation](README.md)
- Search [existing issues](../../issues)
- Ask in [Discussions](../../discussions)
- Join Discord community

### Recognition

Contributors are recognized in:
- Release notes
- ACKNOWLEDGMENTS.md
- GitHub contributors page

---

## 📚 Additional Resources

### Documentation

- [README.md](README.md) - Project overview
- [API_REFERENCE.md](API_REFERENCE.md) - Complete API docs
- [DEPLOYMENT.md](DEPLOYMENT.md) - Deployment guide
- [SECURITY.md](SECURITY.md) - Security policy

### Learning Resources

- [Go Documentation](https://go.dev/doc/)
- [PocketBase Documentation](https://pocketbase.io/docs/)
- [MITRE ATT&CK](https://attack.mitre.org/)

---

## ❓ Questions?

If you have questions about contributing:

1. Check the [FAQ](../../wiki/FAQ)
2. Search [Discussions](../../discussions)
3. Open a new [Discussion](../../discussions/new)
4. Ask in Discord

---

## 🎉 Thank You!

Every contribution matters, no matter how small. Thank you for helping make AevovOP better!

**Happy coding! 🚀**
