package mcp

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"

	"github.com/piwi3910/gonzbd/internal/redact"
)

// maxSecrets bounds what one collection returns, and rowsPerColumn what it reads from one column,
// so a database with a great many jobs cannot make a tool call slow or big.
const (
	maxSecrets    = 20000
	rowsPerColumn = 5000
)

// extraColumns are the places a secret lives under a name the field-name rule does not catch:
// a column called "key" or "value" whose table says what it is.
var extraColumns = [][2]string{
	{"api_keys", "key"},
	{"plugin_secrets", "value"},
	{"webhook_secrets", "value"},
	{"push_settings", "vapid_private"},
	{"password_sources", "url"}, // GONZBD-235: the query string of a list address often carries a token
}

// Secrets returns the literal secrets stored in the database: every column whose name holds a
// secret (password, api_key, signing_secret, totp_secret, ...), the columns of extraColumns, the
// string values of JSON objects in such columns (the secrets of an integration), and the values
// of settings whose key holds a secret. A hash column is no secret and is skipped. The list is
// read from the schema, so a table added later with a "password" or "secret" column is covered
// without a change here. Every tool output is scrubbed of these values (redact.JSON).
func Secrets(ctx context.Context, db *sql.DB) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT m.name, p.name FROM sqlite_master m, pragma_table_info(m.name) p
WHERE m.type = 'table' AND m.name NOT LIKE 'sqlite_%'`)
	if err != nil {
		return nil, err
	}
	type col struct{ table, column string }
	var cols []col
	for rows.Next() {
		var c col
		if err := rows.Scan(&c.table, &c.column); err != nil {
			_ = rows.Close()
			return nil, err
		}
		if redact.SensitiveField(c.column) && !strings.Contains(strings.ToLower(c.column), "hash") {
			cols = append(cols, c)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	_ = rows.Close()
	for _, e := range extraColumns {
		cols = append(cols, col{e[0], e[1]})
	}
	seen := map[string]bool{}
	var out []string
	add := func(s string) {
		if len(s) >= redact.MinSecretLen && !seen[s] && len(out) < maxSecrets {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, c := range cols {
		// The identifiers come from the schema (or the list above) and are quoted.
		q := `SELECT CAST("` + strings.ReplaceAll(c.column, `"`, `""`) + `" AS TEXT) FROM "` + strings.ReplaceAll(c.table, `"`, `""`) + `" LIMIT ?` //nolint:gosec // see above
		// nosemgrep: gosql-sqli -- the identifiers are quoted
		rs, err := db.QueryContext(ctx, q, rowsPerColumn)
		if err != nil {
			continue // a column of an extra list the schema does not have (yet)
		}
		for rs.Next() {
			var v sql.NullString
			if err := rs.Scan(&v); err == nil && v.Valid {
				addValue(v.String, add)
				if c.column == "passwords" {
					addLines(v.String, add) // a list of passwords, one per line (GONZBD-235)
				}
			}
		}
		_ = rs.Close()
	}
	// Settings: the value of a key that names a secret.
	if rs, err := db.QueryContext(ctx, `SELECT key, value FROM settings`); err == nil {
		for rs.Next() {
			var k string
			var v sql.NullString
			if err := rs.Scan(&k, &v); err == nil && v.Valid && redact.SensitiveKey(k) {
				addValue(v.String, add)
				if k == "postprocess_passwords" {
					addLines(v.String, add) // the hand-kept password list, one per line (GONZBD-174)
				}
			}
		}
		_ = rs.Close()
	}
	return out, nil
}

// addLines adds every line of v: a stored password list holds a password a
// line, and a password shown alone in a tool answer must be hidden as well as
// the whole list.
func addLines(v string, add func(string)) {
	for line := range strings.SplitSeq(v, "\n") {
		add(strings.TrimRight(line, "\r"))
	}
}

// addValue adds v, and, when v is a JSON object or array, every string inside it.
func addValue(v string, add func(string)) {
	add(v)
	t := strings.TrimSpace(v)
	if len(t) == 0 || (t[0] != '{' && t[0] != '[') {
		return
	}
	var parsed any
	if json.Unmarshal([]byte(t), &parsed) != nil {
		return
	}
	var walk func(any)
	walk = func(x any) {
		switch y := x.(type) {
		case string:
			add(y)
		case []any:
			for _, e := range y {
				walk(e)
			}
		case map[string]any:
			for _, e := range y {
				walk(e)
			}
		}
	}
	walk(parsed)
}
