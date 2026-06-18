package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	cfgFile  string
	version  = "dev"
	jsonMode bool
)

var rootCmd = &cobra.Command{
	Use:   "gitea233-cli",
	Short: "Gitea server management CLI for agents",
	Long: `gitea233-cli - Agent-first Gitea server control tool.

Manages repos, users, orgs, webhooks, and Jenkins triggers.
All commands support --json for machine-readable output.`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: $HOME/.gitea233-cli.yaml)")
	rootCmd.PersistentFlags().BoolVar(&jsonMode, "json", false, "output as JSON (agent-friendly)")
	rootCmd.PersistentFlags().String("server", "", "Gitea server URL (or GITEA_SERVER env)")
	rootCmd.PersistentFlags().String("token", "", "Gitea API token (or GITEA_TOKEN env)")
}
