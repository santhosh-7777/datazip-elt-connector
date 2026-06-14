package load

import (
	"database/sql"
	"fmt"

	"github-issues-connector/internal/transform"
)

// UpsertIssues writes each issue to the github_issues table, inserting
// new rows or updating existing ones (matched on id). The ON CONFLICT
// clause is what makes repeated/incremental syncs idempotent.
func UpsertIssues(db *sql.DB, issues []transform.Issue) (int, error) {
	if len(issues) == 0 {
		return 0, nil
	}

	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO github_issues (
			id, number, title, state, author_login,
			comments_count, url, created_at, updated_at, synced_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, now())
		ON CONFLICT (id) DO UPDATE SET
			title          = EXCLUDED.title,
			state          = EXCLUDED.state,
			comments_count = EXCLUDED.comments_count,
			updated_at     = EXCLUDED.updated_at,
			synced_at      = now()
	`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	for _, issue := range issues {
		if _, err := stmt.Exec(
			issue.ID, issue.Number, issue.Title, issue.State, issue.AuthorLogin,
			issue.CommentsCount, issue.URL, issue.CreatedAt, issue.UpdatedAt,
		); err != nil {
			return 0, fmt.Errorf("upserting issue %d: %w", issue.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return len(issues), nil
}
