package state

import (
	"database/sql"
	"time"
)

// Store wraps a *sql.DB and tracks per-source incremental sync cursors
// in the sync_state table.
type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// GetLastSyncTime returns the last recorded sync timestamp for a source.
// If no record exists yet, it returns defaultTime (used for the very
// first run, e.g. "30 days ago").
func (s *Store) GetLastSyncTime(source string, defaultTime time.Time) (time.Time, error) {
	var t time.Time
	err := s.db.QueryRow(
		`SELECT last_synced_at FROM sync_state WHERE source = $1`,
		source,
	).Scan(&t)

	if err == sql.ErrNoRows {
		return defaultTime, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	return t, nil
}

// SetLastSyncTime upserts the sync cursor for a source, so the next
// run only fetches records updated after this point.
func (s *Store) SetLastSyncTime(source string, t time.Time) error {
	_, err := s.db.Exec(`
		INSERT INTO sync_state (source, last_synced_at)
		VALUES ($1, $2)
		ON CONFLICT (source)
		DO UPDATE SET last_synced_at = EXCLUDED.last_synced_at
	`, source, t)
	return err
}
