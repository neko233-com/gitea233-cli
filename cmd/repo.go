package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var repoCmd = &cobra.Command{
	Use:   "repo",
	Short: "Repository management",
	Long:  `List, create, delete, and inspect Gitea repositories.`,
}

var repoListCmd = &cobra.Command{
	Use:   "list [org]",
	Short: "List repositories",
	Long:  `List repos for a user or organization. Without args, lists authenticated user's repos.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := NewGiteaClient(cmd)
		org, _ := cmd.Flags().GetString("org")
		page, _ := cmd.Flags().GetInt("page")
		limit, _ := cmd.Flags().GetInt("limit")

		path := fmt.Sprintf("/api/v1/repos/search?q=&page=%d&limit=%d", page, limit)
		if org != "" {
			path = fmt.Sprintf("/api/v1/orgs/%s/repos?page=%d&limit=%d", org, page, limit)
		}

		data, status, err := c.Get(path)
		if err != nil {
			return err
		}
		if status != 200 {
			return fmt.Errorf("HTTP %d: %s", status, string(data))
		}

		if jsonMode {
			printRaw(data)
		} else {
			var repos []map[string]interface{}
			if err := parseJSON(data, &repos); err == nil {
				for _, r := range repos {
					name := r["full_name"].(string)
					private := r["private"].(bool)
					vis := "public"
					if private {
						vis = "private"
					}
					fmt.Printf("%-40s %s\n", name, vis)
				}
			}
		}
		return nil
	},
}

var repoCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a repository",
	Long:  `Create a repo under authenticated user or org. Use "org/repo" format for org repos.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := mustArgs(cmd, args, 1); err != nil {
			return err
		}

		c := NewGiteaClient(cmd)
		private, _ := cmd.Flags().GetBool("private")
		description, _ := cmd.Flags().GetString("description")
		autoInit, _ := cmd.Flags().GetBool("auto-init")

		name := args[0]
		parts := strings.SplitN(name, "/", 2)

		body := map[string]interface{}{
			"name":        parts[len(parts)-1],
			"private":     private,
			"description": description,
			"auto_init":   autoInit,
		}

		path := "/api/v1/user/repos"
		if len(parts) == 2 {
			path = fmt.Sprintf("/api/v1/orgs/%s/repos", parts[0])
			body["username"] = parts[0]
		}

		data, status, err := c.Post(path, body)
		if err != nil {
			return err
		}
		if status != 201 {
			return fmt.Errorf("HTTP %d: %s", status, string(data))
		}

		if jsonMode {
			printRaw(data)
		} else {
			fmt.Printf("Created: %s\n", name)
		}
		return nil
	},
}

var repoInfoCmd = &cobra.Command{
	Use:   "info <owner/repo>",
	Short: "Get repository details",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := mustArgs(cmd, args, 1); err != nil {
			return err
		}

		c := NewGiteaClient(cmd)
		data, status, err := c.Get("/api/v1/repos/" + args[0])
		if err != nil {
			return err
		}
		if status != 200 {
			return fmt.Errorf("HTTP %d: %s", status, string(data))
		}

		if jsonMode {
			printRaw(data)
		} else {
			var repo map[string]interface{}
			if err := parseJSON(data, &repo); err == nil {
				fmt.Printf("Name:        %s\n", repo["full_name"])
				fmt.Printf("Description: %s\n", repo["description"])
				fmt.Printf("Private:     %v\n", repo["private"])
				fmt.Printf("Stars:       %v\n", repo["stargazers_count"])
				fmt.Printf("Forks:       %v\n", repo["forks_count"])
				fmt.Printf("URL:         %s\n", repo["html_url"])
			}
		}
		return nil
	},
}

var repoDeleteCmd = &cobra.Command{
	Use:   "delete <owner/repo>",
	Short: "Delete a repository",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := mustArgs(cmd, args, 1); err != nil {
			return err
		}

		c := NewGiteaClient(cmd)
		confirm, _ := cmd.Flags().GetBool("confirm")
		if !confirm {
			return fmt.Errorf("use --confirm to delete %s", args[0])
		}

		data, status, err := c.Delete("/api/v1/repos/" + args[0])
		if err != nil {
			return err
		}
		if status != 204 && status != 200 {
			return fmt.Errorf("HTTP %d: %s", status, string(data))
		}

		fmt.Printf("Deleted: %s\n", args[0])
		return nil
	},
}

func init() {
	repoListCmd.Flags().String("org", "", "organization name")
	repoListCmd.Flags().Int("page", 1, "page number")
	repoListCmd.Flags().Int("limit", 50, "results per page")

	repoCreateCmd.Flags().Bool("private", false, "private repository")
	repoCreateCmd.Flags().String("description", "", "repository description")
	repoCreateCmd.Flags().Bool("auto-init", true, "initialize with README")

	repoDeleteCmd.Flags().Bool("confirm", false, "confirm deletion")

	repoCmd.AddCommand(repoListCmd, repoCreateCmd, repoInfoCmd, repoDeleteCmd)
}

func parseJSON(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}
