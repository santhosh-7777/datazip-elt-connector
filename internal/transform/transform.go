package transform

import (
	"strings"
	"time"

	"github-issues-connector/internal/extract"
)

// Issue is the flattened, load-ready representation of a GitHub issue.
type Issue struct {
	ID            int64
	Number        int
	Title         string
	State         string
	AuthorLogin   string
	CommentsCount int
	URL           string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// FromRaw converts the GitHub API's raw issue payloads into clean,
// load-ready Issue records. Pull requests (which the issues endpoint
// also returns) and any malformed records are skipped rather than
// failing the whole batch.
func FromRaw(raw []extract.RawIssue) []Issue {
	issues := make([]Issue, 0, len(raw))

	for _, r := range raw {
		if len(r.PullRequest) > 0 {
			continue // skip pull requests
		}

		createdAt, err := time.Parse(time.RFC3339, r.CreatedAt)
		if err != nil {
			continue
		}
		updatedAt, err := time.Parse(time.RFC3339, r.UpdatedAt)
		if err != nil {
			continue
		}

		issues = append(issues, Issue{
			ID:            r.ID,
			Number:        r.Number,
			Title:         strings.TrimSpace(r.Title),
			State:         r.State,
			AuthorLogin:   r.User.Login,
			CommentsCount: r.Comments,
			URL:           r.HTMLURL,
			CreatedAt:     createdAt,
			UpdatedAt:     updatedAt,
		})
	}

	return issues
}
