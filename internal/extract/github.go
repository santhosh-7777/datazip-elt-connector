package extract

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const baseURL = "https://api.github.com"

// RawIssue mirrors the subset of fields we care about from the
// GitHub "List repository issues" API response.
type RawIssue struct {
	ID       int64  `json:"id"`
	Number   int    `json:"number"`
	Title    string `json:"title"`
	State    string `json:"state"`
	Comments int    `json:"comments"`
	HTMLURL  string `json:"html_url"`

	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`

	User struct {
		Login string `json:"login"`
	} `json:"user"`

	// The issues endpoint also returns pull requests; when this field
	// is present, the record is a PR, not a "real" issue.
	PullRequest json.RawMessage `json:"pull_request,omitempty"`
}

// Client fetches issues from a single GitHub repository.
type Client struct {
	owner      string
	repo       string
	token      string
	pageSize   int
	httpClient *http.Client
}

func NewClient(owner, repo, token string, pageSize int) *Client {
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 50
	}
	return &Client{
		owner:    owner,
		repo:     repo,
		token:    token,
		pageSize: pageSize,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// FetchIssuesSince retrieves every issue (and PR, which the caller can
// filter out) updated at or after `since`, following pagination via the
// GitHub "Link" response header until exhausted.
func (c *Client) FetchIssuesSince(since time.Time) ([]RawIssue, error) {
	var all []RawIssue

	url := fmt.Sprintf(
		"%s/repos/%s/%s/issues?state=all&sort=updated&direction=asc&since=%s&per_page=%d",
		baseURL, c.owner, c.repo, since.UTC().Format(time.RFC3339), c.pageSize,
	)

	for url != "" {
		page, next, err := c.fetchPage(url)
		if err != nil {
			return nil, err
		}
		all = append(all, page...)
		url = next
	}

	return all, nil
}

func (c *Client) fetchPage(url string) ([]RawIssue, string, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("github api returned status %d for %s", resp.StatusCode, url)
	}

	var issues []RawIssue
	if err := json.NewDecoder(resp.Body).Decode(&issues); err != nil {
		return nil, "", err
	}

	return issues, parseNextLink(resp.Header.Get("Link")), nil
}

// parseNextLink extracts the "next" page URL from a GitHub Link header,
// e.g. `<https://api.github.com/...&page=2>; rel="next", <...>; rel="last"`.
func parseNextLink(linkHeader string) string {
	if linkHeader == "" {
		return ""
	}
	for _, part := range strings.Split(linkHeader, ",") {
		segments := strings.Split(part, ";")
		if len(segments) < 2 {
			continue
		}
		url := strings.Trim(strings.TrimSpace(segments[0]), "<>")
		rel := strings.TrimSpace(segments[1])
		if rel == `rel="next"` {
			return url
		}
	}
	return ""
}
