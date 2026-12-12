// Package logring keeps the most recent structured log lines in a bounded
// in-memory ring (GONZBD-135), behind an slog handler that applies the
// redaction of package redact first, so credentials, API keys and URL secrets
// never reach the ring. It also owns the log level, which can be raised for a
// bounded time and then reverts by itself.
//
// Other components read recent lines through the Tailer interface (the
// diagnostics bundle does).
package logring

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzbd/internal/redact"
)

// Ring bounds: the ring holds at most MaxEntries lines and MaxBytes of text,
// whichever is reached first; the oldest lines go first.
const (
	MaxEntries = 5000
	MaxBytes   = 2 << 20
	// MaxLine bounds one stored line; longer ones are cut.
	MaxLine = 4096
)

// Entry is one log line.
type Entry struct {
	Seq   uint64    `json:"seq"`
	Time  time.Time `json:"time"`
	Level string    `json:"level"` // DEBUG, INFO, WARN, ERROR
	Msg   string    `json:"msg"`
	// Line is the whole structured JSON record, already redacted.
	Line string `json:"line"`
}

// Tailer is what other components need from the ring.
type Tailer interface {
	// Tail returns the newest n lines, oldest first.
	Tail(n int) []Entry
}

// Query selects lines for Select.
type Query struct {
	Level slog.Level // lines at this level or above
	Since time.Time  // zero: no lower bound
	Q     string     // case-insensitive substring of the line
	Limit int        // newest Limit lines; 0 means 200
}

// Ring is the bounded store of recent lines and the level control.
type Ring struct {
	now func() time.Time

	mu    sync.Mutex
	buf   []Entry // circular
	head  int     // index of the oldest entry
	n     int
	bytes int
	max   int // byte bound, MaxBytes unless a test lowers it
	seq   uint64

	level Level
	subs  subscribers
}

// New returns a Ring whose base level is base.
func New(base slog.Level) *Ring {
	r := &Ring{now: time.Now, buf: make([]Entry, MaxEntries), max: MaxBytes}
	r.level.base = base
	r.level.now = func() time.Time { return r.now() }
	return r
}

// SetClock replaces the clock (tests).
func (r *Ring) SetClock(now func() time.Time) { r.now = now }

// Level returns the level control. It is an slog.Leveler: give it to the
// handler that writes the real log so both follow the same level.
func (r *Ring) Level() *Level { return &r.level }

func (r *Ring) add(e Entry) {
	if len(e.Line) > MaxLine {
		e.Line = e.Line[:MaxLine]
	}
	r.mu.Lock()
	r.seq++
	e.Seq = r.seq
	if r.n == len(r.buf) {
		r.bytes -= len(r.buf[r.head].Line)
		r.head = (r.head + 1) % len(r.buf)
		r.n--
	}
	r.buf[(r.head+r.n)%len(r.buf)] = e
	r.n++
	r.bytes += len(e.Line)
	for r.bytes > r.max && r.n > 1 {
		r.bytes -= len(r.buf[r.head].Line)
		r.buf[r.head] = Entry{}
		r.head = (r.head + 1) % len(r.buf)
		r.n--
	}
	r.mu.Unlock()
}

// Len returns the number of lines held.
func (r *Ring) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.n
}

// Bytes returns the size of the stored text.
func (r *Ring) Bytes() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.bytes
}

// Tail returns the newest n lines, oldest first.
func (r *Ring) Tail(n int) []Entry {
	return r.Select(Query{Level: slog.LevelDebug - 100, Limit: n})
}

// Select returns the newest lines matching q, oldest first.
func (r *Ring) Select(q Query) []Entry {
	limit := q.Limit
	if limit < 1 {
		limit = 200
	}
	needle := strings.ToLower(q.Q)
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []Entry
	for i := r.n - 1; i >= 0 && len(out) < limit; i-- {
		e := r.buf[(r.head+i)%len(r.buf)]
		if levelOf(e.Level) < q.Level {
			continue
		}
		if !q.Since.IsZero() && e.Time.Before(q.Since) {
			break // older lines only get older
		}
		if needle != "" && !strings.Contains(strings.ToLower(e.Line), needle) {
			continue
		}
		out = append(out, e)
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// after returns up to max lines newer than seq, and how many were skipped
// because they fell out of that window.
func (r *Ring) after(seq uint64, max int) (out []Entry, skipped int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := r.n - 1; i >= 0; i-- {
		e := r.buf[(r.head+i)%len(r.buf)]
		if e.Seq <= seq {
			break
		}
		out = append(out, e)
	}
	if len(out) > max {
		skipped = len(out) - max
		out = out[:max]
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, skipped
}

func levelOf(s string) slog.Level {
	var l slog.Level
	if err := l.UnmarshalText([]byte(s)); err != nil {
		return slog.LevelInfo
	}
	return l
}

// ---- level control ----

// Level is the effective log level: the base level, or a raised one until a
// deadline. It implements slog.Leveler.
type Level struct {
	base slog.Level
	now  func() time.Time
	over atomic.Pointer[override]
}

type override struct {
	level slog.Level
	until time.Time
}

// Level returns the level in force now.
func (l *Level) Level() slog.Level {
	if o := l.over.Load(); o != nil && l.now().Before(o.until) {
		return o.level
	}
	return l.base
}

// Base is the configured level that applies when no override is active.
func (l *Level) Base() slog.Level { return l.base }

// Override returns the active override, if any.
func (l *Level) Override() (level slog.Level, until time.Time, ok bool) {
	if o := l.over.Load(); o != nil && l.now().Before(o.until) {
		return o.level, o.until, true
	}
	return 0, time.Time{}, false
}

// Set holds level until the given time, after which the base level applies
// again. A deadline that has passed clears the override.
func (l *Level) Set(level slog.Level, until time.Time) {
	if !l.now().Before(until) {
		l.over.Store(nil)
		return
	}
	l.over.Store(&override{level: level, until: until})
}

// Clear drops the override at once.
func (l *Level) Clear() { l.over.Store(nil) }

// ---- handler ----

// Handler returns the slog handler: every record that passes the level goes
// to out (the real log) and, redacted, into the ring. out should be built
// with Level() as its level so both agree.
func (r *Ring) Handler(out slog.Handler) slog.Handler {
	s := &sink{r: r}
	h := redact.NewHandler(s, redact.FormatJSON, slog.LevelDebug-100)
	return &handler{r: r, out: out, ring: h}
}

type handler struct {
	r    *Ring
	out  slog.Handler
	ring slog.Handler
}

func (h *handler) Enabled(_ context.Context, l slog.Level) bool {
	return l >= h.r.level.Level()
}

func (h *handler) Handle(ctx context.Context, rec slog.Record) error {
	var err error
	if h.out != nil && h.out.Enabled(ctx, rec.Level) {
		err = h.out.Handle(ctx, rec.Clone())
	}
	// The ring handler redacts before it formats.
	_ = h.ring.Handle(ctx, rec)
	return err
}

func (h *handler) WithAttrs(a []slog.Attr) slog.Handler {
	return &handler{r: h.r, out: h.out.WithAttrs(a), ring: h.ring.WithAttrs(a)}
}

func (h *handler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	return &handler{r: h.r, out: h.out.WithGroup(name), ring: h.ring.WithGroup(name)}
}

// sink receives the formatted JSON line of one record per Write (the slog
// JSON handler writes a whole record in one call under its own lock).
type sink struct{ r *Ring }

func (s *sink) Write(p []byte) (int, error) {
	line := string(bytes.TrimRight(p, "\n"))
	var head struct {
		Time  time.Time `json:"time"`
		Level string    `json:"level"`
		Msg   string    `json:"msg"`
	}
	if err := json.Unmarshal(p, &head); err != nil {
		head.Level, head.Msg = "INFO", line
	}
	if head.Time.IsZero() {
		head.Time = s.r.now()
	}
	s.r.add(Entry{Time: head.Time, Level: head.Level, Msg: head.Msg, Line: line})
	return len(p), nil
}
