package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var agentCmd = &cobra.Command{
	Use:   "agent",
	Short: "Print agent decision tree",
	Long:  `Outputs a structured guide for AI agents on available commands and when to use them.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		guide := `
# gitea233-cli Agent Decision Tree

## Quick Reference

| Intent | Command | Example |
|--------|---------|---------|
| List repos | repo list | gitea233-cli repo list --org myorg |
| Create repo | repo create | gitea233-cli repo create org/repo-name |
| Delete repo | repo delete | gitea233-cli repo delete owner/repo |
| Get repo info | repo info | gitea233-cli repo info owner/repo |
| List users | user list | gitea233-cli user list |
| Create user | user create | gitea233-cli user create --username bob |
| List orgs | org list | gitea233-cli org list |
| Create org | org create | gitea233-cli org create myorg |
| Manage webhooks | webhook list | gitea233-cli webhook list owner/repo |
| Trigger Jenkins | jenkins trigger | gitea233-cli jenkins trigger owner/repo job-name |
| System info | system info | gitea233-cli system info |

## Flags

All commands support:
  --json        Machine-readable JSON output
  --server      Gitea server URL (default: https://gitea.neko233.com)
  --token       API token (or GITEA_TOKEN env)

## Environment Variables

  GITEA_SERVER  Server URL
  GITEA_TOKEN   API token
  JENKINS_URL   Jenkins server URL
  JENKINS_USER  Jenkins username
  JENKINS_PASS  Jenkins password

## Workflow: Agent Automation

1. Authenticate: export GITEA_TOKEN="your-token"
2. List repos: gitea233-cli repo list --org myorg --json
3. Create repo: gitea233-cli repo create myorg/new-repo --json
4. Set webhook: gitea233-cli webhook create myorg/new-repo --url https://ci.example.com/hook
5. Trigger build: gitea233-cli jenkins trigger myorg/new-repo pipeline-name

## Workflow: Jenkins CI Integration

1. Trigger: gitea233-cli jenkins trigger owner/repo job-name
2. Check status: gitea233-cli jenkins status owner/repo job-name
3. Get logs: gitea233-cli jenkins logs owner/repo job-name
`
		fmt.Println(guide)
		return nil
	},
}

func printAgentGuide() {
	guide := `
# gitea233-cli Agent Decision Tree

## Quick Reference

| Intent | Command | Example |
|--------|---------|---------|
| List repos | repo list | gitea233-cli repo list --org myorg |
| Create repo | repo create | gitea233-cli repo create org/repo-name |
| Delete repo | repo delete | gitea233-cli repo delete owner/repo |
| Get repo info | repo info | gitea233-cli repo info owner/repo |
| List users | user list | gitea233-cli user list |
| Create user | user create | gitea233-cli user create --username bob |
| List orgs | org list | gitea233-cli org list |
| Create org | org create | gitea233-cli org create myorg |
| Manage webhooks | webhook list | gitea233-cli webhook list owner/repo |
| Trigger Jenkins | jenkins trigger | gitea233-cli jenkins trigger owner/repo job-name |
| System info | system info | gitea233-cli system info |

## Flags

All commands support:
  --json        Machine-readable JSON output
  --server      Gitea server URL (default: https://gitea.neko233.com)
  --token       API token (or GITEA_TOKEN env)

## Environment Variables

  GITEA_SERVER  Server URL
  GITEA_TOKEN   API token
  JENKINS_URL   Jenkins server URL
  JENKINS_USER  Jenkins username
  JENKINS_PASS  Jenkins password

## Workflow: Agent Automation

1. Authenticate: export GITEA_TOKEN="your-token"
2. List repos: gitea233-cli repo list --org myorg --json
3. Create repo: gitea233-cli repo create myorg/new-repo --json
4. Set webhook: gitea233-cli webhook create myorg/new-repo --url https://ci.example.com/hook
5. Trigger build: gitea233-cli jenkins trigger myorg/new-repo pipeline-name

## Workflow: Jenkins CI Integration

1. Trigger: gitea233-cli jenkins trigger owner/repo job-name
2. Check status: gitea233-cli jenkins status owner/repo job-name
3. Get logs: gitea233-cli jenkins logs owner/repo job-name
`
	fmt.Fprintln(os.Stderr, guide)
}
