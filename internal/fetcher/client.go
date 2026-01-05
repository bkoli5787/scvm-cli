package fetcher

import (
	"fmt"
	"io"
	"net/http"
	"scvm-cli/internal/logger"
	"time"
)

type Client struct {
	Token      string
	httpClient *http.Client
}

func NewClient(token string) *Client {
	return &Client{
		Token:      token,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// DownloadRawContent downloading from URL and return raw content bytes
func (c *Client) DownloadRawContent(url string) ([]byte, error) {
	logger.Debug("Downloading content blob: %s", url)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	if c.Token != "" {
		req.Header.Set("Authorization", "token "+c.Token)
	}
	// Special header to get raw content from GitHub API
	req.Header.Set("Accept", "application/vnd.github.v3.raw")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		logger.Debug("Download failed: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	// Rate limit handling
	if resp.StatusCode == 403 || resp.StatusCode == 429 {
		logger.Debug("Rate limit hit! Status: %d", resp.StatusCode)
		return nil, fmt.Errorf("GitHub API Rate Limit Exceeded (Status %d). Use flag -token", resp.StatusCode)
	}

	if resp.StatusCode != 200 {
		logger.Debug("Download failed with status: %d", resp.StatusCode)
		return nil, fmt.Errorf("status code %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}