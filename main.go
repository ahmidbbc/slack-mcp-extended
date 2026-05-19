package main

import (
	"fmt"
	"os"

	"github.com/ahmidbbc/slack-mcp-extended/cmd/server"
	"github.com/spf13/cobra"
)

func main() {
	var token string

	root := &cobra.Command{
		Use:   "slack-mcp-extended",
		Short: "Extended Slack MCP server with full attachment and block support",
		RunE: func(cmd *cobra.Command, args []string) error {
			if token == "" {
				token = os.Getenv("SLACK_TOKEN")
			}
			if token == "" {
				return fmt.Errorf("Slack token required: use --token or SLACK_TOKEN env var")
			}
			return server.Run(token)
		},
	}

	root.Flags().StringVar(&token, "token", "", "Slack bot token (xoxb-...)")

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
