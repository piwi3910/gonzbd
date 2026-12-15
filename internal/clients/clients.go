// Package clients remembers which programs talk to the SABnzbd API (Sonarr,
// Radarr, ...): their name and version from the User-Agent, the scope of the
// API key they use and when they were last seen. A call is recorded in
// memory only; the main process writes the changes to the database every
// half minute and when it stops, so even a client that polls several times a
// second costs one small write per interval.
package clients

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// Limits that keep the table small: names come from a header any caller
// controls, so the number of distinct clients is capped.
const (
	maxClients    = 64
	flushEvery    = 30 * time.Second
	forgetAfter   = 90 * 24 * time.Hour
	maxNameLength = 40
)

// Client is one client seen on the API.
type Client struct {
	Name      string    `json:"name"`
	Version   string    `json:"version"`
	Scope     string    `json:"scope"` // main or nzb
	FirstSeen time.Time `json:"first_seen"`
	LastSeen  time.Time `json:"last_seen"`
	Calls     int64     `json:"calls"`
}

type key struct{ name, scope string }

type entry struct {
	Client
	pending int64 // calls not written yet
	dirty   bool
}

// Tracker records calls and writes them periodically.
type Tracker struct {
	st  *store.Store
	now func() time.Time

	mu sync.Mutex
	m  map[key]*entry
}

// New returns a Tracker on st.
func New(st *store.Store) *Tracker {
	return &Tracker{st: st, now: time.Now, m: map[key]*entry{}}
}

// Seen records one call. It takes a lock and updates a map: no I/O.
func (t *Tracker) Seen(name, version, scope string) {
	if name == "" || len(name) > maxNameLength || !knownScope(scope) {
		return
	}
	now := t.now().UTC()
	k := key{name, scope}
	t.mu.Lock()
	defer t.mu.Unlock()
	e, ok := t.m[k]
	if !ok {
		if len(t.m) >= maxClients {
			t.evictLocked()
		}
		e = &entry{Client: Client{Name: name, Scope: scope, FirstSeen: now}}
		t.m[k] = e
	}
	e.Version, e.LastSeen, e.Calls = version, now, e.Calls+1
	e.pending++
	e.dirty = true
}

// evictLocked drops the client seen longest ago, preferring one that has
// nothing left to write.
func (t *Tracker) evictLocked() {
	var oldest *entry
	for _, e := range t.m {
		if e.dirty {
			continue
		}
		if oldest == nil || e.LastSeen.Before(oldest.LastSeen) {
			oldest = e
		}
	}
	if oldest == nil {
		for _, e := range t.m {
			if oldest == nil || e.LastSeen.Before(oldest.LastSeen) {
				oldest = e
			}
		}
	}
	if oldest != nil {
		delete(t.m, key{oldest.Name, oldest.Scope})
	}
}

// Flush writes the changes since the last flush.
func (t *Tracker) Flush(ctx context.Context) error {
	t.mu.Lock()
	var batch []entry
	for _, e := range t.m {
		if e.dirty {
			batch = append(batch, *e)
			e.pending, e.dirty = 0, false
		}
	}
	t.mu.Unlock()
	if len(batch) == 0 {
		return nil
	}
	err := t.st.Tx(ctx, func(tx *sql.Tx) error {
		for _, e := range batch {
			if _, err := tx.ExecContext(ctx, `INSERT INTO sab_clients(name, scope, version, first_seen, last_seen, calls) VALUES (?,?,?,?,?,?)
ON CONFLICT(name, scope) DO UPDATE SET version = excluded.version, last_seen = excluded.last_seen, calls = calls + excluded.calls`,
				e.Name, e.Scope, e.Version, e.FirstSeen.Format(time.RFC3339Nano), e.LastSeen.Format(time.RFC3339Nano), e.pending); err != nil {
				return err
			}
		}
		cut := t.now().UTC().Add(-forgetAfter).Format(time.RFC3339Nano)
		if _, err := tx.ExecContext(ctx, `DELETE FROM sab_clients WHERE last_seen < ?`, cut); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM sab_clients WHERE rowid IN (SELECT rowid FROM sab_clients ORDER BY last_seen DESC LIMIT -1 OFFSET ?)`, maxClients)
		return err
	})
	if err != nil {
		// Put the counts back so the next flush retries them.
		t.mu.Lock()
		for _, e := range batch {
			if cur, ok := t.m[key{e.Name, e.Scope}]; ok {
				cur.pending += e.pending
				cur.dirty = true
			}
		}
		t.mu.Unlock()
		return fmt.Errorf("clients: flush: %w", err)
	}
	return nil
}

// Run flushes every half minute until ctx ends, then once more.
func (t *Tracker) Run(ctx context.Context, onErr func(error)) {
	tk := time.NewTicker(flushEvery)
	defer tk.Stop()
	for {
		select {
		case <-ctx.Done():
			// The final write must outlive the cancelled context.
			if err := t.Flush(context.WithoutCancel(ctx)); err != nil && onErr != nil {
				onErr(err)
			}
			return
		case <-tk.C:
			if err := t.Flush(ctx); err != nil && onErr != nil {
				onErr(err)
			}
		}
	}
}

// List returns the clients seen, most recently seen first: what is stored
// plus what has not been written yet.
func (t *Tracker) List(ctx context.Context) ([]Client, error) {
	rows, err := t.st.Read().QueryContext(ctx, `SELECT name, scope, version, first_seen, last_seen, calls FROM sab_clients`)
	if err != nil {
		return nil, fmt.Errorf("clients: list: %w", err)
	}
	defer func() { _ = rows.Close() }()
	byKey := map[key]Client{}
	for rows.Next() {
		var c Client
		var first, last string
		if err := rows.Scan(&c.Name, &c.Scope, &c.Version, &first, &last, &c.Calls); err != nil {
			return nil, err
		}
		c.FirstSeen, _ = time.Parse(time.RFC3339Nano, first)
		c.LastSeen, _ = time.Parse(time.RFC3339Nano, last)
		byKey[key{c.Name, c.Scope}] = c
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	t.mu.Lock()
	for k, e := range t.m {
		c, ok := byKey[k]
		if !ok {
			byKey[k] = e.Client
			continue
		}
		// The stored row does not have the calls since the last flush.
		c.Calls += e.pending
		if e.LastSeen.After(c.LastSeen) {
			c.LastSeen, c.Version = e.LastSeen, e.Version
		}
		byKey[k] = c
	}
	t.mu.Unlock()
	out := make([]Client, 0, len(byKey))
	for _, c := range byKey {
		out = append(out, c)
	}
	sortClients(out)
	if len(out) > maxClients {
		out = out[:maxClients] // what is stored and what is in memory may differ
	}
	return out, nil
}

func sortClients(cs []Client) {
	slices.SortFunc(cs, func(a, b Client) int {
		if c := b.LastSeen.Compare(a.LastSeen); c != 0 {
			return c
		}
		return strings.Compare(a.Name, b.Name)
	})
}

// knownScope reports whether scope is one a key can carry: the two SABnzbd
// keys (main, nzb) or the scope of a per-client key (GONZBD-138).
func knownScope(scope string) bool {
	switch scope {
	case "main", "nzb", "full", "add_only", "read_only", "own_jobs_only", "widget":
		return true
	}
	return false
}
