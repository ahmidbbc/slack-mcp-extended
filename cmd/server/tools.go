package server

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/ahmidbbc/slack-mcp-extended/internal/slack"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerTools(s *mcp.Server, client *slack.Client) {
	registerGetMessagesWithAttachments(s, client)
	registerGetThreadWithAttachments(s, client)
	registerGetPinnedMessages(s, client)
	registerGetChannelBookmarks(s, client)
	registerGetUserPresence(s, client)
	registerGetCustomEmojis(s, client)
	registerGetFileContent(s, client)
	registerPostMessage(s, client)
	registerUpdateMessage(s, client)
	registerDeleteMessage(s, client)
	registerAddReaction(s, client)
	registerGetReactions(s, client)
}

type getMessagesInput struct {
	ChannelID string `json:"channel_id"`
	Limit     int    `json:"limit"`
	Cursor    string `json:"cursor"`
}

func registerGetMessagesWithAttachments(s *mcp.Server, client *slack.Client) {
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "get_messages_with_attachments",
			Description: "Retrieve channel message history including full attachments, blocks, and file metadata — content that the standard Slack MCP omits.",
		},
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[getMessagesInput]) (*mcp.CallToolResultFor[any], error) {
			input := params.Arguments
			if input.ChannelID == "" {
				return nil, fmt.Errorf("channel_id is required")
			}
			limit := input.Limit
			if limit <= 0 {
				limit = 10
			}
			result, err := client.GetMessagesWithAttachments(ctx, input.ChannelID, limit, input.Cursor)
			if err != nil {
				return nil, err
			}
			return jsonResult(result)
		},
	)
}

type getThreadInput struct {
	ChannelID string `json:"channel_id"`
	ThreadTS  string `json:"thread_ts"`
	Limit     int    `json:"limit"`
	Cursor    string `json:"cursor"`
}

func registerGetThreadWithAttachments(s *mcp.Server, client *slack.Client) {
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "get_thread_with_attachments",
			Description: "Retrieve a full Slack thread including all replies, attachments, and blocks.",
		},
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[getThreadInput]) (*mcp.CallToolResultFor[any], error) {
			input := params.Arguments
			if input.ChannelID == "" || input.ThreadTS == "" {
				return nil, fmt.Errorf("channel_id and thread_ts are required")
			}
			limit := input.Limit
			if limit <= 0 {
				limit = 50
			}
			result, err := client.GetThreadWithAttachments(ctx, input.ChannelID, input.ThreadTS, limit, input.Cursor)
			if err != nil {
				return nil, err
			}
			return jsonResult(result)
		},
	)
}

type channelInput struct {
	ChannelID string `json:"channel_id"`
}

func registerGetPinnedMessages(s *mcp.Server, client *slack.Client) {
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "get_pinned_messages",
			Description: "Retrieve all pinned messages in a Slack channel.",
		},
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[channelInput]) (*mcp.CallToolResultFor[any], error) {
			input := params.Arguments
			if input.ChannelID == "" {
				return nil, fmt.Errorf("channel_id is required")
			}
			result, err := client.GetPinnedMessages(ctx, input.ChannelID)
			if err != nil {
				return nil, err
			}
			return jsonResult(result)
		},
	)
}

func registerGetChannelBookmarks(s *mcp.Server, client *slack.Client) {
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "get_channel_bookmarks",
			Description: "Retrieve all bookmarks saved in a Slack channel.",
		},
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[channelInput]) (*mcp.CallToolResultFor[any], error) {
			input := params.Arguments
			if input.ChannelID == "" {
				return nil, fmt.Errorf("channel_id is required")
			}
			result, err := client.GetChannelBookmarks(ctx, input.ChannelID)
			if err != nil {
				return nil, err
			}
			return jsonResult(result)
		},
	)
}

type userInput struct {
	UserID string `json:"user_id"`
}

func registerGetUserPresence(s *mcp.Server, client *slack.Client) {
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "get_user_presence",
			Description: "Retrieve the real-time presence status of a Slack user (active, away, DND).",
		},
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[userInput]) (*mcp.CallToolResultFor[any], error) {
			input := params.Arguments
			if input.UserID == "" {
				return nil, fmt.Errorf("user_id is required")
			}
			result, err := client.GetUserPresence(ctx, input.UserID)
			if err != nil {
				return nil, err
			}
			return jsonResult(result)
		},
	)
}

func registerGetCustomEmojis(s *mcp.Server, client *slack.Client) {
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "get_custom_emojis",
			Description: "Retrieve all custom emojis defined in the Slack workspace.",
		},
		func(ctx context.Context, _ *mcp.ServerSession, _ *mcp.CallToolParamsFor[struct{}]) (*mcp.CallToolResultFor[any], error) {
			result, err := client.GetCustomEmojis(ctx)
			if err != nil {
				return nil, err
			}
			return jsonResult(result)
		},
	)
}

type fileInput struct {
	URL string `json:"url"`
}

func registerGetFileContent(s *mcp.Server, client *slack.Client) {
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "get_file_content",
			Description: "Download the content of a file shared in Slack using its private URL.",
		},
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[fileInput]) (*mcp.CallToolResultFor[any], error) {
			input := params.Arguments
			if input.URL == "" {
				return nil, fmt.Errorf("url is required")
			}
			content, err := client.GetFileContent(ctx, input.URL)
			if err != nil {
				return nil, err
			}
			return &mcp.CallToolResultFor[any]{
				Content: []mcp.Content{
					&mcp.TextContent{Text: string(content)},
				},
			}, nil
		},
	)
}

type postMessageInput struct {
	ChannelID string `json:"channel_id"`
	Text      string `json:"text"`
	ThreadTS  string `json:"thread_ts"`
}

func registerPostMessage(s *mcp.Server, client *slack.Client) {
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "post_message",
			Description: "Send a message as the bot user (claude-mcp-slack) via chat.postMessage. Supports threading with thread_ts.",
		},
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[postMessageInput]) (*mcp.CallToolResultFor[any], error) {
			input := params.Arguments
			if input.ChannelID == "" || input.Text == "" {
				return nil, fmt.Errorf("channel_id and text are required")
			}
			result, err := client.PostMessage(ctx, input.ChannelID, input.Text, input.ThreadTS)
			if err != nil {
				return nil, err
			}
			return jsonResult(result)
		},
	)
}

type updateMessageInput struct {
	ChannelID string `json:"channel_id"`
	Timestamp string `json:"timestamp"`
	Text      string `json:"text"`
}

func registerUpdateMessage(s *mcp.Server, client *slack.Client) {
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "update_message",
			Description: "Edit an existing Slack message via chat.update. Replaces the full message text.",
		},
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[updateMessageInput]) (*mcp.CallToolResultFor[any], error) {
			input := params.Arguments
			if input.ChannelID == "" || input.Timestamp == "" || input.Text == "" {
				return nil, fmt.Errorf("channel_id, timestamp, and text are required")
			}
			result, err := client.UpdateMessage(ctx, input.ChannelID, input.Timestamp, input.Text)
			if err != nil {
				return nil, err
			}
			return jsonResult(result)
		},
	)
}

type deleteMessageInput struct {
	ChannelID string `json:"channel_id"`
	Timestamp string `json:"timestamp"`
}

func registerDeleteMessage(s *mcp.Server, client *slack.Client) {
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "delete_message",
			Description: "Delete a Slack message via chat.delete. Only works for messages posted by the bot user.",
		},
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[deleteMessageInput]) (*mcp.CallToolResultFor[any], error) {
			input := params.Arguments
			if input.ChannelID == "" || input.Timestamp == "" {
				return nil, fmt.Errorf("channel_id and timestamp are required")
			}
			if err := client.DeleteMessage(ctx, input.ChannelID, input.Timestamp); err != nil {
				return nil, err
			}
			return jsonResult(map[string]string{"status": "ok"})
		},
	)
}

type reactionInput struct {
	ChannelID string `json:"channel_id"`
	Timestamp string `json:"timestamp"`
	Name      string `json:"name"`
}

func registerAddReaction(s *mcp.Server, client *slack.Client) {
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "add_reaction",
			Description: "Add an emoji reaction to a Slack message via reactions.add.",
		},
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[reactionInput]) (*mcp.CallToolResultFor[any], error) {
			input := params.Arguments
			if input.ChannelID == "" || input.Timestamp == "" || input.Name == "" {
				return nil, fmt.Errorf("channel_id, timestamp, and name are required")
			}
			if err := client.AddReaction(ctx, input.ChannelID, input.Timestamp, input.Name); err != nil {
				return nil, err
			}
			return jsonResult(map[string]string{"status": "ok"})
		},
	)
}

type getReactionsInput struct {
	ChannelID string `json:"channel_id"`
	Timestamp string `json:"timestamp"`
}

func registerGetReactions(s *mcp.Server, client *slack.Client) {
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "get_reactions",
			Description: "Get all emoji reactions on a Slack message via reactions.get. Returns each reaction name, count, and list of user IDs.",
		},
		func(ctx context.Context, _ *mcp.ServerSession, params *mcp.CallToolParamsFor[getReactionsInput]) (*mcp.CallToolResultFor[any], error) {
			input := params.Arguments
			if input.ChannelID == "" || input.Timestamp == "" {
				return nil, fmt.Errorf("channel_id and timestamp are required")
			}
			result, err := client.GetReactions(ctx, input.ChannelID, input.Timestamp)
			if err != nil {
				return nil, err
			}
			return jsonResult(result)
		},
	)
}

func jsonResult(v any) (*mcp.CallToolResultFor[any], error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return &mcp.CallToolResultFor[any]{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(data)},
		},
	}, nil
}
