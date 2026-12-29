package rss

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/store"
)

// Limits.
const (
	MaxFeeds        = 50
	MinInterval     = 1        // minutes
	MaxInterval     = 7 * 1440 // minutes
	DefaultInterval = 15
	// SeenRetention is how long a feed may stop listing an item before it is
	// forgotten.
	SeenRetention = 90 * 24 * time.Hour
	maxSeenRows   = 5000 // per feed
)

// Errors.
var (
	ErrNotFound = errors.New("rss: not found")
	ErrTooMany  = errors.New("rss: too many feeds (the limit is 50)")
)

// Feed is one feed and its last fetch.
type Feed struct {
	ID              string
	Name            string
	URL             string // a secret; the API redacts it
	IntervalMinutes int
	Category        string // for the jobs; a rule's own category wins
	Priority        *int
	Enabled         bool
	TakeBacklog     bool
	// Torrent is the user's choice that this feed takes torrents: a magnet link or a .torrent item that a rule
	// accepts becomes a torrent job, which joins a swarm. It is off for every feed that was not set up for it, so a
	// torrent that turns up in a feed of NZBs is not taken.
	Torrent   bool
	Position  int
	CreatedAt time.Time

	Seeded       bool
	ETag         string
	LastModified string
	LastFetchAt  time.Time
	LastStatus   string // "ok", "error" or "" before the first fetch
	LastError    string
	LastItems    int
	LastTaken    int
	FailCount    int
}

// Validate checks the fields a user sets.
func (f Feed) Validate() *FieldError {
	switch {
	case strings.TrimSpace(f.Name) == "" || len(f.Name) > 100:
		return &FieldError{"name", "give the feed a name of up to 100 characters"}
	case f.IntervalMinutes < MinInterval || f.IntervalMinutes > MaxInterval:
		return &FieldError{"interval_minutes", "the interval is 1 minute to 7 days"}
	case len(f.Category) > 100:
		return &FieldError{"category", "the category name is too long"}
	case f.Priority != nil && (*f.Priority < -1 || *f.Priority > 2):
		return &FieldError{"priority", "the priority is -1 to 2"}
	}
	if err := CheckURL(f.URL); err != nil {
		return &FieldError{"url", err.Error()}
	}
	return nil
}

// CheckURL accepts an http or https address with a host.
func CheckURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return errors.New("enter the full address of the feed, starting with http:// or https://")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("only http and https feeds are read")
	}
	return nil
}

// Seen is one remembered item.
type Seen struct {
	FeedID   string    `json:"feed_id"`
	Key      string    `json:"key"`
	Title    string    `json:"title"`
	State    string    `json:"state"` // StateSeen, StateTaken or StateFailed
	JobID    string    `json:"job_id,omitempty"`
	Rule     int       `json:"rule,omitempty"`
	Detail   string    `json:"detail,omitempty"`
	At       time.Time `json:"at"`
	LastSeen time.Time `json:"-"`
	// Size, Published, Torrent and Matched are what the Discover card shows of an item (GONZBD-331):
	// Matched says a rule accepted the item, so a seen or failed item that matched was not added.
	Size      int64     `json:"-"`
	Published time.Time `json:"-"`
	Torrent   bool      `json:"-"`
	Matched   bool      `json:"-"`
}

// States of a remembered item.
const (
	StateSeen   = "seen"
	StateTaken  = "taken"
	StateFailed = "failed"
)

// Repo stores feeds, rules and what was seen.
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

const feedCols = `id, name, url, interval_minutes, category, priority, enabled, take_backlog, position, created_at,
	seeded, etag, last_modified, last_fetch_at, last_status, last_error, last_items, last_taken, fail_count, torrent`

type scanner interface{ Scan(...any) error }

func scanFeed(sc scanner) (Feed, error) {
	var f Feed
	var prio sql.NullInt64
	var en, bl, seeded, tor int
	var created, fetched string
	if err := sc.Scan(&f.ID, &f.Name, &f.URL, &f.IntervalMinutes, &f.Category, &prio, &en, &bl, &f.Position, &created,
		&seeded, &f.ETag, &f.LastModified, &fetched, &f.LastStatus, &f.LastError, &f.LastItems, &f.LastTaken, &f.FailCount, &tor); err != nil {
		return Feed{}, err
	}
	if prio.Valid {
		p := int(prio.Int64)
		f.Priority = &p
	}
	f.Enabled, f.TakeBacklog, f.Seeded, f.Torrent = en == 1, bl == 1, seeded == 1, tor == 1
	f.CreatedAt, f.LastFetchAt = parseTS(created), parseTS(fetched)
	return f, nil
}

func nullPrio(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}

// Feeds lists the feeds in order.
func (r *Repo) Feeds(ctx context.Context) ([]Feed, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT `+feedCols+` FROM rss_feeds ORDER BY position, created_at, id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []Feed
	for rows.Next() {
		f, err := scanFeed(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// Feed returns one feed, or ErrNotFound.
func (r *Repo) Feed(ctx context.Context, id string) (Feed, error) {
	f, err := scanFeed(r.st.Read().QueryRowContext(ctx, `SELECT `+feedCols+` FROM rss_feeds WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Feed{}, ErrNotFound
	}
	return f, err
}

// CreateFeed stores a new feed; its ID, position and creation time are set.
func (r *Repo) CreateFeed(ctx context.Context, f Feed, now time.Time) (Feed, error) {
	f.ID, f.CreatedAt = NewID(), now.UTC()
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM rss_feeds`).Scan(&n); err != nil {
			return err
		}
		if n >= MaxFeeds {
			return ErrTooMany
		}
		f.Position = n
		_, err := tx.ExecContext(ctx,
			`INSERT INTO rss_feeds(id, name, url, interval_minutes, category, priority, enabled, take_backlog, position, created_at, torrent)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			f.ID, f.Name, f.URL, f.IntervalMinutes, f.Category, nullPrio(f.Priority), b2i(f.Enabled), b2i(f.TakeBacklog), f.Position, ts(f.CreatedAt), b2i(f.Torrent))
		return err
	})
	return f, err
}

// UpdateFeed stores the fields a user sets. Changing the address forgets the
// feed's validators and, as it is another feed then, its fetch state.
func (r *Repo) UpdateFeed(ctx context.Context, f Feed) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		var old string
		if err := tx.QueryRowContext(ctx, `SELECT url FROM rss_feeds WHERE id = ?`, f.ID).Scan(&old); errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE rss_feeds SET name = ?, url = ?, interval_minutes = ?, category = ?, priority = ?, enabled = ?, take_backlog = ?, torrent = ? WHERE id = ?`,
			f.Name, f.URL, f.IntervalMinutes, f.Category, nullPrio(f.Priority), b2i(f.Enabled), b2i(f.TakeBacklog), b2i(f.Torrent), f.ID); err != nil {
			return err
		}
		if old != f.URL {
			// Another feed: its items are new to us, so the first fetch seeds again.
			if _, err := tx.ExecContext(ctx, `UPDATE rss_feeds SET etag = '', last_modified = '', seeded = 0, fail_count = 0 WHERE id = ?`, f.ID); err != nil {
				return err
			}
		}
		return nil
	})
}

// DeleteFeed removes a feed with its rules and memory.
func (r *Repo) DeleteFeed(ctx context.Context, id string) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM rss_feeds WHERE id = ?`, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return nil
	})
}

// FetchResult is what one fetch leaves on the feed.
type FetchResult struct {
	At           time.Time
	Err          string // "" when it worked
	Items, Taken int
	ETag         string
	LastModified string
	NotModified  bool
}

// RecordFetch stores the outcome of a fetch.
func (r *Repo) RecordFetch(ctx context.Context, id string, res FetchResult) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		if res.Err != "" {
			_, err := tx.ExecContext(ctx,
				`UPDATE rss_feeds SET last_fetch_at = ?, last_status = 'error', last_error = ?, fail_count = fail_count + 1 WHERE id = ?`,
				ts(res.At), res.Err, id)
			return err
		}
		if res.NotModified {
			_, err := tx.ExecContext(ctx,
				`UPDATE rss_feeds SET last_fetch_at = ?, last_status = 'ok', last_error = '', fail_count = 0, last_taken = 0 WHERE id = ?`, ts(res.At), id)
			return err
		}
		_, err := tx.ExecContext(ctx,
			`UPDATE rss_feeds SET last_fetch_at = ?, last_status = 'ok', last_error = '', fail_count = 0, seeded = 1,
			   last_items = ?, last_taken = ?, etag = ?, last_modified = ? WHERE id = ?`,
			ts(res.At), res.Items, res.Taken, res.ETag, res.LastModified, id)
		return err
	})
}

// ---- rules ----

const ruleCols = `id, feed_id, position, name, action, title, category, size_min, size_max, max_age_hours, set_category, set_priority, pause`

func scanRule(sc scanner) (Rule, error) {
	var r Rule
	var prio sql.NullInt64
	var pause int
	if err := sc.Scan(&r.ID, &r.FeedID, &r.Position, &r.Name, &r.Action, &r.Title, &r.Category, &r.SizeMin, &r.SizeMax,
		&r.MaxAgeHours, &r.SetCategory, &prio, &pause); err != nil {
		return Rule{}, err
	}
	if prio.Valid {
		p := int(prio.Int64)
		r.SetPriority = &p
	}
	r.Pause = pause == 1
	return r, nil
}

// Rules lists a feed's rules in order.
func (r *Repo) Rules(ctx context.Context, feedID string) ([]Rule, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT `+ruleCols+` FROM rss_rules WHERE feed_id = ? ORDER BY position, id`, feedID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []Rule
	for rows.Next() {
		x, err := scanRule(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// Rule returns one rule of a feed, or ErrNotFound.
func (r *Repo) Rule(ctx context.Context, feedID, id string) (Rule, error) {
	x, err := scanRule(r.st.Read().QueryRowContext(ctx, `SELECT `+ruleCols+` FROM rss_rules WHERE feed_id = ? AND id = ?`, feedID, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Rule{}, ErrNotFound
	}
	return x, err
}

// AddRule appends a rule to a feed, or inserts it at position (0-based) when
// that is within the list.
func (r *Repo) AddRule(ctx context.Context, x Rule, at *int) (Rule, error) {
	x.ID = NewID()
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		var fid string
		if err := tx.QueryRowContext(ctx, `SELECT id FROM rss_feeds WHERE id = ?`, x.FeedID).Scan(&fid); errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM rss_rules WHERE feed_id = ?`, x.FeedID).Scan(&n); err != nil {
			return err
		}
		if n >= maxRules {
			return &FieldError{"rules", "a feed holds at most 200 rules"}
		}
		x.Position = n
		if at != nil && *at >= 0 && *at < n {
			x.Position = *at
			if _, err := tx.ExecContext(ctx, `UPDATE rss_rules SET position = position + 1 WHERE feed_id = ? AND position >= ?`, x.FeedID, x.Position); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx,
			`INSERT INTO rss_rules(`+ruleCols+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			x.ID, x.FeedID, x.Position, x.Name, x.Action, x.Title, x.Category, x.SizeMin, x.SizeMax, x.MaxAgeHours, x.SetCategory, nullPrio(x.SetPriority), b2i(x.Pause))
		return err
	})
	return x, err
}

// UpdateRule replaces a rule's settings; its position stays.
func (r *Repo) UpdateRule(ctx context.Context, x Rule) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`UPDATE rss_rules SET name = ?, action = ?, title = ?, category = ?, size_min = ?, size_max = ?, max_age_hours = ?,
			   set_category = ?, set_priority = ?, pause = ? WHERE feed_id = ? AND id = ?`,
			x.Name, x.Action, x.Title, x.Category, x.SizeMin, x.SizeMax, x.MaxAgeHours, x.SetCategory, nullPrio(x.SetPriority), b2i(x.Pause), x.FeedID, x.ID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return nil
	})
}

// DeleteRule removes a rule and closes the gap.
func (r *Repo) DeleteRule(ctx context.Context, feedID, id string) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM rss_rules WHERE feed_id = ? AND id = ?`, feedID, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return renumber(ctx, tx, feedID)
	})
}

func renumber(ctx context.Context, tx *sql.Tx, feedID string) error {
	rows, err := tx.QueryContext(ctx, `SELECT id FROM rss_rules WHERE feed_id = ? ORDER BY position, id`, feedID)
	if err != nil {
		return err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for i, id := range ids {
		if _, err := tx.ExecContext(ctx, `UPDATE rss_rules SET position = ? WHERE id = ?`, i, id); err != nil {
			return err
		}
	}
	return nil
}

// ReorderRules puts the feed's rules in the order of ids, which must name
// every rule of the feed once.
func (r *Repo) ReorderRules(ctx context.Context, feedID string, ids []string) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `SELECT id FROM rss_rules WHERE feed_id = ?`, feedID)
		if err != nil {
			return err
		}
		have := map[string]bool{}
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				_ = rows.Close()
				return err
			}
			have[id] = true
		}
		if err := rows.Close(); err != nil {
			return err
		}
		if len(ids) != len(have) {
			return &FieldError{"ids", "list every rule of the feed once"}
		}
		for _, id := range ids {
			if !have[id] {
				return &FieldError{"ids", "list every rule of the feed once"}
			}
			delete(have, id)
		}
		for i, id := range ids {
			if _, err := tx.ExecContext(ctx, `UPDATE rss_rules SET position = ? WHERE id = ? AND feed_id = ?`, i, id, feedID); err != nil {
				return err
			}
		}
		return nil
	})
}

// ---- what was seen ----

// SeenKeys returns the keys the feed remembers.
func (r *Repo) SeenKeys(ctx context.Context, feedID string) (map[string]string, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT key, state FROM rss_seen WHERE feed_id = ?`, feedID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[string]string{}
	for rows.Next() {
		var k, s string
		if err := rows.Scan(&k, &s); err != nil {
			return nil, err
		}
		out[k] = s
	}
	return out, rows.Err()
}

// Remember stores outcomes; an item already remembered keeps its first entry.
func (r *Repo) Remember(ctx context.Context, rows []Seen, now time.Time) error {
	if len(rows) == 0 {
		return nil
	}
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		for _, s := range rows {
			if _, err := tx.ExecContext(ctx,
				`INSERT OR IGNORE INTO rss_seen(feed_id, key, title, state, job_id, rule, detail, at, last_seen, size, published, torrent, matched) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				s.FeedID, s.Key, clip(s.Title), s.State, s.JobID, s.Rule, s.Detail, ts(now), ts(now), s.Size, ts(s.Published), b2i(s.Torrent), b2i(s.Matched)); err != nil {
				return err
			}
		}
		return nil
	})
}

// Touch notes that the feed still lists these items, and forgets the ones it
// has not listed for SeenRetention, and the oldest beyond maxSeenRows.
func (r *Repo) Touch(ctx context.Context, feedID string, keys []string, now time.Time) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		for _, k := range keys {
			if _, err := tx.ExecContext(ctx, `UPDATE rss_seen SET last_seen = ? WHERE feed_id = ? AND key = ?`, ts(now), feedID, k); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM rss_seen WHERE feed_id = ? AND last_seen < ?`, feedID, ts(now.Add(-SeenRetention))); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx,
			`DELETE FROM rss_seen WHERE feed_id = ? AND key IN (SELECT key FROM rss_seen WHERE feed_id = ? ORDER BY last_seen DESC, at DESC LIMIT -1 OFFSET ?)`,
			feedID, feedID, maxSeenRows)
		return err
	})
}

// History lists what the feeds took or failed to take, newest first; feedID
// "" lists every feed.
func (r *Repo) History(ctx context.Context, feedID string, limit int) ([]Seen, error) {
	if limit < 1 || limit > 500 {
		limit = 100
	}
	q := `SELECT feed_id, key, title, state, job_id, rule, detail, at FROM rss_seen WHERE state IN ('taken', 'failed')`
	args := []any{}
	if feedID != "" {
		q += ` AND feed_id = ?`
		args = append(args, feedID)
	}
	q += ` ORDER BY at DESC, key LIMIT ?`
	args = append(args, limit)
	rows, err := r.st.Read().QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []Seen
	for rows.Next() {
		var s Seen
		var at string
		if err := rows.Scan(&s.FeedID, &s.Key, &s.Title, &s.State, &s.JobID, &s.Rule, &s.Detail, &at); err != nil {
			return nil, err
		}
		s.At = parseTS(at)
		out = append(out, s)
	}
	return out, rows.Err()
}

// Candidate is an item a feed offered that matched one of its rules and was not added (GONZBD-331): the
// seen items of a feed's first fetch and the ones that failed to be taken.
type Candidate struct {
	FeedID   string
	FeedName string
	Title    string
	Size     int64
	Torrent  bool
	// At is when the item was published, else when the feed first listed it.
	At time.Time
}

// Candidates lists the newest matched items that were not added, from the feeds that are on, newest first.
func (r *Repo) Candidates(ctx context.Context, limit int) ([]Candidate, error) {
	rows, err := r.st.Read().QueryContext(ctx,
		`SELECT s.feed_id, f.name, s.title, s.size, s.torrent, s.published, s.at FROM rss_seen s JOIN rss_feeds f ON f.id = s.feed_id
		 WHERE s.matched = 1 AND s.state IN ('seen', 'failed') AND f.enabled = 1
		 ORDER BY COALESCE(NULLIF(s.published, ''), s.at) DESC, s.key LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []Candidate
	for rows.Next() {
		var c Candidate
		var tor int
		var pub, at string
		if err := rows.Scan(&c.FeedID, &c.FeedName, &c.Title, &c.Size, &tor, &pub, &at); err != nil {
			return nil, err
		}
		c.Torrent = tor == 1
		c.At = parseTS(pub)
		if c.At.IsZero() {
			c.At = parseTS(at)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// EnabledFeeds counts the feeds that are on.
func (r *Repo) EnabledFeeds(ctx context.Context) (int, error) {
	var n int
	err := r.st.Read().QueryRowContext(ctx, `SELECT COUNT(*) FROM rss_feeds WHERE enabled = 1`).Scan(&n)
	return n, err
}
