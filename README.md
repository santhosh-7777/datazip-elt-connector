# GitHub Issues ELT Connector (Go + PostgreSQL + Kafka-ready)

A small, self-contained **ELT connector**: it **E**xtracts issues from a
GitHub repository's REST API, **L**oads them into PostgreSQL, with light
**T**ransformation in between — using **incremental sync** so repeated
runs only fetch what changed since the last run.

This mirrors the core pattern behind real data-integration platforms
(Airbyte, Fivetran, Debezium, etc.): `extract -> transform -> load`,
plus a persisted **cursor/state** so syncs are incremental, not full
re-pulls every time.

## Architecture

```
GitHub REST API  --(extract)-->  Go connector  --(transform)-->  PostgreSQL
                                       |
                                       v
                              sync_state table
                          (stores last_synced_at cursor)
```

- `internal/extract` — calls the GitHub Issues API, handles pagination
  via the `Link` header, supports incremental fetches via `since=`.
- `internal/transform` — flattens raw JSON into clean `Issue` structs,
  filters out pull requests and malformed records.
- `internal/load` — upserts records into PostgreSQL (`INSERT ... ON
  CONFLICT DO UPDATE`), making syncs idempotent.
- `internal/state` — reads/writes the incremental sync cursor.
- `cmd/connector` — wires it all together in a loop.

## Running it

### Option 1: Docker Compose (easiest)

```bash
docker compose up --build
```

This starts PostgreSQL (with the schema auto-applied from
`migrations/001_init.sql`) and the connector, which by default syncs
issues from `golang/go` every 60 seconds.

Check the results:

```bash
docker exec -it elt_postgres psql -U elt_user -d elt_db \
  -c "SELECT number, title, state, updated_at FROM github_issues ORDER BY updated_at DESC LIMIT 10;"
```

### Option 2: Run locally

1. Start Postgres and apply the migration:
   ```bash
   psql -U elt_user -d elt_db -f migrations/001_init.sql
   ```
2. Set environment variables (see table below) and run:
   ```bash
   go mod tidy
   go run ./cmd/connector
   ```

## Configuration (environment variables)

| Variable                | Default                                             | Notes                                  |
|--------------------------|------------------------------------------------------|------------------------------------------|
| `GITHUB_OWNER`           | `golang`                                              | Repo owner to sync issues from           |
| `GITHUB_REPO`            | `go`                                                   | Repo name                                |
| `GITHUB_TOKEN`           | _(empty)_                                             | Optional; raises GitHub API rate limit   |
| `DATABASE_URL`           | `postgres://elt_user:elt_pass@localhost:5432/elt_db?sslmode=disable` | Postgres connection string |
| `SYNC_INTERVAL_SECONDS`  | `60`                                                   | How often to run a sync cycle            |
| `PAGE_SIZE`              | `50`                                                   | Issues per API page (max 100)            |



