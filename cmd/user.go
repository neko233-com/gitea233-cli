package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var userCmd = &cobra.Command{
	Use:   "user",
	Short: "User management",
	Long:  `List, create, and inspect Gitea users.`,
}

var userListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all users",
	RunE: func(cmd *cobra.Command, args []string) error {
		c := NewGiteaClient(cmd)
		page, _ := cmd.Flags().GetInt("page")
		limit, _ := cmd.Flags().GetInt("limit")

		data, status, err := c.Get(fmt.Sprintf("/api/v1/admin/users?page=%d&limit=%d", page, limit))
		if err != nil {
			return err
		}
		if status != 200 {
			return fmt.Errorf("HTTP %d: %s", status, string(data))
		}

		if jsonMode {
			printRaw(data)
		} else {
			var users []map[string]interface{}
			if err := parseJSON(data, &users); err == nil {
				for _, u := range users {
					fmt.Printf("%-20s %s\n", u["login"], u["email"])
				}
			}
		}
		return nil
	},
}

var userCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a user",
	RunE: func(cmd *cobra.Command, args []string) error {
		c := NewGiteaClient(cmd)
		username, _ := cmd.Flags().GetString("username")
		email, _ := cmd.Flags().GetString("email")
		password, _ := cmd.Flags().GetString("password")

		if username == "" {
			return fmt.Errorf("--username is required")
		}

		body := map[string]interface{}{
			"username": username,
			"email":    email,
			"password": password,
		}

		data, status, err := c.Post("/api/v1/admin/users", body)
		if err != nil {
			return err
		}
		if status != 201 {
			return fmt.Errorf("HTTP %d: %s", status, string(data))
		}

		if jsonMode {
			printRaw(data)
		} else {
			fmt.Printf("Created user: %s\n", username)
		}
		return nil
	},
}

var userGetCmd = &cobra.Command{
	Use:   "info <username>",
	Short: "Get user details",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := mustArgs(cmd, args, 1); err != nil {
			return err
		}

		c := NewGiteaClient(cmd)
		data, status, err := c.Get("/api/v1/users/" + args[0])
		if err != nil {
			return err
		}
		if status != 200 {
			return fmt.Errorf("HTTP %d: %s", status, string(data))
		}

		if jsonMode {
			printRaw(data)
		} else {
			var user map[string]interface{}
			if err := parseJSON(data, &user); err == nil {
				fmt.Printf("Username:  %s\n", user["login"])
				fmt.Printf("Email:     %s\n", user["email"])
				fmt.Printf("Admin:     %v\n", user["is_admin"])
				fmt.Printf("Created:   %s\n", user["created_at"])
			}
		}
		return nil
	},
}

func init() {
	userListCmd.Flags().Int("page", 1, "page number")
	userListCmd.Flags().Int("limit", 50, "results per page")

	userCreateCmd.Flags().String("username", "", "username")
	userCreateCmd.Flags().String("email", "", "email")
	userCreateCmd.Flags().String("password", "", "password")

	userCmd.AddCommand(userListCmd, userCreateCmd, userGetCmd)
}
