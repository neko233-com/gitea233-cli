package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var webhookCmd = &cobra.Command{
	Use:   "webhook",
	Short: "Webhook management",
	Long:  `List, create, and manage repository webhooks.`,
}

var webhookListCmd = &cobra.Command{
	Use:   "list <owner/repo>",
	Short: "List webhooks for a repository",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := mustArgs(cmd, args, 1); err != nil {
			return err
		}

		c := NewGiteaClient(cmd)
		data, status, err := c.Get("/api/v1/repos/" + args[0] + "/hooks")
		if err != nil {
			return err
		}
		if status != 200 {
			return fmt.Errorf("HTTP %d: %s", status, string(data))
		}

		if jsonMode {
			printRaw(data)
		} else {
			var hooks []map[string]interface{}
			if err := parseJSON(data, &hooks); err == nil {
				for _, h := range hooks {
					config := h["config"].(map[string]interface{})
					fmt.Printf("ID: %-6d URL: %s Events: %v\n", h["id"], config["url"], h["events"])
				}
			}
		}
		return nil
	},
}

var webhookCreateCmd = &cobra.Command{
	Use:   "create <owner/repo>",
	Short: "Create a webhook",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := mustArgs(cmd, args, 1); err != nil {
			return err
		}

		c := NewGiteaClient(cmd)
		url, _ := cmd.Flags().GetString("url")
		events, _ := cmd.Flags().GetStringSlice("events")
		secret, _ := cmd.Flags().GetString("secret")
		active, _ := cmd.Flags().GetBool("active")

		if url == "" {
			return fmt.Errorf("--url is required")
		}

		if len(events) == 0 {
			events = []string{"push"}
		}

		body := map[string]interface{}{
			"active": active,
			"config": map[string]interface{}{
				"url":          url,
				"content_type": "json",
				"secret":       secret,
			},
			"events": events,
		}

		data, status, err := c.Post("/api/v1/repos/"+args[0]+"/hooks", body)
		if err != nil {
			return err
		}
		if status != 201 {
			return fmt.Errorf("HTTP %d: %s", status, string(data))
		}

		if jsonMode {
			printRaw(data)
		} else {
			var hook map[string]interface{}
			if err := parseJSON(data, &hook); err == nil {
				fmt.Printf("Created webhook ID: %v\n", hook["id"])
			}
		}
		return nil
	},
}

var webhookDeleteCmd = &cobra.Command{
	Use:   "delete <owner/repo> <hook-id>",
	Short: "Delete a webhook",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := mustArgs(cmd, args, 2); err != nil {
			return err
		}

		c := NewGiteaClient(cmd)
		path := fmt.Sprintf("/api/v1/repos/%s/hooks/%s", args[0], args[1])

		data, status, err := c.Delete(path)
		if err != nil {
			return err
		}
		if status != 204 && status != 200 {
			return fmt.Errorf("HTTP %d: %s", status, string(data))
		}

		fmt.Printf("Deleted webhook %s from %s\n", args[1], args[0])
		return nil
	},
}

func init() {
	webhookCreateCmd.Flags().String("url", "", "webhook URL (required)")
	webhookCreateCmd.Flags().StringSlice("events", []string{"push"}, "events to trigger on")
	webhookCreateCmd.Flags().String("secret", "", "webhook secret")
	webhookCreateCmd.Flags().Bool("active", true, "webhook active")

	webhookCmd.AddCommand(webhookListCmd, webhookCreateCmd, webhookDeleteCmd)
}
