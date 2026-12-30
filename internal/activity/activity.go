// Package activity is Gonzo's activity log (GONZBD-135): a bounded record of
// what happened (jobs finishing, servers going down, settings changing) with
// per-entry read state, fed by the main process and by the audit log. It is
// written per event, never per article, and aggregated into the "activity"
// topic of the event stream for the bell and the toasts.
package activity

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/audit"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/redact"
	"github.com/piwi3910/gonzo/internal/store"
)

// Levels.
const (
	LevelInfo    = "info"
	LevelSuccess = "success"
	LevelWarn    = "warn"
	LevelError   = "error"
)

// Sources, as the screen's source filter lists them.
const (
	SourceJob          = "job"
	SourceServer       = "server"
	SourceStorage      = "storage"
	SourceScheduler    = "scheduler"
	SourceSettings     = "settings"
	SourceAudit        = "audit"
	SourceAuth         = "auth"
	SourceNotification = "notification"
	SourceQueue        = "queue"
	SourceRSS          = "rss"
	SourceBackup       = "backup"
	SourcePlugin       = "plugin"
)

// Retention bounds: entries older than MaxAge, and the oldest beyond MaxRows,
// are pruned.
const (
	MaxAge  = 90 * 24 * time.Hour
	MaxRows = 20000
)

// Event is one entry of the log.
type Event struct {
	ID         int64     `json:"id"`
	At         time.Time `json:"at"`
	Type       string    `json:"type"`
	Source     string    `json:"source"`
	Level      string    `json:"level"`
	Title      string    `json:"title"`
	Detail     string    `json:"detail,omitempty"`
	TargetType string    `json:"target_type,omitempty"`
	TargetID   string    `json:"target_id,omitempty"`
	Actor      string    `json:"actor,omitempty"`
	// Params are the values a client puts in the text of Type (never a sentence); absent when the
	// entry has none.
	Params map[string]any `json:"params,omitempty"`
	Read   bool           `json:"read"`
}

// Publisher receives the aggregated live events (events.Bus).
type Publisher interface {
	Publish(topic, key string, data any)
}

// Service records and serves activity.
type Service struct {
	st  *store.Store
	now func() time.Time

	mu       sync.Mutex
	pub      Publisher
	listener []func(Event)

	pending  chan Event // Emit's queue, drained by Run
	seenJobs map[string]job.State

	// The queue's pause state (see ObserveQueue); queueMu is held while it is read.
	queueState func(ctx context.Context) (QueueState, error)
	queueMu    sync.Mutex
	queueKnown bool
	queueLast  QueueState
}

// EmitQueue bounds the events Emit holds before Run stores them.
const EmitQueue = 256

// New returns a Service on st.
func New(st *store.Store) *Service {
	return &Service{st: st, now: time.Now, pending: make(chan Event, EmitQueue)}
}

// SetClock replaces the clock (tests).
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// SetPublisher makes every recorded event reach live clients on topic
// "activity".
func (s *Service) SetPublisher(p Publisher) {
	s.mu.Lock()
	s.pub = p
	s.mu.Unlock()
}

// OnRecord registers f to run after an event is stored (the notification
// dispatcher). f must not block.
func (s *Service) OnRecord(f func(Event)) {
	s.mu.Lock()
	s.listener = append(s.listener, f)
	s.mu.Unlock()
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}

// Record stores e (ID, At and Read are set here; text is scrubbed of secrets)
// and announces it. The write rides the next batch of the store's writer
// (within BatchInterval): the event gets its id at once, and live clients and
// listeners are told once it is committed, in commit order, from a goroutine
// of the store's. A failed commit is logged and announces nothing. It returns
// the event with its id.
func (s *Service) Record(ctx context.Context, e Event) (Event, error) {
	if e.Level == "" {
		e.Level = LevelInfo
	}
	e.Title = clip(redact.String(e.Title), 200)
	e.Detail = clip(redact.String(e.Detail), 600)
	e.At = s.now().UTC()
	e.Read = false
	rec := e // what the writer and the announcement read; e is returned to the caller
	params := ""
	if len(rec.Params) > 0 {
		if b, err := json.Marshal(rec.Params); err == nil {
			params = redact.String(string(b))
		}
	}
	id, err := s.st.TxAsyncID(ctx, "activity", func(tx *sql.Tx, id int64) error {
		ctx := context.WithoutCancel(ctx) // runs on the store's writer: a cancelled statement would roll the whole batch back
		_, err := tx.ExecContext(ctx,
			`INSERT INTO activity(id, at, type, source, level, title, detail, target_type, target_id, actor, params) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			id, rec.At.Format(time.RFC3339Nano), rec.Type, rec.Source, rec.Level, rec.Title, rec.Detail, rec.TargetType, rec.TargetID, rec.Actor, params)
		return err
	}, func(id int64, err error) {
		if err != nil {
			slog.Warn("activity: record failed, not announced", "type", rec.Type, "err", err)
			return
		}
		ev := rec
		ev.ID = id
		s.announce(ev)
	})
	if err != nil {
		return Event{}, fmt.Errorf("activity: record %s: %w", e.Type, err)
	}
	e.ID = id
	return e, nil
}

// catchUp commits the entries still queued, so that a read shows what this
// process recorded before it (an entry otherwise waits up to the batch
// interval). Nothing is queued most of the time, and then it commits nothing.
func (s *Service) catchUp(ctx context.Context) { _ = s.st.Flush(ctx) }

// announce tells live clients and the listeners about an event that is
// stored. It runs after the commit that holds the event, so nothing is told
// about a row that could still be lost.
func (s *Service) announce(e Event) {
	s.mu.Lock()
	pub, ls := s.pub, slices.Clone(s.listener)
	s.mu.Unlock()
	if pub != nil {
		pub.Publish("activity", strconv.FormatInt(e.ID, 10), e)
	}
	for _, f := range ls {
		f(e)
	}
}

// Note records e and ignores a failure: activity is informational, so a full
// disk must not fail the action it describes.
func (s *Service) Note(ctx context.Context, e Event) {
	_, _ = s.Record(context.WithoutCancel(ctx), e)
}

// Emit queues e to be recorded by Run, for callers that must not touch the
// database (observers of job changes). It never blocks; an event beyond the
// bounded queue is dropped.
func (s *Service) Emit(e Event) {
	select {
	case s.pending <- e:
	default:
	}
}

// FromAudit mirrors an audit entry into the log, so the Audit tab shows it.
func (s *Service) FromAudit(e audit.Entry) {
	title, level := auditTitle(e)
	detail := e.Detail
	if len(e.Params) > 0 {
		detail = e.TargetID // the change itself is in Params; the detail names what it was done to
	}
	if e.Actor != "" && e.Actor != "user" {
		detail = strings.TrimSpace(e.Actor + " " + detail)
	}
	s.Note(context.Background(), Event{
		Type: "audit." + e.Action, Source: SourceAudit, Level: level, Title: title, Detail: detail,
		TargetType: e.TargetType, TargetID: e.TargetID, Actor: e.Actor, Params: e.Params,
	})
}

func auditTitle(e audit.Entry) (string, string) {
	switch e.Action {
	case "job.password.reveal":
		return "Archive password revealed", LevelInfo
	case "job.password.set":
		return "Archive password changed", LevelInfo
	case "rss.url.reveal":
		return "RSS feed address revealed", LevelInfo
	case "job.mark_completed":
		return "Failed job marked completed", LevelInfo
	case "apikey.regenerate":
		return "API key regenerated", LevelWarn
	case "push.retry":
		return "Job retried from a notification", LevelInfo
	case "push.remove":
		return "Job removed from the history from a notification", LevelInfo
	case "push.resume":
		return "Downloads resumed from a notification", LevelInfo
	case "source.enabled":
		if on, _ := e.Params["enabled"].(bool); on {
			return "Source switched on", LevelInfo
		}
		return "Source switched off", LevelInfo
	case "source.renamed":
		return "Source renamed", LevelInfo
	case "plugin.network":
		if on, _ := e.Params["granted"].(bool); on {
			return "Plugin network access granted", LevelInfo
		}
		return "Plugin network access revoked", LevelWarn
	case "plugin.allow_unsigned":
		if on, _ := e.Params["allowed"].(bool); on {
			return "Unsigned plugins allowed", LevelWarn
		}
		return "Unsigned plugins not allowed", LevelInfo
	case "settings.verify_tls":
		if off, _ := e.Params["off"].([]string); len(off) > 0 {
			return "Certificate verification switched off for some calls", LevelWarn
		}
		return "Certificate verification is on for every call", LevelInfo
	case "push.refused":
		return "Notification action refused", LevelWarn
	}
	return "Audit: " + e.Action, LevelInfo
}

// Filter selects entries for List.
type Filter struct {
	Type   string // exact type, or a prefix ending in "." (e.g. "job.")
	Source string
	Level  string // info, success, warn or error
	Unread bool
	Q      string // substring of the title or detail
	Before int64  // cursor: only entries with a lower id
	Limit  int
}

// Counts are the numbers behind the screen's tabs, over the whole log.
type Counts struct {
	All    int `json:"all"`
	Unread int `json:"unread"`
	Warn   int `json:"warn"`
	Error  int `json:"error"`
	Audit  int `json:"audit"`
}

// Page is one page of List, newest first.
type Page struct {
	Events []Event `json:"events"`
	// NextCursor is empty on the last page; pass it as cursor for the next.
	NextCursor string `json:"next_cursor"`
	Counts     Counts `json:"counts"`
}

// DefaultLimit and MaxLimit bound a page.
const (
	DefaultLimit = 50
	MaxLimit     = 200
)

// queueTypes maps the deprecated v0.1.0 activity types for pausing and
// resuming to the types that replaced them; oldQueueType is the reverse.
var (
	queueTypes   = map[string]string{"status.paused": "queue.paused", "status.resumed": "queue.resumed", "queue.paused": "queue.paused", "queue.resumed": "queue.resumed"}
	oldQueueType = map[string]string{"queue.paused": "status.paused", "queue.resumed": "status.resumed"}
)

func (f Filter) where() (string, []any) {
	var conds []string
	var args []any
	if f.Type != "" {
		if strings.HasSuffix(f.Type, ".") {
			conds = append(conds, `type LIKE ? ESCAPE '\'`)
			args = append(args, likeEscape(f.Type)+"%")
		} else if t, ok := queueTypes[f.Type]; ok {
			// The v0.1.0 names status.paused and status.resumed (deprecated)
			// and the queue.* names are one filter; entries recorded before
			// the rename keep their old type.
			conds = append(conds, `type IN (?, ?)`)
			args = append(args, t, oldQueueType[t])
		} else {
			conds = append(conds, `type = ?`)
			args = append(args, f.Type)
		}
	}
	if f.Source != "" {
		conds = append(conds, `source = ?`)
		args = append(args, f.Source)
	}
	if f.Level != "" {
		conds = append(conds, `level = ?`)
		args = append(args, f.Level)
	}
	if f.Unread {
		conds = append(conds, `read = 0`)
	}
	if f.Q != "" {
		conds = append(conds, `(title LIKE ? ESCAPE '\' OR detail LIKE ? ESCAPE '\')`)
		p := "%" + likeEscape(f.Q) + "%"
		args = append(args, p, p)
	}
	if len(conds) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

func likeEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// ErrBadCursor is returned for a cursor List did not hand out.
var ErrBadCursor = errors.New("activity: invalid cursor")

// ParseCursor reads a cursor; the empty string is "from the newest".
func ParseCursor(c string) (int64, error) {
	if c == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(c, 10, 64)
	if err != nil || n < 1 {
		return 0, ErrBadCursor
	}
	return n, nil
}

// List returns a page of entries matching f, newest first, with the tab
// counts of the whole log.
func (s *Service) List(ctx context.Context, f Filter) (Page, error) {
	s.catchUp(ctx)
	limit := f.Limit
	if limit < 1 {
		limit = DefaultLimit
	}
	limit = min(limit, MaxLimit)
	where, args := f.where()
	if f.Before > 0 {
		if where == "" {
			where = " WHERE id < ?"
		} else {
			where += " AND id < ?"
		}
		args = append(args, f.Before)
	}
	rows, err := s.st.Read().QueryContext(ctx,
		`SELECT id, at, type, source, level, title, detail, target_type, target_id, actor, params, read FROM activity`+where+` ORDER BY id DESC LIMIT ?`,
		append(args, limit+1)...)
	if err != nil {
		return Page{}, fmt.Errorf("activity: list: %w", err)
	}
	defer func() { _ = rows.Close() }()
	p := Page{Events: []Event{}}
	for rows.Next() {
		var e Event
		var at string
		var read int
		var params string
		if err := rows.Scan(&e.ID, &at, &e.Type, &e.Source, &e.Level, &e.Title, &e.Detail, &e.TargetType, &e.TargetID, &e.Actor, &params, &read); err != nil {
			return Page{}, err
		}
		if params != "" {
			_ = json.Unmarshal([]byte(params), &e.Params)
		}
		e.At, _ = time.Parse(time.RFC3339Nano, at)
		e.Read = read != 0
		p.Events = append(p.Events, e)
	}
	if err := rows.Err(); err != nil {
		return Page{}, err
	}
	if len(p.Events) > limit {
		p.Events = p.Events[:limit]
		p.NextCursor = strconv.FormatInt(p.Events[limit-1].ID, 10)
	}
	p.Counts, err = s.Counts(ctx)
	return p, err
}

// Counts returns the tab counts.
func (s *Service) Counts(ctx context.Context) (Counts, error) {
	s.catchUp(ctx)
	var c Counts
	var unread, warn, errN, aud sql.NullInt64
	err := s.st.Read().QueryRowContext(ctx,
		`SELECT COUNT(*), SUM(read = 0), SUM(level = 'warn'), SUM(level = 'error'), SUM(source = 'audit') FROM activity`).
		Scan(&c.All, &unread, &warn, &errN, &aud)
	if err != nil {
		return c, fmt.Errorf("activity: counts: %w", err)
	}
	c.Unread, c.Warn, c.Error, c.Audit = int(unread.Int64), int(warn.Int64), int(errN.Int64), int(aud.Int64)
	return c, nil
}

// MarkRead marks the entries with the given ids as read, and every entry up
// to and including upTo when upTo is positive. It returns how many entries
// changed and the unread count after.
func (s *Service) MarkRead(ctx context.Context, ids []int64, upTo int64) (changed, unread int, err error) {
	err = s.st.Tx(ctx, func(tx *sql.Tx) error {
		if upTo > 0 {
			res, err := tx.ExecContext(ctx, `UPDATE activity SET read = 1 WHERE read = 0 AND id <= ?`, upTo)
			if err != nil {
				return err
			}
			n, _ := res.RowsAffected()
			changed += int(n)
		}
		for _, id := range ids {
			res, err := tx.ExecContext(ctx, `UPDATE activity SET read = 1 WHERE read = 0 AND id = ?`, id)
			if err != nil {
				return err
			}
			n, _ := res.RowsAffected()
			changed += int(n)
		}
		return tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM activity WHERE read = 0`).Scan(&unread)
	})
	if err != nil {
		return 0, 0, fmt.Errorf("activity: mark read: %w", err)
	}
	return changed, unread, nil
}

// LatestID returns the id of the newest entry, 0 for an empty log.
func (s *Service) LatestID(ctx context.Context) (int64, error) {
	s.catchUp(ctx)
	var id sql.NullInt64
	if err := s.st.Read().QueryRowContext(ctx, `SELECT MAX(id) FROM activity`).Scan(&id); err != nil {
		return 0, err
	}
	return id.Int64, nil
}

// Prune deletes entries older than MaxAge and the oldest beyond MaxRows. It
// returns how many were removed.
func (s *Service) Prune(ctx context.Context) (int, error) {
	cutoff := s.now().Add(-MaxAge).UTC().Format(time.RFC3339Nano)
	var removed int
	err := s.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM activity WHERE at < ?`, cutoff)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		removed = int(n)
		res, err = tx.ExecContext(ctx,
			`DELETE FROM activity WHERE id <= (SELECT id FROM activity ORDER BY id DESC LIMIT 1 OFFSET ?)`, MaxRows)
		if err != nil {
			return err
		}
		n, _ = res.RowsAffected()
		removed += int(n)
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("activity: prune: %w", err)
	}
	return removed, nil
}

// Run stores the events queued by Emit, and prunes at start and then once a
// day, until ctx is done.
func (s *Service) Run(ctx context.Context) error {
	t := time.NewTicker(24 * time.Hour)
	defer t.Stop()
	if _, err := s.Prune(ctx); err != nil && ctx.Err() == nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case e := <-s.pending:
			s.Note(ctx, e)
		case <-t.C:
			if _, err := s.Prune(ctx); err != nil && ctx.Err() == nil {
				return err
			}
		}
	}
}
