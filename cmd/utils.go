package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
)

type GiteaClient struct {
	Server   string
	Token    string
	HTTP     *http.Client
}

func NewGiteaClient(cmd *cobra.Command) *GiteaClient {
	server, _ := cmd.Flags().GetString("server")
	token, _ := cmd.Flags().GetString("token")

	if server == "" {
		server = os.Getenv("GITEA_SERVER")
	}
	if token == "" {
		token = os.Getenv("GITEA_TOKEN")
	}

	if server == "" {
		server = "https://gitea.neko233.com"
	}
	server = strings.TrimRight(server, "/")

	return &GiteaClient{
		Server: server,
		Token:  token,
		HTTP:   &http.Client{},
	}
}

func (c *GiteaClient) Do(method, path string, body interface{}) ([]byte, int, error) {
	url := c.Server + path
	var bodyReader io.Reader

	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal body: %w", err)
		}
		bodyReader = strings.NewReader(string(jsonBody))
	}

	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("create request: %w", err)
	}

	if c.Token != "" {
		req.Header.Set("Authorization", "token "+c.Token)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("read body: %w", err)
	}

	return data, resp.StatusCode, nil
}

func (c *GiteaClient) Get(path string) ([]byte, int, error) {
	return c.Do(http.MethodGet, path, nil)
}

func (c *GiteaClient) Post(path string, body interface{}) ([]byte, int, error) {
	return c.Do(http.MethodPost, path, body)
}

func (c *GiteaClient) Put(path string, body interface{}) ([]byte, int, error) {
	return c.Do(http.MethodPut, path, body)
}

func (c *GiteaClient) Delete(path string) ([]byte, int, error) {
	return c.Do(http.MethodDelete, path, nil)
}

func printJSON(data interface{}) {
	out, _ := json.MarshalIndent(data, "", "  ")
	fmt.Println(string(out))
}

func printRaw(data []byte) {
	var out interface{}
	if err := json.Unmarshal(data, &out); err != nil {
		fmt.Println(string(data))
		return
	}
	printJSON(out)
}

func mustArgs(cmd *cobra.Command, args []string, min int) error {
	if len(args) < min {
		return fmt.Errorf("requires at least %d argument(s), got %d", min, len(args))
	}
	return nil
}

func runCmd(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}
