package server

import (
	"context"

	"github.com/ahmidbbc/slack-mcp-extended/internal/slack"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Run starts the MCP server over stdio.
func Run(token string) error {
	client := slack.NewClient(token)

	s := mcp.NewServer(
		&mcp.Implementation{Name: "slack-mcp-extended", Version: "v1.0.0"},
		nil,
	)

	registerTools(s, client)

	return s.Run(context.Background(), mcp.NewStdioTransport())
}
