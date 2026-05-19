package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// ReactionsAddRequest represents the payload for reactions.add.
type ReactionsAddRequest struct {
	Channel   string `json:"channel"`
	Timestamp string `json:"timestamp"`
	Name      string `json:"name"`
}

// ReactionItem represents a single reaction on a message.
type ReactionItem struct {
	Name  string   `json:"name"`
	Count int      `json:"count"`
	Users []string `json:"users"`
}

// ReactionsGetResponse is the response from reactions.get.
type ReactionsGetResponse struct {
	Message struct {
		Reactions []ReactionItem `json:"reactions"`
	} `json:"message"`
}

// AddReaction adds an emoji reaction to a message via reactions.add.
func (c *Client) AddReaction(ctx context.Context, channelID, timestamp, name string) error {
	payload := ReactionsAddRequest{
		Channel:   channelID,
		Timestamp: timestamp,
		Name:      name,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/reactions.add", baseURL), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var base struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(respBody, &base); err != nil {
		return err
	}
	if !base.OK && base.Error != "already_reacted" {
		return fmt.Errorf("slack API error: %s", base.Error)
	}
	return nil
}

// GetReactions retrieves all reactions on a message via reactions.get.
func (c *Client) GetReactions(ctx context.Context, channelID, timestamp string) (*ReactionsGetResponse, error) {
	params := url.Values{}
	params.Set("channel", channelID)
	params.Set("timestamp", timestamp)

	body, err := c.get(ctx, "reactions.get", params)
	if err != nil {
		return nil, err
	}

	var result ReactionsGetResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
