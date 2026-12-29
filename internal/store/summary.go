package store

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"strings"
)

// Summary is what a restore compares: the configuration and the size of the
// history of one database. It holds no secret that a client could read: the
// API keys are kept only to tell whether two databases agree on them.
type Summary struct {
	// Servers are the names of the configured servers.
	Servers []string
	// Categories maps a category name (lower case) to a signature of its
	// settings; equal signatures mean unchanged.
	Categories map[string]string
	// APIKeys maps a scope to its key (never serialised or shown).
	APIKeys map[string]string
	// History counts the finished jobs (completed, failed, cancelled).
	History int
	// Schema is the schema version.
	Schema int
}

// Summarize reads the summary of the open database.
func (s *Store) Summarize(ctx context.Context) (Summary, error) { return summarize(ctx, s.read) }

// SummarizeFile reads the summary of the database file at path, read-only.
// The file should have passed VerifyFile.
func SummarizeFile(ctx context.Context, path string) (Summary, error) {
	db, err := sql.Open(DriverName, dsn(path, url.Values{"mode": {"ro"}, "_busy_timeout": {"5000"}}))
	if err != nil {
		return Summary{}, fmt.Errorf("store: summarize: %w", err)
	}
	defer func() { _ = db.Close() }()
	return summarize(ctx, db)
}

func summarize(ctx context.Context, db *sql.DB) (Summary, error) {
	sum := Summary{Categories: map[string]string{}, APIKeys: map[string]string{}}
	var err error
	if sum.Schema, err = schemaVersion(ctx, db); err != nil {
		return sum, err
	}
	rows, err := db.QueryContext(ctx, `SELECT name FROM servers ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return sum, fmt.Errorf("store: summarize servers: %w", err)
	}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			_ = rows.Close()
			return sum, err
		}
		sum.Servers = append(sum.Servers, n)
	}
	if err := rows.Close(); err != nil {
		return sum, err
	}
	// Only the columns every schema version has: an older backup is compared too.
	rows, err = db.QueryContext(ctx, `SELECT name, dir, priority, post_process FROM categories`)
	if err != nil {
		return sum, fmt.Errorf("store: summarize categories: %w", err)
	}
	for rows.Next() {
		var n, dir string
		var prio, pp int
		if err := rows.Scan(&n, &dir, &prio, &pp); err != nil {
			_ = rows.Close()
			return sum, err
		}
		sum.Categories[strings.ToLower(n)] = fmt.Sprintf("%s|%d|%d", dir, prio, pp)
	}
	if err := rows.Close(); err != nil {
		return sum, err
	}
	rows, err = db.QueryContext(ctx, `SELECT scope, key FROM api_keys`)
	if err != nil {
		return sum, fmt.Errorf("store: summarize api keys: %w", err)
	}
	for rows.Next() {
		var scope, key string
		if err := rows.Scan(&scope, &key); err != nil {
			_ = rows.Close()
			return sum, err
		}
		sum.APIKeys[scope] = key
	}
	if err := rows.Close(); err != nil {
		return sum, err
	}
	err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM jobs WHERE state IN ('completed', 'failed', 'cancelled')`).Scan(&sum.History)
	if err != nil {
		return sum, fmt.Errorf("store: summarize history: %w", err)
	}
	return sum, nil
}
