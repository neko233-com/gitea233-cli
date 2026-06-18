package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var orgCmd = &cobra.Command{
	Use:   "org",
	Short: "Organization management",
	Long:  `List, create, and inspect Gitea organizations.`,
}

var orgListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all organizations",
	RunE: func(cmd *cobra.Command, args []string) error {
		c := NewGiteaClient(cmd)
		page, _ := cmd.Flags().GetInt("page")
		limit, _ := cmd.Flags().GetInt("limit")

		data, status, err := c.Get(fmt.Sprintf("/api/v1/orgs?page=%d&limit=%d", page, limit))
		if err != nil {
			return err
		}
		if status != 200 {
			return fmt.Errorf("HTTP %d: %s", status, string(data))
		}

		if jsonMode {
			printRaw(data)
		} else {
			var orgs []map[string]interface{}
			if err := parseJSON(data, &orgs); err == nil {
				for _, o := range orgs {
					fmt.Printf("%-20s %s\n", o["name"], o["description"])
				}
			}
		}
		return nil
	},
}

var orgCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create an organization",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := mustArgs(cmd, args, 1); err != nil {
			return err
		}

		c := NewGiteaClient(cmd)
		description, _ := cmd.Flags().GetString("description")
		fullName, _ := cmd.Flags().GetString("full-name")

		body := map[string]interface{}{
			"name":        args[0],
			"description": description,
			"full_name":   fullName,
		}

		data, status, err := c.Post("/api/v1/orgs", body)
		if err != nil {
			return err
		}
		if status != 201 {
			return fmt.Errorf("HTTP %d: %s", status, string(data))
		}

		if jsonMode {
			printRaw(data)
		} else {
			fmt.Printf("Created org: %s\n", args[0])
		}
		return nil
	},
}

var orgInfoCmd = &cobra.Command{
	Use:   "info <name>",
	Short: "Get organization details",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := mustArgs(cmd, args, 1); err != nil {
			return err
		}

		c := NewGiteaClient(cmd)
		data, status, err := c.Get("/api/v1/orgs/" + args[0])
		if err != nil {
			return err
		}
		if status != 200 {
			return fmt.Errorf("HTTP %d: %s", status, string(data))
		}

		if jsonMode {
			printRaw(data)
		} else {
			var org map[string]interface{}
			if err := parseJSON(data, &org); err == nil {
				fmt.Printf("Name:        %s\n", org["name"])
				fmt.Printf("Full Name:   %s\n", org["full_name"])
				fmt.Printf("Description: %s\n", org["description"])
				fmt.Printf("Members:     %v\n", org["members_count"])
				fmt.Printf("Repos:       %v\n", org["repos_count"])
			}
		}
		return nil
	},
}

func init() {
	orgListCmd.Flags().Int("page", 1, "page number")
	orgListCmd.Flags().Int("limit", 50, "results per page")

	orgCreateCmd.Flags().String("description", "", "organization description")
	orgCreateCmd.Flags().String("full-name", "", "organization full name")

	orgCmd.AddCommand(orgListCmd, orgCreateCmd, orgInfoCmd)
}
