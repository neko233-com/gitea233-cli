# gitea233-cli

Agent-first CLI for controlling your Gitea server. Manages repos, users, orgs, webhooks, and Jenkins triggers.

## Install

```bash
# macOS / Linux
curl -sSL https://raw.githubusercontent.com/neko233-com/gitea233-cli/main/scripts/install.sh | bash

# Windows (PowerShell)
irm https://raw.githubusercontent.com/neko233-com/gitea233-cli/main/scripts/install.ps1 | iex

# Go
go install github.com/neko233-com/gitea233-cli@latest
```

## Quick Start

```bash
export GITEA_SERVER="https://gitea.neko233.com"
export GITEA_TOKEN="your-token"

# List repos
gitea233-cli repo list --org myorg

# Create repo
gitea233-cli repo create myorg/new-repo

# Trigger Jenkins
gitea233-cli jenkins trigger myorg/repo job-name
```

## Commands

| Command | Description |
|---------|-------------|
| `repo list [org]` | List repositories |
| `repo create <name>` | Create a repository |
| `repo info <owner/repo>` | Get repo details |
| `repo delete <owner/repo>` | Delete a repository |
| `user list` | List users |
| `user create` | Create a user |
| `user info <username>` | Get user details |
| `org list` | List organizations |
| `org create <name>` | Create an organization |
| `org info <name>` | Get org details |
| `webhook list <owner/repo>` | List webhooks |
| `webhook create <owner/repo>` | Create a webhook |
| `webhook delete <owner/repo> <id>` | Delete a webhook |
| `jenkins trigger <job-path>` | Trigger Jenkins build |
| `jenkins status <job-path>` | Get build status |
| `jenkins logs <job-path>` | Get console output |
| `jenkins open [job-path]` | Open Jenkins in browser |
| `system info` | Show system information |
| `system version` | Show CLI version |
| `agent` | Print agent decision tree |

## Flags

| Flag | Description |
|------|-------------|
| `--json` | Machine-readable JSON output |
| `--server` | Gitea server URL (or `GITEA_SERVER` env) |
| `--token` | API token (or `GITEA_TOKEN` env) |

## Environment Variables

| Variable | Description |
|----------|-------------|
| `GITEA_SERVER` | Gitea server URL |
| `GITEA_TOKEN` | Gitea API token |
| `JENKINS_URL` | Jenkins server URL |
| `JENKINS_USER` | Jenkins username |
| `JENKINS_PASS` | Jenkins password |

## Agent Automation

```bash
# List repos as JSON
gitea233-cli repo list --org myorg --json

# Create repo
gitea233-cli repo create myorg/new-repo --json

# Set webhook for CI
gitea233-cli webhook create myorg/new-repo --url https://ci.example.com/hook

# Trigger build
gitea233-cli jenkins trigger myorg/new-repo pipeline
```

## License

MIT
