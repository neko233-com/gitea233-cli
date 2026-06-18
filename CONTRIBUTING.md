# Contributing

## Development

```bash
# Build
go build -o gitea233-cli .

# Run
./gitea233-cli --help

# Test
go test ./...

# Lint
golangci-lint run
```

## Release

```bash
# Tag and push
git tag v0.1.0
git push origin v0.1.0
```

GitHub Actions will automatically build and release binaries.

## Project Structure

```
gitea233-cli/
├── cmd/              # CLI commands (Cobra)
│   ├── root.go       # Root command
│   ├── commands.go   # Command registration
│   ├── utils.go      # Shared utilities
│   ├── agent.go      # Agent decision tree
│   ├── repo.go       # Repository management
│   ├── user.go       # User management
│   ├── org.go        # Organization management
│   ├── webhook.go    # Webhook management
│   ├── jenkins.go    # Jenkins integration
│   └── system.go     # System information
├── scripts/          # Install scripts
├── docs/             # HTML documentation
├── .github/          # CI/CD workflows
├── main.go           # Entry point
├── go.mod            # Go module
├── .goreleaser.yaml  # Release config
├── AGENTS.md         # Agent guide
├── llms.txt          # LLM index
└── version.txt       # Version string
```
