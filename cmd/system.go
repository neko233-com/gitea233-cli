package cmd

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
)

var systemCmd = &cobra.Command{
	Use:   "system",
	Short: "System and server information",
	Long:  `Get Gitea server and local system information.`,
}

var systemInfoCmd = &cobra.Command{
	Use:   "info",
	Short: "Show system information",
	RunE: func(cmd *cobra.Command, args []string) error {
		c := NewGiteaClient(cmd)

		serverInfo, _, _ := c.Get("/api/v1/version")

		fmt.Printf("Platform:    %s/%s\n", runtime.GOOS, runtime.GOARCH)
		fmt.Printf("Go version:  %s\n", runtime.Version())
		fmt.Printf("Gitea URL:   %s\n", c.Server)
		if c.Token != "" {
			fmt.Printf("Token:       set\n")
		} else {
			fmt.Printf("Token:       not set\n")
		}

		if len(serverInfo) > 0 {
			fmt.Printf("Gitea:       %s\n", string(serverInfo))
		}

		return nil
	},
}

var systemVersionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show CLI version",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Printf("gitea233-cli %s %s/%s\n", version, runtime.GOOS, runtime.GOARCH)
		return nil
	},
}

func init() {
	systemCmd.AddCommand(systemInfoCmd, systemVersionCmd)
}
