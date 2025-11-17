# Contributing to Glimmy

Thank you for your interest in contributing to Glimmy. This document provides guidelines for contributors.

## Project Vision

Glimmy is a terminal-based homelab manager designed to make self-hosting accessible. We use beginner-friendly terminology like "apps" instead of technical terms like "containers" to ensure everyone feels welcome.

## Development Setup

### Prerequisites

- Go 1.24 or later
- Linux environment (Alpine Linux recommended)
- containerd + nerdctl (for running apps)
- make

### Getting Started

1. Fork and clone the repository
   ```bash
   git clone https://github.com/zephyrdassouli/glimmy.git
   cd glimmy
   ```

2. Install dependencies
   ```bash
   go mod download
   ```

3. Build and run
   ```bash
   make build
   ./bin/glimmy
   ```

4. Run tests
   ```bash
   make test
   ```

## Project Structure

```
glimmy/
├── cmd/glimmy/         # Application entry point
├── internal/           # Private application code
│   ├── app/            # Core application logic and orchestration
│   ├── config/         # Configuration management
│   ├── container/      # Container runtime interface (nerdctl/containerd)
│   ├── installer/      # Installation workflow
│   ├── network/        # Network management (WiFi, Ethernet)
│   ├── services/       # Service template management
│   ├── system/         # System operations (updates, reboot)
│   └── ui/             # TUI components (Bubble Tea)
├── pkg/                # Public API
├── configs/            # Default configuration
├── templates/          # Service templates (YAML)
└── bin/                # Build output
```

## Code Style

### Go Guidelines

- Follow standard Go conventions (gofmt, go vet)
- Document all public functions and types
- Keep functions small and focused
- Use interfaces for testability

### UI/UX Guidelines

- Maintain consistency with Charmbracelet design principles
- Use the established color palette (see `internal/ui/styles.go`)
- Ensure keyboard navigation is intuitive
- Provide clear feedback for user actions

## Branching and Versioning

### Branch Strategy

Two long-lived branches:
- `main` - Always stable, always releasable
- `dev` - Integration branch for features and bug fixes

### Workflow

1. Create feature branches from `dev`
   ```bash
   git checkout dev
   git checkout -b feature/your-feature
   ```

2. Make your changes and test thoroughly

3. Submit pull request targeting `dev`

4. After PR approval and merge, changes stay in `dev` until release

### Versioning

Use Semantic Versioning: `MAJOR.MINOR.PATCH`

- MAJOR: Breaking changes
- MINOR: New features
- PATCH: Bug fixes only

### Release Process

Only maintainers create releases:

1. Merge `dev` into `main` when stable
   ```bash
   git checkout main
   git merge dev --ff-only
   ```

2. Tag the release
   ```bash
   git tag -a v1.4.0 -m "Release 1.4.0"
   git push origin main --tags
   ```

Tags should ONLY be created for public releases.

## Testing

- Write unit tests for all new functionality
- Use table-driven tests where appropriate
- Mock external dependencies
- Aim for high test coverage

```bash
make test
```

## Service Templates

When adding new service templates:

1. Follow the YAML schema in `internal/services/manager.go`
2. Include all required metadata (name, description, version, category)
3. Test the template with actual deployment
4. Document any special configuration requirements

Example structure:
```yaml
name: "service-name"
description: "Service description"
version: "1.0.0"
category: "media"
container:
  image: "image-name"
  tag: "latest"
ports:
  - host: 8080
    container: 80
    protocol: tcp
```

## License

By contributing to Glimmy, you agree that your contributions will be licensed under the GNU General Public License v3.0 (GPLv3).
