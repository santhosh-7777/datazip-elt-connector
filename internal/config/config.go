package config

import (
	"fmt"
	"os"
)

// Config holds all runtime configuration for the connector.
type Config struct {
	GitHubOwner string
	GitHubRepo  string
	GitHubToken string // optional, increases GitHub API rate limit

	DatabaseURL string

	SyncIntervalSeconds int
	PageSize            int
}

// Load reads configuration from environment variables, applying
// sensible defaults so the connector can run out-of-the-box.
func Load() (*Config, error) {
	cfg := &Config{
		GitHubOwner:         getEnv("GITHUB_OWNER", "golang"),
		GitHubRepo:          getEnv("GITHUB_REPO", "go"),
		GitHubToken:         getEnv("GITHUB_TOKEN", ""),
		DatabaseURL:         getEnv("DATABASE_URL", "postgres://elt_user:elt_pass@localhost:5432/elt_db?sslmode=disable"),
		SyncIntervalSeconds: getEnvInt("SYNC_INTERVAL_SECONDS", 60),
		PageSize:            getEnvInt("PAGE_SIZE", 50),
	}

	if cfg.GitHubOwner == "" || cfg.GitHubRepo == "" {
		return nil, fmt.Errorf("GITHUB_OWNER and GITHUB_REPO must be set")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	var i int
	if _, err := fmt.Sscanf(v, "%d", &i); err != nil {
		return fallback
	}
	return i
}
