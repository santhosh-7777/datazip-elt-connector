-- Destination table for synced GitHub issues.
CREATE TABLE IF NOT EXISTS github_issues (
    id              BIGINT PRIMARY KEY,
    number          INT NOT NULL,
    title           TEXT NOT NULL,
    state           TEXT NOT NULL,
    author_login    TEXT,
    comments_count  INT DEFAULT 0,
    url             TEXT,
    created_at      TIMESTAMPTZ NOT NULL,
    updated_at      TIMESTAMPTZ NOT NULL,
    synced_at       TIMESTAMPTZ DEFAULT now()
);

-- Tracks the incremental sync cursor per source/connector.
CREATE TABLE IF NOT EXISTS sync_state (
    source          TEXT PRIMARY KEY,
    last_synced_at  TIMESTAMPTZ NOT NULL
);
