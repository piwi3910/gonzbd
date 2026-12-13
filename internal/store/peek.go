package store

import (
	"context"
	"os"
	"strings"
)

// PeekSettings reads the named settings from the database at path without
// opening it for writing or migrating it, for the few values the process
// needs before it opens the store (the listener starts first). A missing
// file, a missing table or a missing key give no entry; it never fails the
// start.
func PeekSettings(ctx context.Context, path string, keys ...string) map[string]string {
	out := map[string]string{}
	if len(keys) == 0 {
		return out
	}
	if _, err := os.Stat(path); err != nil {
		return out
	}
	r, err := openRead(ctx, path)
	if err != nil {
		return out
	}
	defer func() { _ = r.Close() }()
	marks := strings.TrimSuffix(strings.Repeat("?,", len(keys)), ",")
	args := make([]any, len(keys))
	for i, k := range keys {
		args[i] = k
	}
	rows, err := r.QueryContext(ctx, `SELECT key, value FROM settings WHERE key IN (`+marks+`)`, args...) //nolint:gosec // marks holds only "?" placeholders
	if err != nil {
		return out
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var k, v string
		if rows.Scan(&k, &v) == nil {
			out[k] = v
		}
	}
	return out
}
