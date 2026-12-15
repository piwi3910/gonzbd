package passwordsrc

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// maxSuccesses bounds the passwords remembered as having opened an archive.
const maxSuccesses = 1000

// Repo stores the sources, the passwords that opened an archive and the jobs
// retried after a refresh.
type Repo struct{ st *store.Store }

// NewRepo returns a Repo on st.
func NewRepo(st *store.Store) *Repo { return &Repo{st: st} }

// NewID returns a fresh id.
func NewID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func ts(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}

func parseTS(s string) time.Time {
	t, _ := time.Parse(time.RFC3339Nano, s)
	return t
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// cols are the columns of a source without its copy of the list.
const cols = `id, name, kind, url, path, header_name, header_secret, interval, enabled, position,
	entry_count, fetched_at, attempted_at, last_error, error_day, created_at`

type scanner interface{ Scan(...any) error }

func scan(sc scanner) (Source, error) {
	var s Source
	var en int
	var fetched, attempted, created string
	if err := sc.Scan(&s.ID, &s.Name, &s.Kind, &s.URL, &s.Path, &s.HeaderName, &s.HeaderValue, &s.Interval, &en, &s.Position,
		&s.Count, &fetched, &attempted, &s.LastError, &s.ErrorDay, &created); err != nil {
		return Source{}, err
	}
	s.Enabled, s.FetchedAt, s.AttemptedAt, s.CreatedAt = en == 1, parseTS(fetched), parseTS(attempted), parseTS(created)
	return s, nil
}

// List returns the sources in order, without their copies.
func (r *Repo) List(ctx context.Context) ([]Source, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT `+cols+` FROM password_sources ORDER BY position, created_at, id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []Source
	for rows.Next() {
		s, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// Get returns one source without its copy, or ErrNotFound.
func (r *Repo) Get(ctx context.Context, id string) (Source, error) {
	s, err := scan(r.st.Read().QueryRowContext(ctx, `SELECT `+cols+` FROM password_sources WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Source{}, ErrNotFound
	}
	return s, err
}

// Copies returns the copies of the enabled sources, in source order. A source
// with no good copy yet gives an empty list.
func (r *Repo) Copies(ctx context.Context) ([][]string, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT passwords FROM password_sources WHERE enabled = 1 ORDER BY position, created_at, id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := [][]string{}
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			return nil, err
		}
		out = append(out, splitCopy(text))
	}
	return out, rows.Err()
}

// Copy returns the copy of one source.
func (r *Repo) Copy(ctx context.Context, id string) ([]string, error) {
	var text string
	err := r.st.Read().QueryRowContext(ctx, `SELECT passwords FROM password_sources WHERE id = ?`, id).Scan(&text)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return splitCopy(text), err
}

func splitCopy(text string) []string {
	if text == "" {
		return []string{}
	}
	return strings.Split(text, "\n")
}

// Create stores a new source; its ID, position and creation time are set.
func (r *Repo) Create(ctx context.Context, s Source, now time.Time) (Source, error) {
	s.ID, s.CreatedAt = NewID(), now.UTC()
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM password_sources`).Scan(&n); err != nil {
			return err
		}
		if n >= MaxSources {
			return ErrTooMany
		}
		s.Position = n
		_, err := tx.ExecContext(ctx,
			`INSERT INTO password_sources(id, name, kind, url, path, header_name, header_secret, interval, enabled, position, created_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			s.ID, s.Name, s.Kind, s.URL, s.Path, s.HeaderName, s.HeaderValue, s.Interval, b2i(s.Enabled), s.Position, ts(s.CreatedAt))
		return err
	})
	return s, err
}

// Update stores the fields an admin sets. Another address, file or header is
// another source, so the copy and what was learned from the old one go.
func (r *Repo) Update(ctx context.Context, s Source) (changedOrigin bool, err error) {
	err = r.st.Tx(ctx, func(tx *sql.Tx) error {
		var old Source
		if err := tx.QueryRowContext(ctx, `SELECT kind, url, path, header_name, header_secret FROM password_sources WHERE id = ?`, s.ID).
			Scan(&old.Kind, &old.URL, &old.Path, &old.HeaderName, &old.HeaderValue); errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE password_sources SET name = ?, kind = ?, url = ?, path = ?, header_name = ?, header_secret = ?, interval = ?, enabled = ? WHERE id = ?`,
			s.Name, s.Kind, s.URL, s.Path, s.HeaderName, s.HeaderValue, s.Interval, b2i(s.Enabled), s.ID); err != nil {
			return err
		}
		changedOrigin = old.Kind != s.Kind || old.URL != s.URL || old.Path != s.Path || old.HeaderName != s.HeaderName || old.HeaderValue != s.HeaderValue
		if changedOrigin {
			_, err := tx.ExecContext(ctx,
				`UPDATE password_sources SET passwords = '', entry_count = 0, fetched_at = '', attempted_at = '', last_error = '', error_day = '' WHERE id = ?`, s.ID)
			return err
		}
		return nil
	})
	return changedOrigin, err
}

// Delete removes a source with its copy.
func (r *Repo) Delete(ctx context.Context, id string) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM password_sources WHERE id = ?`, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		_, err = tx.ExecContext(ctx, `UPDATE password_sources SET position = (SELECT COUNT(*) FROM password_sources p WHERE (p.position, p.created_at, p.id) < (password_sources.position, password_sources.created_at, password_sources.id))`)
		return err
	})
}

// SaveCopy stores a good copy and clears the error.
func (r *Repo) SaveCopy(ctx context.Context, id string, list []string, at time.Time) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`UPDATE password_sources SET passwords = ?, entry_count = ?, fetched_at = ?, attempted_at = ?, last_error = '', error_day = '' WHERE id = ?`,
			strings.Join(list, "\n"), len(list), ts(at), ts(at), id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return nil
	})
}

// SaveFailure records a failed try and keeps the copy. errorDay is the day
// the failure was put in the activity log; "" keeps what is stored.
func (r *Repo) SaveFailure(ctx context.Context, id string, at time.Time, text, errorDay string) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			`UPDATE password_sources SET attempted_at = ?, last_error = ?, error_day = CASE WHEN ? = '' THEN error_day ELSE ? END WHERE id = ?`,
			ts(at), text, errorDay, errorDay, id)
		return err
	})
}

// ---- passwords that opened an archive ----

// Successes returns how many times each remembered password opened an archive.
func (r *Repo) Successes(ctx context.Context) (map[string]int, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT password, opened FROM password_successes`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[string]int{}
	for rows.Next() {
		var p string
		var n int
		if err := rows.Scan(&p, &n); err != nil {
			return nil, err
		}
		out[p] = n
	}
	return out, rows.Err()
}

// AddSuccess remembers that a password opened an archive; the least used
// passwords beyond maxSuccesses are forgotten.
func (r *Repo) AddSuccess(ctx context.Context, password string, at time.Time) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE password_successes SET opened = opened + 1, last_at = ? WHERE password = ?`, ts(at), password)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			if _, err := tx.ExecContext(ctx, `INSERT INTO password_successes(password, opened, last_at) VALUES (?, 1, ?)`, password, ts(at)); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx,
			`DELETE FROM password_successes WHERE id IN (SELECT id FROM password_successes ORDER BY opened DESC, last_at DESC LIMIT -1 OFFSET ?)`, maxSuccesses)
		return err
	})
}

// ---- retries after a refresh ----

// Retried reports whether a job was retried after a refresh before.
func (r *Repo) Retried(ctx context.Context, jobID string) (bool, error) {
	var n int
	err := r.st.Read().QueryRowContext(ctx, `SELECT COUNT(*) FROM password_retries WHERE job_id = ?`, jobID).Scan(&n)
	return n > 0, err
}

// MarkRetried records that a job was retried; records older than 30 days go.
func (r *Repo) MarkRetried(ctx context.Context, jobID string, at time.Time) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM password_retries WHERE at < ?`, ts(at.Add(-30*24*time.Hour))); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO password_retries(job_id, at) VALUES (?, ?)`, jobID, ts(at))
		return err
	})
}
