package slack

import (
	"context"
	"encoding/json"
	"net/url"
)

// Presence represents a user's presence status.
type Presence struct {
	Presence        string `json:"presence"`
	Online          bool   `json:"online"`
	AutoAway        bool   `json:"auto_away"`
	ManualAway      bool   `json:"manual_away"`
	ConnectionCount int    `json:"connection_count"`
	LastActivity    int64  `json:"last_activity"`
}

// CustomEmoji represents a custom emoji in the workspace.
type CustomEmoji struct {
	Name string
	URL  string
}

// CustomEmojisResponse is the response from emoji.list.
type CustomEmojisResponse struct {
	Emoji map[string]string `json:"emoji"`
}

// GetUserPresence retrieves the presence status of a user.
func (c *Client) GetUserPresence(ctx context.Context, userID string) (*Presence, error) {
	params := url.Values{}
	params.Set("user", userID)

	body, err := c.get(ctx, "users.getPresence", params)
	if err != nil {
		return nil, err
	}

	var result Presence
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetCustomEmojis retrieves all custom emojis in the workspace.
func (c *Client) GetCustomEmojis(ctx context.Context) ([]CustomEmoji, error) {
	body, err := c.get(ctx, "emoji.list", url.Values{})
	if err != nil {
		return nil, err
	}

	var result CustomEmojisResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	emojis := make([]CustomEmoji, 0, len(result.Emoji))
	for name, u := range result.Emoji {
		emojis = append(emojis, CustomEmoji{Name: name, URL: u})
	}
	return emojis, nil
}
