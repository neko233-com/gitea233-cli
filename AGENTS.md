# gitea233-cli Agent Guide

## Decision Tree

```
User wants to manage repos
├── List repos → gitea233-cli repo list [org] --json
├── Create repo → gitea233-cli repo create <name> --json
├── Get repo info → gitea233-cli repo info <owner/repo> --json
└── Delete repo → gitea233-cli repo delete <owner/repo> --confirm

User wants to manage users
├── List users → gitea233-cli user list --json
├── Create user → gitea233-cli user create --username <name> --email <email> --json
└── Get user → gitea233-cli user info <username> --json

User wants to manage orgs
├── List orgs → gitea233-cli org list --json
├── Create org → gitea233-cli org create <name> --json
└── Get org → gitea233-cli org info <name> --json

User wants to manage webhooks
├── List webhooks → gitea233-cli webhook list <owner/repo> --json
├── Create webhook → gitea233-cli webhook create <owner/repo> --url <url> --json
└── Delete webhook → gitea233-cli webhook delete <owner/repo> <id>

User wants to trigger Jenkins
├── Trigger build → gitea233-cli jenkins trigger <job-path>
├── Check status → gitea233-cli jenkins status <job-path>
└── Get logs → gitea233-cli jenkins logs <job-path>
```

## JSON Output

All commands support `--json` flag for structured output. Response format:

```json
{
  "status": "ok",
  "data": { ... }
}
```

## Authentication

```bash
export GITEA_SERVER="https://gitea.neko233.com"
export GITEA_TOKEN="your-api-token"
export JENKINS_URL="http://192.168.110.42:8080"
export JENKINS_USER="root"
export JENKINS_PASS="your-password"
```

## Jenkins Integration

The Jenkins workflow uses basic auth + crumb issuer:

1. Get crumb: `GET /crumbIssuer/api/json`
2. Trigger: `POST /job/{path}/build` with `Jenkins-Crumb` header

Job paths are URL-encoded, e.g.:
- `job/服务器 Go/game-config-editor-server`

## API Reference

### Gitea API

- Repos: `/api/v1/repos/search`, `/api/v1/repos/{owner}/{repo}`
- Users: `/api/v1/users/{username}`, `/api/v1/admin/users`
- Orgs: `/api/v1/orgs/{name}`, `/api/v1/orgs/{name}/repos`
- Webhooks: `/api/v1/repos/{owner}/{repo}/hooks`
- Version: `/api/v1/version`

### Authentication

Token-based: `Authorization: token {your-token}`

## Workflow Examples

### Create repo + set webhook + trigger build

```bash
gitea233-cli repo create myorg/new-project --json
gitea233-cli webhook create myorg/new-project --url https://ci.example.com/hook
gitea233-cli jenkins trigger myorg/new-project pipeline
```

### Batch repo operations

```bash
for repo in repo1 repo2 repo3; do
  gitea233-cli repo create "myorg/$repo" --json
done
```

### Monitor Jenkins

```bash
gitea233-cli jenkins trigger myorg/repo deploy
sleep 10
gitea233-cli jenkins status myorg/repo
```
