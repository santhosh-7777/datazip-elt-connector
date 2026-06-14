package main

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/lib/pq"

	"github-issues-connector/internal/config"
	"github-issues-connector/internal/extract"
	"github-issues-connector/internal/load"
	"github-issues-connector/internal/state"
	"github-issues-connector/internal/transform"
)

// sourceName identifies this connector's cursor in the sync_state table.
// A real platform would have one of these per configured connection.
const sourceName = "github_issues"

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}

	store := state.NewStore(db)
	client := extract.NewClient(cfg.GitHubOwner, cfg.GitHubRepo, cfg.GitHubToken, cfg.PageSize)

	log.Printf("starting connector for %s/%s, syncing every %ds",
		cfg.GitHubOwner, cfg.GitHubRepo, cfg.SyncIntervalSeconds)

	for {
		if err := runSyncCycle(db, store, client); err != nil {
			log.Printf("sync cycle failed: %v", err)
		}
		time.Sleep(time.Duration(cfg.SyncIntervalSeconds) * time.Second)
	}
}

// runSyncCycle performs a single Extract -> Transform -> Load pass and
// advances the incremental sync cursor on success.
func runSyncCycle(db *sql.DB, store *state.Store, client *extract.Client) error {
	since, err := store.GetLastSyncTime(sourceName, time.Now().Add(-30*24*time.Hour))
	if err != nil {
		return err
	}

	raw, err := client.FetchIssuesSince(since)
	if err != nil {
		return err
	}

	issues := transform.FromRaw(raw)

	written, err := load.UpsertIssues(db, issues)
	if err != nil {
		return err
	}

	if written > 0 {
		// Advance the cursor past the most recently updated issue so
		// the next run doesn't re-fetch what we just processed.
		latest := since
		for _, issue := range issues {
			if issue.UpdatedAt.After(latest) {
				latest = issue.UpdatedAt
			}
		}
		if err := store.SetLastSyncTime(sourceName, latest.Add(1*time.Second)); err != nil {
			return err
		}
	}

	log.Printf("sync complete: %d issue(s) upserted (since=%s)", written, since.Format(time.RFC3339))
	return nil
}
