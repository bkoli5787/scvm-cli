package fetcher

import (
	"encoding/json"
	"fmt"
	"net/http"
	"scvm-cli/internal/logger"
	"strings"
)

type TreeResponse struct {
	Tree []TreeItem `json:"tree"`
}

type TreeItem struct {
	Path string `json:"path"`
	Url  string `json:"url"`
}

// CrawlRepo looks for target files in a GitHub repository and returns their paths and URLs
func (c *Client) CrawlRepo(owner, repo, branch string, targetFiles []string) (map[string]string, error) {
	logger.Debug("Crawling GitHub Repo: %s/%s [%s]", owner, repo, branch)

	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/git/trees/%s?recursive=1", owner, repo, branch)
	
	req, _ := http.NewRequest("GET", url, nil)
	if c.Token != "" {
		req.Header.Set("Authorization", "token "+c.Token)
		logger.Debug("Using GitHub Token for Auth")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		logger.Debug("GitHub API Request Failed: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	logger.Debug("GitHub API Status: %s", resp.Status)

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub API returned %d", resp.StatusCode)
	}

	var treeResp TreeResponse
	if err := json.NewDecoder(resp.Body).Decode(&treeResp); err != nil {
		return nil, err
	}

	files := make(map[string]string)
	
	targetSet := make(map[string]bool)
	for _, t := range targetFiles {
		targetSet[t] = true
	}

	for _, file := range treeResp.Tree {
		filename := getFilename(file.Path)
		if targetSet[filename] {
			files[file.Path] = file.Url
			logger.Debug("Found target file: %s", file.Path)
		}
	}

	return files, nil
}

// Helper function (private)
func getFilename(path string) string {
	parts := strings.Split(path, "/")
	return parts[len(parts)-1]
}