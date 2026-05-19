package slack

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

// GetFileContent downloads the content of a private Slack file.
func (c *Client) GetFileContent(ctx context.Context, privateURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, privateURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to download file: HTTP %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}
