package activity

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

// seenCap bounds the jobs ObserveJob remembers; past it the memory is reset,
// which at worst repeats one entry.
const seenCap = 4096

// ObserveJob is job.Repo.OnChange: it queues an entry when a job reaches
// completed or failed. It does no I/O.
func (s *Service) ObserveJob(j job.Job) {
	s.mu.Lock()
	if s.seenJobs == nil {
		s.seenJobs = map[string]job.State{}
	}
	prev := s.seenJobs[j.ID]
	if len(s.seenJobs) >= seenCap {
		clear(s.seenJobs)
	}
	s.seenJobs[j.ID] = j.State
	s.mu.Unlock()
	if prev == j.State {
		return
	}
	if j.MarkedCompleted {
		// Marked by hand: not a download completion, so no job.completed (the
		// API records its own entry).
		return
	}
	switch j.State {
	case job.Completed:
		var parts []string
		if j.Category != "" {
			parts = append(parts, j.Category)
		}
		if j.Bytes > 0 {
			parts = append(parts, FormatBytes(j.Bytes))
		}
		d := strings.Join(parts, " · ")
		s.Emit(Event{Type: "job.completed", Source: SourceJob, Level: LevelSuccess, Title: j.Name + " completed", Detail: d, TargetType: "job", TargetID: j.ID})
	case job.Failed:
		d := j.Explanation
		if d == "" {
			d = "No reason was recorded."
		}
		s.Emit(Event{Type: "job.failed", Source: SourceJob, Level: LevelError, Title: j.Name + " failed", Detail: d, TargetType: "job", TargetID: j.ID})
	}
}

// FormatBytes writes n in binary units, e.g. "14.0 GB".
func FormatBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	f, i := float64(n), 0
	for ; f >= unit && i < 4; i++ {
		f /= unit
	}
	return fmt.Sprintf("%.1f %s", f, []string{"B", "KB", "MB", "GB", "TB"}[i])
}

// ServerState is what the Watcher needs to know about one server.
type ServerState struct {
	ID, Name   string
	Down       bool
	Failures   int
	LastError  string
	NextRetry  time.Time
	QuotaUsed  int64
	QuotaBytes int64 // 0: no quota
	// QuotaPeriod names the quota period the usage belongs to (its next reset,
	// or "block" for a quota that never renews); alerts fire once per period.
	QuotaPeriod string
}

// WatchOptions configure a Watcher.
type WatchOptions struct {
	Service *Service
	Servers func() []ServerState
	// QueueTotal returns the number of jobs in the queue; nil turns off the
	// "queue finished" entry.
	QueueTotal func(ctx context.Context) (int, error)
	// Quota holds the alert thresholds and what was announced; nil turns the
	// quota alerts off.
	Quota *QuotaAlerts
	// ReplyChanges returns the servers that started or stopped returning
	// errors since the last call (replies.Tracker.Transitions); nil turns the
	// entries off.
	ReplyChanges func() []ReplyChange
	Every        time.Duration // default 30 s
	Logger       *slog.Logger
}

// ReplyChange is a server that started or stopped returning errors.
type ReplyChange struct {
	ServerID string
	Name     string
	Started  bool
	// Top is the most frequent error ("502 too many connections") and Count
	// how many errors came in the last five minutes.
	Top   string
	Count int64
}

type serverMemo struct {
	down bool
	// quotaPeriod and quotaFired are the thresholds announced in the period
	// the server is in; quotaFired is nil until they were read from the store.
	quotaPeriod string
	quotaFired  map[int]bool
}

// Watcher turns state changes it polls for (a server going down or coming
// back, a quota running low, the queue emptying) into entries. It polls every
// Every, so nothing is recorded per article.
type Watcher struct {
	o WatchOptions

	mu       sync.Mutex
	settings QuotaAlertSettings // read at the start of each check
	servers  map[string]serverMemo
	hadJobs  bool
}

// NewWatcher returns a Watcher.
func NewWatcher(o WatchOptions) *Watcher {
	if o.Every <= 0 {
		o.Every = 30 * time.Second
	}
	return &Watcher{o: o, servers: map[string]serverMemo{}}
}

// Run checks every interval until ctx is done.
func (w *Watcher) Run(ctx context.Context) error {
	w.Check(ctx)
	t := time.NewTicker(w.o.Every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
			w.Check(ctx)
		}
	}
}

// Check compares the current state with the last one and records the changes.
func (w *Watcher) Check(ctx context.Context) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.o.Quota != nil {
		w.settings = w.o.Quota.Settings(ctx)
	}
	if w.o.Servers != nil {
		seen := map[string]bool{}
		for _, s := range w.o.Servers() {
			seen[s.ID] = true
			w.server(ctx, s)
		}
		for id := range w.servers {
			if !seen[id] {
				delete(w.servers, id) // the server was removed
			}
		}
	}
	if w.o.ReplyChanges != nil {
		for _, c := range w.o.ReplyChanges() {
			name := c.Name
			if name == "" {
				name = c.ServerID
			}
			if c.Started {
				w.o.Service.Note(ctx, Event{Type: "server.errors", Source: SourceServer, Level: LevelWarn,
					Title: name + " is returning errors", Detail: fmt.Sprintf("%d errors in 5 minutes, most often: %s", c.Count, c.Top), TargetType: "server", TargetID: c.ServerID})
			} else {
				w.o.Service.Note(ctx, Event{Type: "server.errors_cleared", Source: SourceServer, Level: LevelSuccess,
					Title: name + " stopped returning errors", TargetType: "server", TargetID: c.ServerID})
			}
		}
	}
	w.o.Service.ObserveQueue(ctx)
	if w.o.QueueTotal != nil {
		if n, err := w.o.QueueTotal(ctx); err == nil {
			if w.hadJobs && n == 0 {
				w.o.Service.Note(ctx, Event{Type: "queue.finished", Source: SourceQueue, Level: LevelSuccess, Title: "Queue finished", Detail: "No jobs are left in the queue."})
			}
			w.hadJobs = n > 0
		}
	}
}

func (w *Watcher) server(ctx context.Context, s ServerState) {
	m := w.servers[s.ID]
	if s.Down && !m.down {
		d := fmt.Sprintf("%d consecutive failures", s.Failures)
		if s.LastError != "" {
			d = s.LastError + ", " + d
		}
		if !s.NextRetry.IsZero() {
			d += ". Next retry " + s.NextRetry.Local().Format("15:04")
		}
		w.o.Service.Note(ctx, Event{Type: "server.down", Source: SourceServer, Level: LevelError, Title: s.Name + " marked down", Detail: d, TargetType: "server", TargetID: s.ID})
	}
	if !s.Down && m.down {
		w.o.Service.Note(ctx, Event{Type: "server.up", Source: SourceServer, Level: LevelSuccess, Title: s.Name + " is back up", Detail: "Articles are fetched from it again.", TargetType: "server", TargetID: s.ID})
	}
	m.down = s.Down
	w.quota(ctx, s, &m)
	w.servers[s.ID] = m
}

// quota announces the highest threshold of the settings that the server's
// usage has reached in this period and that was not announced yet; the lower
// ones are marked as announced with it. What was announced is stored, so a
// restart does not announce it again.
func (w *Watcher) quota(ctx context.Context, s ServerState, m *serverMemo) {
	q := w.o.Quota
	if q == nil || s.QuotaBytes <= 0 {
		return
	}
	if m.quotaPeriod != s.QuotaPeriod || m.quotaFired == nil {
		fired, err := q.fired(ctx, s.ID, s.QuotaPeriod)
		if err != nil {
			w.log().Warn("activity: read the quota alerts", "server", s.ID, "err", err)
			return
		}
		m.quotaPeriod, m.quotaFired = s.QuotaPeriod, fired
	}
	if !w.settings.Enabled {
		return
	}
	var reached []int
	for _, t := range w.settings.Thresholds {
		if !m.quotaFired[t] && s.QuotaUsed*100 >= int64(t)*s.QuotaBytes {
			reached = append(reached, t)
		}
	}
	if len(reached) == 0 {
		return
	}
	top := reached[len(reached)-1] // the thresholds are sorted
	if err := q.mark(ctx, s.ID, s.QuotaPeriod, reached, time.Now()); err != nil {
		w.log().Warn("activity: store the quota alerts", "server", s.ID, "err", err)
		return
	}
	for _, t := range reached {
		m.quotaFired[t] = true
	}
	lvl := LevelWarn
	if top >= 100 {
		lvl = LevelError
	}
	w.o.Service.Note(ctx, Event{Type: "quota.low", Source: SourceServer, Level: lvl, Title: s.Name + " quota at " + fmt.Sprint(top) + "%",
		Detail: FormatBytes(s.QuotaUsed) + " of " + FormatBytes(s.QuotaBytes) + " used this period.", TargetType: "server", TargetID: s.ID})
}

func (w *Watcher) log() *slog.Logger {
	if w.o.Logger != nil {
		return w.o.Logger
	}
	return slog.Default()
}
