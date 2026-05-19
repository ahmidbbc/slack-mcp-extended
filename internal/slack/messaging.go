package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// PostMessageRequest represents the payload for chat.postMessage.
type PostMessageRequest struct {
	Channel  string `json:"channel"`
	Text     string `json:"text"`
	ThreadTS string `json:"thread_ts,omitempty"`
	Mrkdwn   bool   `json:"mrkdwn"`
}

// PostMessageResponse is the response from chat.postMessage.
type PostMessageResponse struct {
	Channel   string `json:"channel"`
	Timestamp string `json:"ts"`
	Message   struct {
		Text string `json:"text"`
	} `json:"message"`
}

// UpdateMessageRequest represents the payload for chat.update.
type UpdateMessageRequest struct {
	Channel string `json:"channel"`
	TS      string `json:"ts"`
	Text    string `json:"text"`
	Mrkdwn  bool   `json:"mrkdwn"`
}

// UpdateMessageResponse is the response from chat.update.
type UpdateMessageResponse struct {
	Channel   string `json:"channel"`
	Timestamp string `json:"ts"`
	Message   struct {
		Text string `json:"text"`
	} `json:"message"`
}

// UpdateMessage edits an existing message via chat.update.
func (c *Client) UpdateMessage(ctx context.Context, channelID, ts, text string) (*UpdateMessageResponse, error) {
	payload := UpdateMessageRequest{
		Channel: channelID,
		TS:      ts,
		Text:    text,
		Mrkdwn:  true,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/chat.update", baseURL), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var base struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(respBody, &base); err != nil {
		return nil, err
	}
	if !base.OK {
		return nil, fmt.Errorf("slack API error: %s", base.Error)
	}

	var result UpdateMessageResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteMessage deletes a message via chat.delete.
func (c *Client) DeleteMessage(ctx context.Context, channelID, ts string) error {
	payload := struct {
		Channel string `json:"channel"`
		TS      string `json:"ts"`
	}{Channel: channelID, TS: ts}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/chat.delete", baseURL), bytes.NewReader(body))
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
	if !base.OK {
		return fmt.Errorf("slack API error: %s", base.Error)
	}
	return nil
}

// PostMessage sends a message as the bot user via chat.postMessage.
func (c *Client) PostMessage(ctx context.Context, channelID, text, threadTS string) (*PostMessageResponse, error) {
	payload := PostMessageRequest{
		Channel:  channelID,
		Text:     text,
		ThreadTS: threadTS,
		Mrkdwn:   true,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/chat.postMessage", baseURL), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var base struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(respBody, &base); err != nil {
		return nil, err
	}
	if !base.OK {
		return nil, fmt.Errorf("slack API error: %s", base.Error)
	}

	var result PostMessageResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
