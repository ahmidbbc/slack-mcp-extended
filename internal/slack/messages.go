package slack

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
)

// Attachment represents a Slack message attachment.
type Attachment struct {
	ID        int    `json:"id"`
	Color     string `json:"color"`
	Fallback  string `json:"fallback"`
	Title     string `json:"title"`
	TitleLink string `json:"title_link"`
	Text      string `json:"text"`
	Footer    string `json:"footer"`
	ImageURL  string `json:"image_url"`
	Fields    []struct {
		Title string `json:"title"`
		Value string `json:"value"`
		Short bool   `json:"short"`
	} `json:"fields"`
}

// Block represents a Slack block kit block.
type Block struct {
	Type string          `json:"type"`
	Raw  json.RawMessage `json:"-"`
}

// Message represents a Slack message with full attachment and block data.
type Message struct {
	TS          string            `json:"ts"`
	User        string            `json:"user"`
	BotID       string            `json:"bot_id"`
	Text        string            `json:"text"`
	Type        string            `json:"type"`
	Attachments []Attachment      `json:"attachments"`
	Blocks      []json.RawMessage `json:"blocks"`
	Files       []File            `json:"files"`
}

// File represents a file shared in a Slack message.
type File struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Title    string `json:"title"`
	Mimetype string `json:"mimetype"`
	FileType string `json:"filetype"`
	Size     int    `json:"size"`
	URLPrivate string `json:"url_private"`
}

// MessagesResponse is the response from conversations.history.
type MessagesResponse struct {
	Messages        []Message `json:"messages"`
	HasMore         bool      `json:"has_more"`
	ResponseMetadata struct {
		NextCursor string `json:"next_cursor"`
	} `json:"response_metadata"`
}

// GetMessagesWithAttachments retrieves channel history with full attachments and blocks.
func (c *Client) GetMessagesWithAttachments(ctx context.Context, channelID string, limit int, cursor string) (*MessagesResponse, error) {
	params := url.Values{}
	params.Set("channel", channelID)
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	if cursor != "" {
		params.Set("cursor", cursor)
	}

	body, err := c.get(ctx, "conversations.history", params)
	if err != nil {
		return nil, err
	}

	var result MessagesResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetThreadWithAttachments retrieves a thread with full attachments and blocks.
func (c *Client) GetThreadWithAttachments(ctx context.Context, channelID, threadTS string, limit int, cursor string) (*MessagesResponse, error) {
	params := url.Values{}
	params.Set("channel", channelID)
	params.Set("ts", threadTS)
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	if cursor != "" {
		params.Set("cursor", cursor)
	}

	body, err := c.get(ctx, "conversations.replies", params)
	if err != nil {
		return nil, err
	}

	var result MessagesResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
