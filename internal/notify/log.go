package notify

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/lazyre"
	"github.com/piwi3910/gonzo/internal/redact"
	"github.com/piwi3910/gonzo/internal/store"
)

// Kinds of delivery target in the log.
const (
	TargetChannel = "channel"
	TargetWebhook = "webhook"
	TargetPush    = "push"
)

// StatusSkipped is a delivery that was not tried: quiet hours or a filter.
const StatusSkipped = "skipped"

// Log retention defaults and bounds (settings notification_log_days and
// notification_log_rows).
const (
	DefaultLogDays = 30
	DefaultLogRows = 5000
	MaxLogDays     = 365
	MaxLogRows     = 100000
	keyLogDays     = "notification_log_days"
	keyLogRows     = "notification_log_rows"
	maxPreview     = 512
)

// Retention is how long and how much of the notification log is kept.
type Retention struct {
	Days int `json:"days"`
	Rows int `json:"max_events"`
}

// LogEvent is one event that fired, with its delivery attempts.
type LogEvent struct {
	ID         int64     `json:"id"`
	At         time.Time `json:"at"`
	Type       string    `json:"type"`
	Level      string    `json:"level"`
	Source     string    `json:"source,omitempty"`
	Subject    string    `json:"subject,omitempty"`
	Message    string    `json:"message,omitempty"`
	TargetType string    `json:"target_type,omitempty"`
	TargetID   string    `json:"target_id,omitempty"`
	// Code and Params are present for a coded event (see Coded); Subject and Message are then empty
	// and the web app words the entry.
	Code   string         `json:"code,omitempty"`
	Params map[string]any `json:"params,omitempty"`
	// SourceKind is the protocol of the job the event is about (nzb, torrent, debrid, http, remote),
	// filled in by the API when the job still exists.
	SourceKind string     `json:"source_kind,omitempty"`
	Deliveries []Delivery `json:"deliveries"`

	title string
}

// LogFilter selects log entries. Empty fields match everything.
type LogFilter struct {
	Event  string // an event key
	Target string // a channel, webhook or "push"
	Kind   string // channel, webhook or push
	Result string // ok, failed, retrying or skipped
	Before int64  // an id: only entries older than it
	Limit  int
}

// Log is the notification log: the events that fired and every delivery of
// them, in one store for channels, webhooks and web push. Only the main
// process writes it.
type Log struct {
	st *store.Store

	mu       sync.Mutex
	prunedAt time.Time
}

// NewLog returns a Log on st.
func NewLog(st *store.Store) *Log { return &Log{st: st} }

// RecordEventAsync stores an event that fired, with an id taken up front: the
// write rides the next batch of the store's writer (within BatchInterval) and
// after runs once that batch has committed, with the id and nil, or with the
// error when the event was not stored. Deliveries of the event refer to its
// id, so they must be made from after, not before it. after runs on a
// goroutine of the store's, after the commit, in commit order. It returns an
// error only when the write could not be queued; then after does not run.
func (l *Log) RecordEventAsync(ctx context.Context, m Message, subject string, after func(id int64, err error)) error {
	_, err := l.st.TxAsyncID(ctx, "notification_events", func(tx *sql.Tx, id int64) error {
		ctx := context.WithoutCancel(ctx) // runs on the store's writer: a cancelled statement would roll the whole batch back
		_, err := tx.ExecContext(ctx,
			`INSERT INTO notification_events(id, at, type, level, source, subject, title, detail, target_type, target_id, hold, code, params) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			id, m.At.UTC().Format(time.RFC3339Nano), m.Type, m.Level, m.Source, clipText(subject, 200), clipText(m.Title, 300), clipText(m.Detail, 600), m.TargetType, m.TargetID, m.Hold, m.Code, paramsJSON(m.Params))
		return err
	}, func(id int64, err error) {
		if err == nil {
			l.maybePrune(context.Background())
		}
		if after != nil {
			after(id, err)
		}
	})
	if err != nil {
		return fmt.Errorf("notify: record event: %w", err)
	}
	return nil
}

// RecordEvent is RecordEventAsync for a caller that needs the event stored
// before it goes on: it waits for the commit and returns the id.
func (l *Log) RecordEvent(ctx context.Context, m Message, subject string) (int64, error) {
	type res struct {
		id  int64
		err error
	}
	ch := make(chan res, 1)
	if err := l.RecordEventAsync(ctx, m, subject, func(id int64, err error) { ch <- res{id, err} }); err != nil {
		return 0, err
	}
	_ = l.st.Flush(ctx) // do not hold the batch back for the interval
	select {
	case r := <-ch:
		if r.err != nil {
			return 0, fmt.Errorf("notify: record event: %w", r.err)
		}
		return r.id, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

// Event returns one event, without deliveries, for a re-send.
func (l *Log) Event(ctx context.Context, id int64) (Message, bool, error) {
	var m Message
	var at, params string
	err := l.st.Read().QueryRowContext(ctx,
		`SELECT at, type, level, source, title, detail, target_type, target_id, hold, code, params FROM notification_events WHERE id = ?`, id).
		Scan(&at, &m.Type, &m.Level, &m.Source, &m.Title, &m.Detail, &m.TargetType, &m.TargetID, &m.Hold, &m.Code, &params)
	if errors.Is(err, sql.ErrNoRows) {
		return Message{}, false, nil
	}
	if err != nil {
		return Message{}, false, err
	}
	m.At, _ = time.Parse(time.RFC3339Nano, at)
	if params != "" {
		_ = json.Unmarshal([]byte(params), &m.Params)
	}
	return m, true, nil
}

// AddDelivery stores one attempt and returns its id. Text fields are
// scrubbed and bounded here, whatever the caller passed.
func (l *Log) AddDelivery(ctx context.Context, d Delivery) (int64, error) {
	if d.At.IsZero() {
		d.At = time.Now()
	}
	signed := 0
	if d.Signed {
		signed = 1
	}
	var id int64
	err := l.st.Tx(ctx, func(tx *sql.Tx) error {
		var ev any
		if d.EventID != 0 {
			ev = d.EventID
		}
		res, err := tx.ExecContext(ctx,
			`INSERT INTO notification_deliveries(event_id, kind, target_id, target_name, method, at, event, attempt, status, reason,
			   duration_ms, http_method, target, signed, request, response_code, response_body, error)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			ev, d.Kind, d.TargetID, d.TargetName, d.Method, d.At.UTC().Format(time.RFC3339Nano), d.Event, max(d.Attempt, 1), d.Status, d.Reason,
			d.DurationMS, d.HTTPMethod, d.Target, signed, clipText(redact.String(d.Request), maxPreview), d.ResponseCode,
			clipText(redact.String(d.ResponseBody), MaxResponseBody), clipText(redact.String(d.Error), 300))
		if err != nil {
			return err
		}
		id, err = res.LastInsertId()
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("notify: record delivery: %w", err)
	}
	return id, nil
}

const deliveryCols = `id, COALESCE(event_id, 0), kind, target_id, target_name, method, at, event, attempt, status, reason,
	duration_ms, http_method, target, signed, request, response_code, response_body, error`

func scanDelivery(r rowScanner) (Delivery, error) {
	var d Delivery
	var at string
	var signed int
	if err := r.Scan(&d.ID, &d.EventID, &d.Kind, &d.TargetID, &d.TargetName, &d.Method, &at, &d.Event, &d.Attempt, &d.Status, &d.Reason,
		&d.DurationMS, &d.HTTPMethod, &d.Target, &signed, &d.Request, &d.ResponseCode, &d.ResponseBody, &d.Error); err != nil {
		return d, err
	}
	d.Signed = signed != 0
	d.At, _ = time.Parse(time.RFC3339Nano, at)
	return d, nil
}

// Delivery returns one stored attempt.
func (l *Log) Delivery(ctx context.Context, id int64) (Delivery, bool, error) {
	d, err := scanDelivery(l.st.Read().QueryRowContext(ctx, `SELECT `+deliveryCols+` FROM notification_deliveries WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Delivery{}, false, nil
	}
	return d, err == nil, err
}

// where builds the delivery conditions of f; args follow.
func (f LogFilter) deliveryWhere(prefix string) (string, []any) {
	var conds []string
	var args []any
	if f.Kind != "" {
		conds, args = append(conds, prefix+"kind = ?"), append(args, f.Kind)
	}
	if f.Target != "" {
		conds, args = append(conds, prefix+"target_id = ?"), append(args, f.Target)
	}
	if f.Result != "" {
		conds, args = append(conds, prefix+"status = ?"), append(args, f.Result)
	}
	return strings.Join(conds, " AND "), args
}

func clampLimit(n int) int {
	if n <= 0 {
		return 50
	}
	return min(n, 200)
}

// Events returns events newest first, each with its deliveries oldest first.
// A delivery filter (target, kind, result) keeps the events that have a
// matching delivery. next is the cursor of the following page, 0 at the end.
func (l *Log) Events(ctx context.Context, f LogFilter) (out []LogEvent, next int64, err error) {
	limit := clampLimit(f.Limit)
	q := `SELECT id, at, type, level, source, subject, title, detail, target_type, target_id, code, params FROM notification_events e WHERE 1=1`
	var args []any
	if f.Event != "" {
		q, args = q+` AND e.type = ?`, append(args, f.Event)
	}
	if f.Before > 0 {
		q, args = q+` AND e.id < ?`, append(args, f.Before)
	}
	if dw, da := f.deliveryWhere("d."); dw != "" {
		q += ` AND EXISTS (SELECT 1 FROM notification_deliveries d WHERE d.event_id = e.id AND ` + dw + `)`
		args = append(args, da...)
	}
	q += ` ORDER BY e.id DESC LIMIT ?`
	args = append(args, limit+1)
	rows, err := l.st.Read().QueryContext(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()
	out = []LogEvent{}
	idx := map[int64]int{}
	for rows.Next() {
		var e LogEvent
		var at, detail, params string
		if err := rows.Scan(&e.ID, &at, &e.Type, &e.Level, &e.Source, &e.Subject, &e.title, &detail, &e.TargetType, &e.TargetID, &e.Code, &params); err != nil {
			return nil, 0, err
		}
		if params != "" {
			_ = json.Unmarshal([]byte(params), &e.Params)
		}
		e.At, _ = time.Parse(time.RFC3339Nano, at)
		e.Message = firstNonEmpty(detail, e.title)
		if e.Subject == "" {
			e.Subject = e.title
		}
		e.Deliveries = []Delivery{}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if len(out) > limit {
		out = out[:limit]
		next = out[limit-1].ID
	}
	for i, e := range out {
		idx[e.ID] = i
	}
	if len(out) == 0 {
		return out, 0, nil
	}
	ids := make([]any, 0, len(out))
	marks := make([]string, 0, len(out))
	for _, e := range out {
		ids, marks = append(ids, e.ID), append(marks, "?")
	}
	drows, err := l.st.Read().QueryContext(ctx,
		`SELECT `+deliveryCols+` FROM notification_deliveries WHERE event_id IN (`+strings.Join(marks, ",")+`) ORDER BY id`, ids...) //nolint:gosec // only "?" placeholders are joined
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = drows.Close() }()
	for drows.Next() {
		d, err := scanDelivery(drows)
		if err != nil {
			return nil, 0, err
		}
		i := idx[d.EventID]
		out[i].Deliveries = append(out[i].Deliveries, d)
	}
	return out, next, drows.Err()
}

// Deliveries returns attempts newest first, flat, for the webhook history.
func (l *Log) Deliveries(ctx context.Context, f LogFilter) (out []Delivery, next int64, err error) {
	limit := clampLimit(f.Limit)
	q := `SELECT ` + deliveryCols + ` FROM notification_deliveries d WHERE 1=1`
	var args []any
	if dw, da := f.deliveryWhere(""); dw != "" {
		q, args = q+` AND `+dw, append(args, da...)
	}
	if f.Event != "" {
		q, args = q+` AND event = ?`, append(args, f.Event)
	}
	if f.Before > 0 {
		q, args = q+` AND id < ?`, append(args, f.Before)
	}
	q += ` ORDER BY id DESC LIMIT ?`
	args = append(args, limit+1)
	rows, err := l.st.Read().QueryContext(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()
	out = []Delivery{}
	for rows.Next() {
		d, err := scanDelivery(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, d)
	}
	if len(out) > limit {
		out = out[:limit]
		next = out[limit-1].ID
	}
	return out, next, rows.Err()
}

// Retention reads the retention settings.
func (l *Log) Retention(ctx context.Context) Retention {
	r := Retention{Days: DefaultLogDays, Rows: DefaultLogRows}
	get := func(key string, dst *int) {
		var v string
		if l.st.Read().QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, key).Scan(&v) == nil {
			if n, err := strconv.Atoi(v); err == nil && n > 0 {
				*dst = n
			}
		}
	}
	get(keyLogDays, &r.Days)
	get(keyLogRows, &r.Rows)
	return r
}

// SetRetention stores the retention settings and prunes at once.
func (l *Log) SetRetention(ctx context.Context, r Retention) error {
	if r.Days < 1 || r.Days > MaxLogDays {
		return fmt.Errorf("days must be 1 to %d", MaxLogDays)
	}
	if r.Rows < 100 || r.Rows > MaxLogRows {
		return fmt.Errorf("max_events must be 100 to %d", MaxLogRows)
	}
	err := l.st.Tx(ctx, func(tx *sql.Tx) error {
		for k, v := range map[string]int{keyLogDays: r.Days, keyLogRows: r.Rows} {
			if _, err := tx.ExecContext(ctx, `INSERT INTO settings(key, value, updated_at) VALUES (?, ?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
				k, strconv.Itoa(v), time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return l.Prune(ctx, time.Now())
}

// maybePrune prunes at most once a minute, so a burst of events costs one pass.
func (l *Log) maybePrune(ctx context.Context) {
	l.mu.Lock()
	due := time.Since(l.prunedAt) > time.Minute
	if due {
		l.prunedAt = time.Now()
	}
	l.mu.Unlock()
	if due {
		_ = l.Prune(context.WithoutCancel(ctx), time.Now())
	}
}

// Prune deletes what is older than the retention days and what exceeds the
// retention count: the oldest events with their deliveries go first.
func (l *Log) Prune(ctx context.Context, now time.Time) error {
	r := l.Retention(ctx)
	cutoff := now.AddDate(0, 0, -r.Days).UTC().Format(time.RFC3339Nano)
	return l.st.Tx(ctx, func(tx *sql.Tx) error {
		for _, q := range []struct {
			sql  string
			args []any
		}{
			{`DELETE FROM notification_deliveries WHERE event_id IN (SELECT id FROM notification_events WHERE at < ?)`, []any{cutoff}},
			{`DELETE FROM notification_events WHERE at < ?`, []any{cutoff}},
			{`DELETE FROM notification_deliveries WHERE event_id IS NULL AND at < ?`, []any{cutoff}},
			{`DELETE FROM notification_deliveries WHERE event_id IN (SELECT id FROM notification_events ORDER BY id DESC LIMIT -1 OFFSET ?)`, []any{r.Rows}},
			{`DELETE FROM notification_events WHERE id IN (SELECT id FROM notification_events ORDER BY id DESC LIMIT -1 OFFSET ?)`, []any{r.Rows}},
			{`DELETE FROM notification_deliveries WHERE event_id IS NULL AND id IN (SELECT id FROM notification_deliveries WHERE event_id IS NULL ORDER BY id DESC LIMIT -1 OFFSET ?)`, []any{r.Rows}},
		} {
			if _, err := tx.ExecContext(ctx, q.sql, q.args...); err != nil {
				return err
			}
		}
		return nil
	})
}

// ---- scrubbing ----

func clipText(s string, n int) string {
	s = strings.ToValidUTF8(s, "�")
	if len(s) <= n {
		return s
	}
	cut := n
	for cut > 0 && cut < len(s) && s[cut]&0xC0 == 0x80 {
		cut--
	}
	return s[:cut] + "…"
}

var tokenSegment = lazyre.New(`^[A-Za-z0-9_~.-]{16,}$`)

// SafeTarget is the host and path of a URL for the log: no user info, no
// query, no secret value, and any path segment that looks like a token or an
// id (16 or more URL-safe characters with a digit) replaced by "…". That
// keeps a Discord or Slack webhook URL from putting its token in the log.
func SafeTarget(raw string, secrets []string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return ""
	}
	segs := strings.Split(u.EscapedPath(), "/")
	for i, s := range segs {
		for _, sec := range secrets {
			if len(sec) >= 4 && strings.Contains(s, sec) {
				s = "…"
			}
		}
		if tokenSegment.MatchString(s) && strings.ContainsAny(s, "0123456789") {
			s = "…"
		}
		segs[i] = s
	}
	return u.Host + strings.Join(segs, "/")
}

// SafePreview scrubs a request body for the log.
func SafePreview(body []byte, secrets []string) string {
	t := cleanBody(string(body), secrets)
	return clipText(t, maxPreview)
}

// expandSecrets adds, for every secret that is a URL, the parts of it that
// are secrets by themselves: path segments (a token in the path) and query
// values. Error texts and response bodies often echo just those.
func expandSecrets(in []string) []string {
	out := slices.Clone(in)
	for _, s := range in {
		out = append(out, urlParts(s, false)...)
	}
	return out
}

// urlParts lists the secret-looking parts of a URL. all takes every path
// segment of 6 or more characters; otherwise only token-like ones (16 or more
// URL-safe characters with a digit).
func urlParts(raw string, tokensOnly bool) []string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return nil
	}
	var out []string
	for _, seg := range strings.Split(u.Path, "/") {
		if tokensOnly {
			if tokenSegment.MatchString(seg) && strings.ContainsAny(seg, "0123456789") {
				out = append(out, seg)
			}
		} else if len(seg) >= 6 {
			out = append(out, seg)
		}
	}
	for _, vs := range u.Query() {
		for _, v := range vs {
			if len(v) >= 6 {
				out = append(out, v)
			}
		}
	}
	return out
}

// paramsJSON stores the params of a coded event; credentials are redacted like in the activity log.
func paramsJSON(p map[string]any) string {
	if len(p) == 0 {
		return ""
	}
	b, err := json.Marshal(p)
	if err != nil {
		return ""
	}
	return redact.String(string(b))
}
