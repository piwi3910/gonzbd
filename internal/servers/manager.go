package servers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/replies"
	"github.com/piwi3910/gonzbd/internal/store"
	"github.com/piwi3910/gonzbd/internal/tuning"
)

// ManagerOptions configures a Manager.
type ManagerOptions struct {
	// NewFetcher builds the fetcher for a server: the fetcher, how many
	// concurrent requests it can serve (connections x pipeline depth) and
	// something to close when the server is removed or changed. Production
	// wires an nntp.Pool; tests pass fakes. The closer may be nil.
	NewFetcher func(s Server) (f dl.Fetcher, slots int, closer io.Closer)
	// SyncAccount, when set, is told the connection allowance of every shared
	// account whenever servers are reloaded, so pools already sharing an
	// account see an allowance changed through the API. Optional.
	SyncAccount func(accountID string, maxConns int)
	// FlushInterval is how often statistics and usage are persisted
	// (default 10s).
	FlushInterval time.Duration
	// Now is the clock (default time.Now); quota periods use its location.
	Now    func() time.Time
	Logger *slog.Logger
	// OnTest, when set, is told the result of every connection test made
	// through the API (the setup wizard records that one succeeded).
	OnTest func(s Server, r TestResult)
	// NewsProxy, when set, returns the global SOCKS5 proxy for news server
	// connections ("" = none). A server's own proxy wins over it.
	NewsProxy func() string
}

// effectiveProxy is the proxy a server's connections use: its own, else the
// global one.
func (m *Manager) effectiveProxy(s Server) string {
	if s.Proxy != "" {
		return s.Proxy
	}
	if m.o.NewsProxy != nil {
		return m.o.NewsProxy()
	}
	return ""
}

// activeConner is implemented by fetchers that know their open connections.
type activeConner interface{ ActiveConns() int }

// poolStatser is implemented by fetchers that report their pool state, which
// carries a provider connection cap learned from refused connections.
type poolStatser interface{ Stats() nntp.PoolStats }

// limiter is implemented by fetchers whose connection count can be limited
// below their ceiling (nntp.Pool).
type limiter interface{ SetLimit(n int) }

// Stats is a snapshot of one server's counters.
type Stats struct {
	ServerID       string    `json:"server_id"`
	Bytes          int64     `json:"bytes"`
	ArticlesOK     int64     `json:"articles_ok"`
	ArticlesMiss   int64     `json:"articles_missing"`
	ArticlesFailed int64     `json:"articles_failed"`
	ActiveConns    int       `json:"active_connections"`
	Throughput     float64   `json:"throughput_bytes_per_sec"`
	QuotaUsed      int64     `json:"quota_used"`
	QuotaBytes     int64     `json:"quota_bytes"`
	NextReset      time.Time `json:"next_reset"`
	// LatencyP95Ms is the 95th percentile of the time from sending a BODY
	// command to having its reply, over the life of the connection pool, as
	// the upper bound of its histogram bucket; 0 until a request was timed.
	LatencyP95Ms float64 `json:"latency_p95_ms"`
	// BytesToday is what the server delivered since local midnight.
	BytesToday int64 `json:"bytes_today"`
	// MissingRate is the share of answered article requests the server
	// reported missing (missing / (ok + missing)), 0 when it answered none.
	MissingRate float64 `json:"missing_rate"`
	// RecoveredArticles counts articles another server reported missing that
	// this one delivered.
	RecoveredArticles int64 `json:"recovered_articles"`
	// Down is set while the engine routes articles around the server after
	// consecutive connection failures (GONZBD-113); nil when it is up.
	Down *DownState `json:"down,omitempty"`
	// Replies are the replies the server gave that were not a success, the
	// most frequent of the last hour first: takedowns (451) and "not found"
	// (430) apart from real errors (see package replies). Since start.
	Replies []replies.Reply `json:"replies"`
	// Erroring is set while the server gives many error replies (not
	// takedowns or "not found"); ErrorsHour counts them over the last hour.
	Erroring   bool  `json:"erroring"`
	ErrorsHour int64 `json:"errors_hour"`
	// EndpointMode and Endpoints say which endpoint served what; both are
	// absent for a server with a single address (GONZBD-247).
	// Pipeline is the server's pipelining (for several endpoints, the lowest
	// effective depth); per endpoint see Endpoints.
	Pipeline     *PipelineStatus `json:"pipeline,omitempty"`
	EndpointMode string          `json:"endpoint_mode,omitempty"`
	Endpoints    []EndpointStats `json:"endpoints,omitempty"`
}

// Health is what the engine knows about one server's recent connection
// failures.
type Health struct {
	Down      bool
	Failures  int
	Since     time.Time
	NextRetry time.Time
	LastError string // already redacted
	// Skipped is set while an optional server is in its back-off.
	Skipped bool
}

// DownState is the API form of a server that is down.
type DownState struct {
	Since               time.Time `json:"since"`
	NextRetry           time.Time `json:"next_retry"`
	LastError           string    `json:"last_error"`
	ConsecutiveFailures int       `json:"consecutive_failures"`
	// Skipped is set while an optional server is in its back-off: nothing is
	// asked of it until NextRetry (GONZBD-179).
	Skipped bool `json:"skipped"`
}

// SetHealthSource attaches the engine's per-server health, looked up by
// server id. Call it before serving requests.
func (m *Manager) SetHealthSource(f func(id string) (Health, bool)) { m.health = f }

const throughputWindow = 5 * time.Second

// entry is the live state of one server.
type entry struct {
	srv     Server
	fetcher dl.Fetcher
	slots   int
	depth   int // pipeline depth: requests per connection
	closer  io.Closer
	tuned   atomic.Int32 // connections the tuner allows; 0 = no tuning, use the ceiling

	bytes, ok, missing, failed atomic.Int64
	recovered                  atomic.Int64 // delivered after another server said missing
	today                      atomic.Int64 // bytes delivered on the local day dayKey
	dayEnd                     atomic.Int64 // UnixNano of the next local midnight; Record rolls the day past it
	usage                      atomic.Int64 // bytes in the current quota period

	mu         sync.Mutex // guards the fields below
	periodFrom time.Time  // start of the period usage belongs to
	dayKey     string     // local date today counts
	prevBytes  int64      // throughput sample
	prevAt     time.Time
	rate       float64
}

// roll moves usage into a new period if now has passed the boundary, and
// returns the period start and next reset.
func (e *entry) roll(now time.Time) (start, next time.Time) {
	start, next = periodBounds(e.srv.QuotaPeriod, e.srv.QuotaResetDay, now)
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.periodFrom.Equal(start) {
		e.periodFrom = start
		e.usage.Store(0)
	}
	if day := dayOf(now); e.dayKey != day {
		e.dayKey = day
		e.today.Store(0)
	}
	e.dayEnd.Store(time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location()).UnixNano())
	return start, next
}

// dayOf is the local date t falls on.
func dayOf(t time.Time) string { return t.Format("2006-01-02") }

// Manager owns the live servers: fetchers, statistics and quota state.
type Manager struct {
	repo *Repo
	st   *store.Store
	o    ManagerOptions

	mu       sync.RWMutex
	entries  map[string]*entry
	health   func(id string) (Health, bool)
	onReload func()        // SetOnReload
	tuner    *tuning.Tuner // adaptive connection tuning; nil = connections at the ceiling
	etuner   *tuning.EndpointTuner
	replies  *replies.Tracker

	hourMu  sync.RWMutex
	hourAdj map[string]tuning.HourAdjust // servers the hours tuner lowers or holds now

	flushes atomic.Int64 // number of database flushes, for tests
	fmu     sync.Mutex   // serialises flush and ResetCounters
}

var (
	_ dl.ServerSource = (*Manager)(nil)
	_ dl.UsageSink    = (*Manager)(nil)
	_ dl.RecoverySink = (*Manager)(nil)
	_ dl.ReplySink    = (*Manager)(nil)
)

// NewManager returns a manager reading servers from repo.
func NewManager(repo *Repo, o ManagerOptions) *Manager {
	if o.FlushInterval <= 0 {
		o.FlushInterval = 10 * time.Second
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Logger == nil {
		o.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return &Manager{repo: repo, st: repo.st, o: o, entries: map[string]*entry{}, replies: replies.New(o.Logger)}
}

// Replies is the summary of the replies the servers gave that were not a
// success (see package replies).
func (m *Manager) Replies() *replies.Tracker { return m.replies }

// Reply records what a server answered for an article (dl.ReplySink). The
// endpoint that gave the reply is read from err.
func (m *Manager) Reply(serverID, jobID string, err error) { m.replies.Record(serverID, jobID, err) }

// JobReplies returns, per server id, the replies seen while working for a job.
func (m *Manager) JobReplies(jobID string) map[string][]replies.Reply { return m.replies.Job(jobID) }

// Start loads servers and their persisted counters, builds fetchers and runs
// the flush loop until ctx is done, flushing once more on exit.
func (m *Manager) Start(ctx context.Context) error {
	if m.o.NewFetcher == nil {
		return errors.New("servers: ManagerOptions.NewFetcher is required")
	}
	if err := m.Reload(ctx); err != nil {
		return err
	}
	t := time.NewTicker(m.o.FlushInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			// The context is done, but the final flush must still run.
			if err := m.flush(context.WithoutCancel(ctx)); err != nil {
				m.o.Logger.Error("servers: final flush failed", "err", err)
			}
			m.closeAll()
			return nil
		case <-t.C:
			if err := m.flush(ctx); err != nil {
				m.o.Logger.Error("servers: flush failed", "err", err)
			}
		}
	}
}

func (m *Manager) closeAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, e := range m.entries {
		if e.closer != nil {
			_ = e.closer.Close()
		}
		delete(m.entries, id)
	}
}

// Reload syncs the live servers with the database: new servers get fetchers
// and persisted counters, changed ones get a new fetcher only when their
// connection settings changed, removed ones are closed.
func (m *Manager) Reload(ctx context.Context) error {
	list, err := m.repo.List(ctx)
	if err != nil {
		return err
	}
	now := m.o.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	defer m.notifyReload()
	seen := make(map[string]bool, len(list))
	for _, s := range list {
		s.EffectiveProxy = m.effectiveProxy(s)
		seen[s.ID] = true
		if m.o.SyncAccount != nil && s.AccountID != "" && s.AccountMaxConns > 0 {
			m.o.SyncAccount(s.AccountID, s.AccountMaxConns)
		}
		old := m.entries[s.ID]
		if old != nil && old.srv.fetcherKey() == s.fetcherKey() {
			old.srv = s
			applyEndpointSettings(old)
			continue
		}
		if m.o.NewFetcher == nil {
			return errors.New("servers: ManagerOptions.NewFetcher is required")
		}
		f, slots, closer := m.o.NewFetcher(s)
		e := &entry{srv: s, fetcher: f, slots: slots, depth: max(1, slots/max(1, s.MaxConns)), closer: closer, prevAt: now}
		m.initTuning(e)
		applyEndpointSettings(e)
		if old != nil {
			carryEndpointCounters(old, e)
			e.bytes.Store(old.bytes.Load())
			e.ok.Store(old.ok.Load())
			e.missing.Store(old.missing.Load())
			e.failed.Store(old.failed.Load())
			e.recovered.Store(old.recovered.Load())
			old.mu.Lock()
			e.periodFrom = old.periodFrom
			e.dayKey = old.dayKey
			old.mu.Unlock()
			e.today.Store(old.today.Load())
			e.usage.Store(old.usage.Load())
			if old.closer != nil {
				_ = old.closer.Close()
			}
		} else if err := m.load(ctx, e, now); err != nil {
			if closer != nil {
				_ = closer.Close()
			}
			return err
		}
		m.entries[s.ID] = e
	}
	for id, e := range m.entries {
		if !seen[id] {
			if e.closer != nil {
				_ = e.closer.Close()
			}
			delete(m.entries, id)
		}
	}
	return nil
}

// load restores persisted counters and the current period's usage.
func (m *Manager) load(ctx context.Context, e *entry, now time.Time) error {
	db := m.st.Read()
	var b, ok, miss, fail, rec int64
	err := db.QueryRowContext(ctx, `SELECT bytes, ok, missing, failed, recovered FROM server_stats WHERE server_id = ?`, e.srv.ID).
		Scan(&b, &ok, &miss, &fail, &rec)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("servers: load stats: %w", err)
	}
	e.bytes.Store(b)
	e.ok.Store(ok)
	e.missing.Store(miss)
	e.failed.Store(fail)
	e.recovered.Store(rec)
	e.dayKey = dayOf(now)
	var today int64
	err = db.QueryRowContext(ctx, `SELECT bytes FROM server_daily WHERE server_id = ? AND day = ?`, e.srv.ID, e.dayKey).Scan(&today)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("servers: load daily bytes: %w", err)
	}
	e.today.Store(today)
	start, _ := periodBounds(e.srv.QuotaPeriod, e.srv.QuotaResetDay, now)
	var used int64
	err = db.QueryRowContext(ctx, `SELECT bytes FROM server_usage WHERE server_id = ? AND period_start = ?`,
		e.srv.ID, periodKey(start)).Scan(&used)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("servers: load usage: %w", err)
	}
	e.periodFrom = start
	e.usage.Store(used)
	return m.restoreEndpointCounters(ctx, e)
}

func periodKey(start time.Time) string {
	if start.IsZero() {
		return ""
	}
	return start.Format(time.RFC3339)
}

// flush persists all counters and usage in one transaction, skipping the
// transaction when nothing is new since the last flush. The commit does not
// wait for the log to reach the disk (store.TxLazy): the next ordinary commit
// makes it durable, and a power failure before that loses a few seconds of
// counts.
func (m *Manager) flush(ctx context.Context) error {
	m.fmu.Lock()
	defer m.fmu.Unlock()
	type row struct {
		id                         string
		bytes, ok, missing, failed int64
		recovered                  int64
		period                     string
		usage                      int64
		day                        string
		today                      int64
	}
	now := m.o.Now()
	m.mu.RLock()
	rows := make([]row, 0, len(m.entries))
	for _, e := range m.entries {
		start, _ := e.roll(now)
		rows = append(rows, row{id: e.srv.ID, bytes: e.bytes.Load(), ok: e.ok.Load(), missing: e.missing.Load(), failed: e.failed.Load(),
			recovered: e.recovered.Load(), period: periodKey(start), usage: e.usage.Load(), day: dayOf(now), today: e.today.Load()})
	}
	epRows := m.endpointRows()
	m.mu.RUnlock()
	if len(rows) == 0 {
		return nil
	}
	err := m.st.TxLazy(ctx, func(tx *sql.Tx) error {
		if err := writeEndpointRows(ctx, tx, epRows); err != nil {
			return err
		}
		for _, r := range rows {
			// Servers deleted since the snapshot are skipped by the foreign key
			// check, so insert only while the server row exists.
			if _, err := tx.ExecContext(ctx, `INSERT INTO server_stats (server_id, bytes, ok, missing, failed, recovered)
				SELECT ?,?,?,?,?,? WHERE EXISTS (SELECT 1 FROM servers WHERE id = ?)
				ON CONFLICT(server_id) DO UPDATE SET bytes=excluded.bytes, ok=excluded.ok, missing=excluded.missing, failed=excluded.failed, recovered=excluded.recovered`,
				r.id, r.bytes, r.ok, r.missing, r.failed, r.recovered, r.id); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO server_daily (server_id, day, bytes)
				SELECT ?,?,? WHERE EXISTS (SELECT 1 FROM servers WHERE id = ?)
				ON CONFLICT(server_id, day) DO UPDATE SET bytes=excluded.bytes`,
				r.id, r.day, r.today, r.id); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO server_usage (server_id, period_start, bytes)
				SELECT ?,?,? WHERE EXISTS (SELECT 1 FROM servers WHERE id = ?)
				ON CONFLICT(server_id, period_start) DO UPDATE SET bytes=excluded.bytes`,
				r.id, r.period, r.usage, r.id); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("servers: flush: %w", err)
	}
	m.flushes.Add(1)
	return nil
}

// Record adds one article result to the in-memory counters. It does no I/O.
func (m *Manager) Record(serverID string, bytes int64, o dl.Outcome) {
	m.mu.RLock()
	e := m.entries[serverID]
	m.mu.RUnlock()
	if e == nil {
		return
	}
	switch o {
	case dl.OK:
		e.ok.Add(1)
	case dl.Missing:
		e.missing.Add(1)
	default:
		e.failed.Add(1)
	}
	if bytes > 0 {
		if now := m.o.Now(); now.UnixNano() >= e.dayEnd.Load() {
			e.roll(now) // a new local day: today starts from zero before this article counts
		}
		e.bytes.Add(bytes)
		e.usage.Add(bytes)
		e.today.Add(bytes)
	}
}

// Recovered counts an article this server delivered after another server
// reported it missing (dl.RecoverySink). Like Record it does no I/O.
func (m *Manager) Recovered(serverID string) {
	m.mu.RLock()
	e := m.entries[serverID]
	m.mu.RUnlock()
	if e != nil {
		e.recovered.Add(1)
	}
}

// Eligible returns the enabled servers that are under quota, ordered by
// priority and then primaries before fallbacks. Servers sharing an Account
// have their slots scaled so together they stay within AccountMaxConns.
func (m *Manager) Eligible() []dl.Server {
	now := m.o.Now()
	m.mu.RLock()
	defer m.mu.RUnlock()
	var es []*entry
	for _, e := range m.entries {
		if !e.srv.Enabled {
			continue
		}
		e.roll(now)
		if q := e.srv.QuotaBytes; q > 0 && e.usage.Load() >= q {
			continue
		}
		es = append(es, e)
	}
	adj := m.hourAdjustments()
	prio := func(e *entry) int {
		if a := adj[e.srv.ID]; a.Lower || a.Hold {
			return e.srv.Priority + hourLowerShift
		}
		return e.srv.Priority
	}
	sort.Slice(es, func(i, j int) bool {
		a, b := es[i].srv, es[j].srv
		if pa, pb := prio(es[i]), prio(es[j]); pa != pb {
			return pa < pb
		}
		if (a.Role == RoleFallback) != (b.Role == RoleFallback) {
			return a.Role != RoleFallback
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.ID < b.ID
	})
	total := map[string]int{}
	for _, e := range es {
		if e.srv.AccountID != "" {
			total[e.srv.AccountID] += e.slots
		}
	}
	out := make([]dl.Server, 0, len(es))
	for _, e := range es {
		slots := e.slots
		if a := e.srv.AccountID; a != "" && e.srv.AccountMaxConns > 0 && total[a] > e.srv.AccountMaxConns {
			slots = max(1, slots*e.srv.AccountMaxConns/total[a])
		}
		if n := int(e.tuned.Load()); n > 0 {
			slots = max(1, min(slots, n*e.depth)) // the tuner decides actual usage
		}
		out = append(out, dl.Server{
			ID: e.srv.ID, Name: e.srv.Name, Priority: prio(e),
			Fallback: e.srv.Role == RoleFallback, Slots: slots, RetentionDays: e.srv.RetentionDays, SkipPastRetention: e.srv.SkipPastRetention,
			Required: e.srv.Required, Optional: e.srv.Optional, Group: e.srv.group(), Held: adj[e.srv.ID].Hold, Fetcher: e.fetcher,
		})
	}
	return releaseLastHolds(out)
}

// Stats returns the counters of one server.
func (m *Manager) Stats(serverID string) (Stats, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	e := m.entries[serverID]
	if e == nil {
		return Stats{}, false
	}
	now := m.o.Now()
	_, next := e.roll(now)
	st := Stats{
		ServerID:       serverID,
		Bytes:          e.bytes.Load(),
		ArticlesOK:     e.ok.Load(),
		ArticlesMiss:   e.missing.Load(),
		ArticlesFailed: e.failed.Load(),
		QuotaUsed:      e.usage.Load(),
		QuotaBytes:     e.srv.QuotaBytes,
		NextReset:      next,

		BytesToday:        e.today.Load(),
		RecoveredArticles: e.recovered.Load(),
	}
	if answered := st.ArticlesOK + st.ArticlesMiss; answered > 0 {
		st.MissingRate = float64(st.ArticlesMiss) / float64(answered)
	}
	if ps, ok := e.fetcher.(poolStatser); ok {
		pst := ps.Stats()
		if l := pst.Latency; l.Count > 0 {
			st.LatencyP95Ms = l.Quantile(0.95) * 1000
		}
		st.Pipeline = pipelineStatus(pst.PipelineConfigured, pst.PipelineDepth, pst.PipelineReason, pst.PipelineSince)
	}
	if ac, ok := e.fetcher.(activeConner); ok {
		st.ActiveConns = ac.ActiveConns()
	}
	e.mu.Lock()
	if el := now.Sub(e.prevAt); el >= throughputWindow {
		e.rate = float64(st.Bytes-e.prevBytes) / el.Seconds()
		e.prevBytes, e.prevAt = st.Bytes, now
	}
	st.Throughput = e.rate
	e.mu.Unlock()
	st.Replies = m.replies.Server(serverID)
	st.Erroring, st.ErrorsHour = m.replies.Erroring(serverID)
	if eps := m.endpointStats(e, serverID); eps != nil {
		st.Endpoints, st.EndpointMode = eps, e.srv.Mode()
	}
	if m.health != nil {
		if h, ok := m.health(serverID); ok && h.Down {
			st.Down = &DownState{Since: h.Since, NextRetry: h.NextRetry, LastError: h.LastError, ConsecutiveFailures: h.Failures, Skipped: h.Skipped}
		}
	}
	return st, true
}

// Snapshot is the live telemetry of one configured server: its article
// counters and, when its fetcher is an nntp.Pool, the pool's connections,
// pipeline and latency figures.
type Snapshot struct {
	ID       string
	Name     string
	Priority int
	Fallback bool
	Enabled  bool

	Bytes          int64 // decoded bytes served, cumulative (restored from the database at start)
	ArticlesOK     int64
	ArticlesMiss   int64
	ArticlesFailed int64

	Cost *Cost // nil when the server has no price
	// QuotaBytes is the quota a block price buys (0 = none); MaxConns the
	// connections configured and AccountMaxConns the shared allowance of the
	// account behind them (0 = no account).
	QuotaBytes      int64
	MaxConns        int
	AccountMaxConns int
	AccountID       string // the provider account the server belongs to, "" = none

	Pool *nntp.PoolStats // nil when the fetcher exposes none

	// Endpoints is the telemetry of each endpoint of a server with several;
	// nil for a server with one address.
	Endpoints []EndpointSnapshot
}

// Snapshots returns the telemetry of every server, ordered by priority then
// name. It reads atomics and pool counters only; it is cheap enough for a
// scrape.
func (m *Manager) Snapshots() []Snapshot {
	m.mu.RLock()
	out := make([]Snapshot, 0, len(m.entries))
	for _, e := range m.entries {
		s := Snapshot{
			ID: e.srv.ID, Name: e.srv.Name, Priority: e.srv.Priority, Fallback: e.srv.Role == RoleFallback, Enabled: e.srv.Enabled,
			Bytes: e.bytes.Load(), ArticlesOK: e.ok.Load(), ArticlesMiss: e.missing.Load(), ArticlesFailed: e.failed.Load(),
			QuotaBytes: e.srv.QuotaBytes, MaxConns: e.srv.MaxConns, AccountMaxConns: e.srv.AccountMaxConns, AccountID: e.srv.AccountID,
		}
		if c := e.srv.Cost; c != nil {
			cc := *c
			s.Cost = &cc
		}
		if ps, ok := e.fetcher.(poolStatser); ok {
			st := ps.Stats()
			s.Pool = &st
		}
		s.Endpoints = endpointSnapshots(e.fetcher)
		out = append(out, s)
	}
	m.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool {
		if out[i].Priority != out[j].Priority {
			return out[i].Priority < out[j].Priority
		}
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].ID < out[j].ID
	})
	return out
}
