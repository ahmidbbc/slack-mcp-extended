package slack

import (
	"context"
	"encoding/json"
	"net/url"
)

// PinnedItem represents a pinned message in a channel.
type PinnedItem struct {
	Type    string  `json:"type"`
	Message Message `json:"message"`
	Created int64   `json:"created"`
}

// PinnedResponse is the response from pins.list.
type PinnedResponse struct {
	Items []PinnedItem `json:"items"`
}

// Bookmark represents a channel bookmark.
type Bookmark struct {
	ID        string `json:"id"`
	ChannelID string `json:"channel_id"`
	Title     string `json:"title"`
	Type      string `json:"type"`
	Link      string `json:"link"`
	Emoji     string `json:"emoji"`
}

// BookmarksResponse is the response from bookmarks.list.
type BookmarksResponse struct {
	Bookmarks []Bookmark `json:"bookmarks"`
}

// GetPinnedMessages retrieves pinned messages from a channel.
func (c *Client) GetPinnedMessages(ctx context.Context, channelID string) (*PinnedResponse, error) {
	params := url.Values{}
	params.Set("channel", channelID)

	body, err := c.get(ctx, "pins.list", params)
	if err != nil {
		return nil, err
	}

	var result PinnedResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetChannelBookmarks retrieves bookmarks from a channel.
func (c *Client) GetChannelBookmarks(ctx context.Context, channelID string) (*BookmarksResponse, error) {
	params := url.Values{}
	params.Set("channel_id", channelID)

	body, err := c.get(ctx, "bookmarks.list", params)
	if err != nil {
		return nil, err
	}

	var result BookmarksResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
