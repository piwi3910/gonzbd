package indexers

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// Limits.
const (
	MaxIndexers = 100
	MaxPerHour  = 100000
	MaxPerDay   = 1000000
	// MaskedKey is what the API shows in place of a stored API key, and what a
	// client sends back to keep it.
	MaskedKey = "********"
)

// Errors.
var (
	ErrNotFound = errors.New("indexers: not found")
	ErrTooMany  = errors.New("indexers: too many indexers (the limit is 100)")
)

// FieldError is a setting a user must fix.
type FieldError struct{ Field, Detail string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Detail }

// The dialects of an indexer (GONZBD-232). Torznab is Newznab with torrent results: the same caps, the same
// search functions and categories, and torznab:attr items that carry seeders, peers, an infohash and a magnet link.
const (
	TypeNewznab = "newznab"
	TypeTorznab = "torznab"
)

// Protocols of a result.
const (
	ProtocolUsenet  = "usenet"
	ProtocolTorrent = "torrent"
)

// Indexer is one Newznab or Torznab indexer.
type Indexer struct {
	ID   string
	Name string
	// Type is TypeNewznab (the default when empty) or TypeTorznab.
	Type   string
	URL    string // the API address, without the key
	APIKey string // a secret
	// Categories are the category ids searched; empty searches all of them.
	Categories []int
	// LimitHour and LimitDay cap the requests gonzbd makes; 0 is no cap of its own.
	LimitHour, LimitDay int
	Enabled             bool
	Position            int
	Source              string // "prowlarr" for an imported or synced indexer
	// ManagedBy is the id of the Prowlarr integration whose sync owns the indexer's name, address and
	// key; "" for one added by hand or imported once. RemoteID is its id in that Prowlarr.
	ManagedBy string
	RemoteID  int
	// DisabledReason says why the sync switched the indexer off; "" otherwise.
	DisabledReason string
	CreatedAt      time.Time

	Caps          *Caps
	CapsAt        time.Time
	LastStatus    string // "ok", "error" or "" before the first request
	LastError     string
	LastRequestAt time.Time
}

// Validate checks the fields a user sets.
func (i Indexer) Validate() *FieldError {
	switch {
	case i.Type != "" && i.Type != TypeNewznab && i.Type != TypeTorznab:
		return &FieldError{"type", "the type is newznab or torznab"}
	case strings.TrimSpace(i.Name) == "" || len(i.Name) > 100:
		return &FieldError{"name", "give the indexer a name of up to 100 characters"}
	case i.LimitHour < 0 || i.LimitHour > MaxPerHour:
		return &FieldError{"limit_hour", "the hourly limit is 0 (none) to 100000"}
	case i.LimitDay < 0 || i.LimitDay > MaxPerDay:
		return &FieldError{"limit_day", "the daily limit is 0 (none) to 1000000"}
	case len(i.Categories) > 2000:
		return &FieldError{"categories", "too many categories"}
	case len(i.APIKey) > 500:
		return &FieldError{"api_key", "the API key is too long"}
	}
	for _, c := range i.Categories {
		if c <= 0 {
			return &FieldError{"categories", "a category is a positive number"}
		}
	}
	if err := CheckURL(i.URL); err != nil {
		return &FieldError{"url", err.Error()}
	}
	return nil
}

// CheckURL accepts an http or https address with a host. The key goes in its
// own field, so an address that carries credentials is refused.
func CheckURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return errors.New("enter the full API address of the indexer, starting with http:// or https://")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("only http and https indexers are read")
	}
	if u.User != nil {
		return errors.New("put the key in the API key field, not in the address")
	}
	for k := range u.Query() {
		switch strings.ToLower(k) {
		case "apikey", "api_key", "r", "i", "key", "token":
			return errors.New("put the key in the API key field, not in the address")
		}
	}
	return nil
}

// Repo stores indexers and the requests made to them.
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

const cols = `id, name, url, api_key, categories, limit_hour, limit_day, enabled, position, source, created_at,
	caps, caps_at, last_status, last_error, last_request_at, managed_by, remote_id, disabled_reason, type`

type scanner interface{ Scan(...any) error }

func scan(sc scanner) (Indexer, error) {
	var i Indexer
	var cats, caps, created, capsAt, last string
	var en int
	if err := sc.Scan(&i.ID, &i.Name, &i.URL, &i.APIKey, &cats, &i.LimitHour, &i.LimitDay, &en, &i.Position, &i.Source,
		&created, &caps, &capsAt, &i.LastStatus, &i.LastError, &last, &i.ManagedBy, &i.RemoteID, &i.DisabledReason, &i.Type); err != nil {
		return Indexer{}, err
	}
	i.Enabled, i.CreatedAt, i.CapsAt, i.LastRequestAt = en == 1, parseTS(created), parseTS(capsAt), parseTS(last)
	if cats != "" {
		_ = json.Unmarshal([]byte(cats), &i.Categories)
	}
	if caps != "" {
		var c Caps
		if json.Unmarshal([]byte(caps), &c) == nil {
			c.ReadAt = i.CapsAt
			i.Caps = &c
		}
	}
	return i, nil
}

func typeOrDefault(t string) string {
	if t == "" {
		return TypeNewznab
	}
	return t
}

func catsJSON(c []int) string {
	if len(c) == 0 {
		return ""
	}
	b, _ := json.Marshal(c)
	return string(b)
}

// List returns the indexers in order.
func (r *Repo) List(ctx context.Context) ([]Indexer, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT `+cols+` FROM indexers ORDER BY position, created_at, id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []Indexer
	for rows.Next() {
		i, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

// Get returns one indexer, or ErrNotFound.
func (r *Repo) Get(ctx context.Context, id string) (Indexer, error) {
	i, err := scan(r.st.Read().QueryRowContext(ctx, `SELECT `+cols+` FROM indexers WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Indexer{}, ErrNotFound
	}
	return i, err
}

// Create stores a new indexer; its ID, position and creation time are set.
func (r *Repo) Create(ctx context.Context, i Indexer, now time.Time) (Indexer, error) {
	i.ID, i.CreatedAt = NewID(), now.UTC()
	if i.Type == "" {
		i.Type = TypeNewznab
	}
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM indexers`).Scan(&n); err != nil {
			return err
		}
		if n >= MaxIndexers {
			return ErrTooMany
		}
		i.Position = n
		_, err := tx.ExecContext(ctx,
			`INSERT INTO indexers(id, name, url, api_key, categories, limit_hour, limit_day, enabled, position, source, created_at,
			                      managed_by, remote_id, disabled_reason, type)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			i.ID, i.Name, i.URL, i.APIKey, catsJSON(i.Categories), i.LimitHour, i.LimitDay, b2i(i.Enabled), i.Position, i.Source, ts(i.CreatedAt),
			i.ManagedBy, i.RemoteID, i.DisabledReason, i.Type)
		return err
	})
	return i, err
}

// Update stores the fields a user sets. Another address or key is another
// indexer, so what was read from the old one is forgotten.
func (r *Repo) Update(ctx context.Context, i Indexer) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		var oldURL, oldKey string
		if err := tx.QueryRowContext(ctx, `SELECT url, api_key FROM indexers WHERE id = ?`, i.ID).Scan(&oldURL, &oldKey); errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE indexers SET name = ?, url = ?, api_key = ?, categories = ?, limit_hour = ?, limit_day = ?, enabled = ?,
			        disabled_reason = CASE WHEN ? = 1 THEN '' ELSE disabled_reason END, type = ? WHERE id = ?`,
			i.Name, i.URL, i.APIKey, catsJSON(i.Categories), i.LimitHour, i.LimitDay, b2i(i.Enabled), b2i(i.Enabled), typeOrDefault(i.Type), i.ID); err != nil {
			return err
		}
		if oldURL != i.URL {
			_, err := tx.ExecContext(ctx, `UPDATE indexers SET caps = '', caps_at = '', last_status = '', last_error = '' WHERE id = ?`, i.ID)
			return err
		}
		return nil
	})
}

// Delete removes an indexer with its request log.
func (r *Repo) Delete(ctx context.Context, id string) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM indexers WHERE id = ?`, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return nil
	})
}

// SaveCaps stores what t=caps said.
func (r *Repo) SaveCaps(ctx context.Context, id string, c Caps, at time.Time) error {
	c.ReadAt = time.Time{}
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE indexers SET caps = ?, caps_at = ? WHERE id = ?`, string(b), ts(at), id)
		return err
	})
}

// RecordRequest stores the outcome of a request.
func (r *Repo) RecordRequest(ctx context.Context, id string, at time.Time, errText string) error {
	status := "ok"
	if errText != "" {
		status = "error"
	}
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE indexers SET last_request_at = ?, last_status = ?, last_error = ? WHERE id = ?`, ts(at), status, errText, id)
		return err
	})
}

// ---- request log, for the per-hour and per-day limits ----

// AddHit records a request made to the indexer and forgets those older than a day.
func (r *Repo) AddHit(ctx context.Context, id string, at time.Time) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM indexer_hits WHERE indexer_id = ? AND at < ?`, id, at.Add(-25*time.Hour).Unix()); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO indexer_hits(indexer_id, at) VALUES (?, ?)`, id, at.Unix())
		return err
	})
}

// Hits counts the requests since the given times: the last hour and the last day.
func (r *Repo) Hits(ctx context.Context, id string, now time.Time) (hour, day int, oldestHour, oldestDay time.Time, err error) {
	row := r.st.Read().QueryRowContext(ctx,
		`SELECT COALESCE(SUM(at > ?), 0), COUNT(*), COALESCE(MIN(CASE WHEN at > ? THEN at END), 0), COALESCE(MIN(at), 0)
		   FROM indexer_hits WHERE indexer_id = ? AND at > ?`,
		now.Add(-time.Hour).Unix(), now.Add(-time.Hour).Unix(), id, now.Add(-24*time.Hour).Unix())
	var oh, od int64
	if err = row.Scan(&hour, &day, &oh, &od); err != nil {
		return
	}
	if oh > 0 {
		oldestHour = time.Unix(oh, 0)
	}
	if od > 0 {
		oldestDay = time.Unix(od, 0)
	}
	return
}
