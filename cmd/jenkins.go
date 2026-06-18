package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type JenkinsClient struct {
	URL      string
	User     string
	Pass     string
	HTTP     *http.Client
}

func NewJenkinsClient() *JenkinsClient {
	url := os.Getenv("JENKINS_URL")
	user := os.Getenv("JENKINS_USER")
	pass := os.Getenv("JENKINS_PASS")

	if url == "" {
		url = "http://192.168.110.42:8080"
	}

	return &JenkinsClient{
		URL:  strings.TrimRight(url, "/"),
		User: user,
		Pass: pass,
		HTTP: &http.Client{Timeout: 30 * time.Second},
	}
}

func (j *JenkinsClient) GetCrumb() (string, string, error) {
	req, err := http.NewRequest("GET", j.URL+"/crumbIssuer/api/json", nil)
	if err != nil {
		return "", "", err
	}
	req.SetBasicAuth(j.User, j.Pass)

	resp, err := j.HTTP.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return "", "", fmt.Errorf("crumb request failed: %d %s", resp.StatusCode, string(body))
	}

	var crumbResp struct {
		Crumb             string `json:"crumb"`
		CrumbRequestField string `json:"crumbRequestField"`
	}
	if err := json.Unmarshal(body, &crumbResp); err != nil {
		return "", "", err
	}

	return crumbResp.CrumbRequestField, crumbResp.Crumb, nil
}

func (j *JenkinsClient) TriggerBuild(jobPath string) error {
	crumbField, crumbValue, err := j.GetCrumb()
	if err != nil {
		return fmt.Errorf("get crumb: %w", err)
	}

	url := fmt.Sprintf("%s/job/%s/build", j.URL, jobPath)
	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		return err
	}
	req.SetBasicAuth(j.User, j.Pass)
	req.Header.Set(crumbField, crumbValue)

	resp, err := j.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 201 && resp.StatusCode != 302 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("trigger failed: %d %s", resp.StatusCode, string(body))
	}

	return nil
}

func (j *JenkinsClient) GetStatus(jobPath string) (string, error) {
	url := fmt.Sprintf("%s/job/%s/lastBuild/api/json?tree=result,number,url", j.URL, jobPath)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	req.SetBasicAuth(j.User, j.Pass)

	resp, err := j.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("status request failed: %d", resp.StatusCode)
	}

	var build struct {
		Result string `json:"result"`
		Number int    `json:"number"`
		URL    string `json:"url"`
	}
	if err := json.Unmarshal(body, &build); err != nil {
		return "", err
	}

	return fmt.Sprintf("Build #%d: %s (%s)", build.Number, build.Result, build.URL), nil
}

var jenkinsCmd = &cobra.Command{
	Use:   "jenkins",
	Short: "Jenkins integration",
	Long:  `Trigger and monitor Jenkins builds.`,
}

var jenkinsTriggerCmd = &cobra.Command{
	Use:   "trigger <job-path>",
	Short: "Trigger a Jenkins build",
	Long:  `Trigger a Jenkins build. Job path is the URL path like "server/job/game-config-editor-server".`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := mustArgs(cmd, args, 1); err != nil {
			return err
		}

		j := NewJenkinsClient()
		if err := j.TriggerBuild(args[0]); err != nil {
			return err
		}

		if jsonMode {
			printJSON(map[string]string{"status": "triggered", "job": args[0]})
		} else {
			fmt.Printf("Jenkins build triggered: %s\n", args[0])
		}
		return nil
	},
}

var jenkinsStatusCmd = &cobra.Command{
	Use:   "status <job-path>",
	Short: "Get Jenkins build status",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := mustArgs(cmd, args, 1); err != nil {
			return err
		}

		j := NewJenkinsClient()
		status, err := j.GetStatus(args[0])
		if err != nil {
			return err
		}

		fmt.Println(status)
		return nil
	},
}

var jenkinsLogsCmd = &cobra.Command{
	Use:   "logs <job-path>",
	Short: "Get Jenkins build console output",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := mustArgs(cmd, args, 1); err != nil {
			return err
		}

		j := NewJenkinsClient()
		url := fmt.Sprintf("%s/job/%s/lastBuild/consoleText", j.URL, args[0])
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return err
		}
		req.SetBasicAuth(j.User, j.Pass)

		resp, err := j.HTTP.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)
		fmt.Println(string(body))
		return nil
	},
}

var jenkinsOpenCmd = &cobra.Command{
	Use:   "open [job-path]",
	Short: "Open Jenkins in browser",
	RunE: func(cmd *cobra.Command, args []string) error {
		j := NewJenkinsClient()
		url := j.URL
		if len(args) > 0 {
			url += "/job/" + args[0]
		}

		var cmd2 *exec.Cmd
		switch os := "darwin"; os {
		case "darwin":
			cmd2 = exec.Command("open", url)
		case "linux":
			cmd2 = exec.Command("xdg-open", url)
		default:
			cmd2 = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
		}

		fmt.Printf("Opening: %s\n", url)
		return cmd2.Start()
	},
}

func init() {
	jenkinsCmd.AddCommand(jenkinsTriggerCmd, jenkinsStatusCmd, jenkinsLogsCmd, jenkinsOpenCmd)
}
