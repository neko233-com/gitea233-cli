package cmd

func init() {
	rootCmd.AddCommand(
		repoCmd,
		userCmd,
		orgCmd,
		webhookCmd,
		jenkinsCmd,
		systemCmd,
		agentCmd,
	)
}
