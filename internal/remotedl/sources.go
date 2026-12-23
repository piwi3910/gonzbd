package remotedl

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/piwi3910/gonzbd/internal/backup/remote"
	"github.com/piwi3910/gonzbd/internal/store"
)

// ErrNoSource means no remote source has that id.
var ErrNoSource = errors.New("remotedl: no such remote source")

// Bounds of a source's options.
const (
	DefaultParallel = 2
	MaxParallel     = 8
	// MinWatchInterval and MaxWatchInterval bound how often a watched folder is polled, in seconds.
	MinWatchInterval     = 10
	DefaultWatchInterval = 60
	MaxWatchInterval     = 86400
)

// Watch is the optional watched folder of a source.
type Watch struct {
	Enabled bool `json:"enabled"`
	// Path is the folder to watch, relative to the source's root ("" is the root).
	Path     string `json:"path"`
	Category string `json:"category"`
	// IntervalSeconds is how often the folder is polled.
	IntervalSeconds int `json:"interval_seconds"`
	// DeleteRemote deletes the remote copy of each item after its job is published. Off unless the
	// user switches it on.
	DeleteRemote bool      `json:"delete_remote"`
	CheckedAt    time.Time `json:"checked_at,omitzero"`
	Error        string    `json:"error,omitempty"`
}

// Source is a saved remote source.
type Source struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Kind is ftp (which also serves FTPS through Config.TLS), sftp, webdav or s3.
	Kind   string        `json:"kind"`
	Config remote.Config `json:"config"`
	// Secrets never leave the process through the API (see the API's DTO).
	Secrets remote.Secrets `json:"-"`
	// MaxParallel is how many transfers (connections) the downloads of this source have open at once,
	// across every job.
	MaxParallel int       `json:"max_parallel"`
	Watch       Watch     `json:"watch"`
	CreatedAt   time.Time `json:"created_at"`
}

// Sources keeps the remote sources in the database.
type Sources struct {
	st  *store.Store
	now func() time.Time
}

// NewSources returns the repository of remote sources.
func NewSources(st *store.Store) *Sources { return &Sources{st: st, now: time.Now} }

const sourceColumns = `id, name, kind, config, secret, max_parallel, watch_enabled, watch_path, watch_category,
	watch_interval, watch_delete, watch_checked, watch_error, created_at`

func scanSource(sc interface{ Scan(...any) error }) (Source, error) {
	var s Source
	var cfg, sec, created, checked string
	var wEnabled, wDelete int
	if err := sc.Scan(&s.ID, &s.Name, &s.Kind, &cfg, &sec, &s.MaxParallel, &wEnabled, &s.Watch.Path, &s.Watch.Category,
		&s.Watch.IntervalSeconds, &wDelete, &checked, &s.Watch.Error, &created); err != nil {
		return Source{}, err
	}
	s.Watch.Enabled, s.Watch.DeleteRemote = wEnabled != 0, wDelete != 0
	_ = json.Unmarshal([]byte(cfg), &s.Config)
	if sec != "" {
		_ = json.Unmarshal([]byte(sec), &s.Secrets)
	}
	s.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	s.Watch.CheckedAt, _ = time.Parse(time.RFC3339Nano, checked)
	return s, nil
}

// List returns every source in the order they were added.
func (r *Sources) List(ctx context.Context) ([]Source, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT `+sourceColumns+` FROM remote_sources ORDER BY position, created_at, id`)
	if err != nil {
		return nil, fmt.Errorf("remotedl: listing sources: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []Source{}
	for rows.Next() {
		s, err := scanSource(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// Get returns the source id.
func (r *Sources) Get(ctx context.Context, id string) (Source, error) {
	s, err := scanSource(r.st.Read().QueryRowContext(ctx, `SELECT `+sourceColumns+` FROM remote_sources WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Source{}, ErrNoSource
	}
	return s, err
}

func newID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return "rs_" + hex.EncodeToString(b)
}

// Validate checks a source before it is stored and fills in the defaults.
func (s *Source) Validate() error {
	s.Name = strings.TrimSpace(s.Name)
	if s.Name == "" || len(s.Name) > 80 || strings.ContainsFunc(s.Name, unicode.IsControl) {
		return &remote.FieldError{Field: "name", Msg: "give the source a name of up to 80 characters"}
	}
	if !remote.IsTreeKind(s.Kind) {
		return &remote.FieldError{Field: "kind", Msg: "choose one of ftp, sftp, webdav or s3"}
	}
	if s.MaxParallel == 0 {
		s.MaxParallel = DefaultParallel
	}
	if s.MaxParallel < 1 || s.MaxParallel > MaxParallel {
		return &remote.FieldError{Field: "max_parallel", Msg: fmt.Sprintf("use 1 to %d parallel transfers", MaxParallel)}
	}
	if err := remote.Validate(s.Kind, s.Config, s.Secrets); err != nil {
		return err
	}
	w := &s.Watch
	if w.IntervalSeconds == 0 {
		w.IntervalSeconds = DefaultWatchInterval
	}
	if w.IntervalSeconds < MinWatchInterval || w.IntervalSeconds > MaxWatchInterval {
		return &remote.FieldError{Field: "watch.interval_seconds", Msg: fmt.Sprintf("poll every %d to %d seconds", MinWatchInterval, MaxWatchInterval)}
	}
	rel, err := remote.CleanRel(strings.Trim(strings.TrimSpace(w.Path), "/"))
	if err != nil {
		return &remote.FieldError{Field: "watch.path", Msg: err.Error()}
	}
	w.Path = rel
	w.Category = strings.TrimSpace(w.Category)
	if len(w.Category) > 100 || strings.ContainsAny(w.Category, "/\\\x00") || strings.ContainsFunc(w.Category, unicode.IsControl) {
		return &remote.FieldError{Field: "watch.category", Msg: "a category name is at most 100 characters and has no slashes"}
	}
	return nil
}

// Save stores s: a new source when ID is empty (ID and CreatedAt are set), otherwise it replaces the
// settings of the one with that ID.
func (r *Sources) Save(ctx context.Context, s *Source) error {
	if err := s.Validate(); err != nil {
		return err
	}
	cfg, _ := json.Marshal(s.Config) //nolint:gosec // the settings are not secret; access_key is an identifier
	sec := ""
	if (s.Secrets != remote.Secrets{}) {
		b, _ := json.Marshal(s.Secrets) //nolint:gosec // stored in the secret column, blanked in backups and sealed into secrets.enc
		sec = string(b)
	}
	b2i := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	now := r.now().UTC().Format(time.RFC3339Nano)
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		w := s.Watch
		if s.ID == "" {
			s.ID = newID()
			s.CreatedAt = r.now().UTC()
			var pos int
			_ = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(position), 0) + 1 FROM remote_sources`).Scan(&pos)
			_, err := tx.ExecContext(ctx, `INSERT INTO remote_sources(id, name, kind, config, secret, max_parallel, watch_enabled, watch_path,
				watch_category, watch_interval, watch_delete, position, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				s.ID, s.Name, s.Kind, string(cfg), sec, s.MaxParallel, b2i(w.Enabled), w.Path, w.Category, w.IntervalSeconds, b2i(w.DeleteRemote),
				pos, s.CreatedAt.Format(time.RFC3339Nano), now)
			return err
		}
		res, err := tx.ExecContext(ctx, `UPDATE remote_sources SET name = ?, kind = ?, config = ?, secret = ?, max_parallel = ?, watch_enabled = ?,
			watch_path = ?, watch_category = ?, watch_interval = ?, watch_delete = ?, updated_at = ? WHERE id = ?`,
			s.Name, s.Kind, string(cfg), sec, s.MaxParallel, b2i(w.Enabled), w.Path, w.Category, w.IntervalSeconds, b2i(w.DeleteRemote), now, s.ID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNoSource
		}
		return nil
	})
}

// Delete removes a source and what its watcher remembered. What is stored on the server is left alone;
// a job that names the source fails clearly when it runs.
func (r *Sources) Delete(ctx context.Context, id string) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM remote_sources WHERE id = ?`, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNoSource
		}
		return nil
	})
}

// setWatchResult records when the watched folder was last polled and why that failed, if it did.
func (r *Sources) setWatchResult(ctx context.Context, id string, at time.Time, errText string) error {
	return r.st.TxLazy(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE remote_sources SET watch_checked = ?, watch_error = ? WHERE id = ?`,
			at.UTC().Format(time.RFC3339Nano), errText, id)
		return err
	})
}

// Scrub removes the credentials of s from err's text: an error from a server can repeat what was sent.
func Scrub(err error, s remote.Secrets) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	for _, v := range s.Values() {
		if len(v) >= 3 {
			msg = strings.ReplaceAll(msg, v, "********")
		}
	}
	if msg == err.Error() {
		return err
	}
	return errors.New(msg)
}

// Describe returns the name of the source id, or an error that says there is none: what the intake
// service needs to accept a job for it.
func (r *Sources) Describe(ctx context.Context, id string) (string, error) {
	s, err := r.Get(ctx, id)
	if errors.Is(err, ErrNoSource) {
		return "", &MatchError{Code: CodeSourceUnknown, Msg: "no such remote source: add it in Settings, Downloads"}
	}
	return s.Name, err
}
