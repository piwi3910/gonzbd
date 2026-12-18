// Package tuning adapts the number of connections used per Usenet server.
//
// Configured connection counts are ceilings, not targets (see AGENTS.md); the
// Tuner decides how many connections a server actually uses. It follows the
// strategy recorded in docs/spikes/memory-tuning.md (proposed GONZBD-ADR-12):
//
//   - It samples at a fixed cadence and decides once per window (default 10 s)
//     from the useful goodput of each server (decoded bytes per second credited
//     to it), its article error rate and whether enough work was queued for
//     the whole window. Windows without enough queued work, while downloads are
//     paused, while a global bandwidth limit binds, or while the write queue
//     backs up are discarded: no decision is made from them.
//   - The package default is a conservative start (4 connections, 2 for a
//     fallback); gonzbd serve sets Config.Start above any ceiling, so a primary
//     starts at its ceiling and the tuner trims from there (a download lasts
//     seconds, and the ramp below spent them at 4 connections). A server that
//     starts below its ceiling and has no measured value persisted ramps like
//     TCP slow start:
//     it doubles while each step raises goodput roughly in proportion (at
//     least RampGain, 60 %, of the proportional expectation), judged over the
//     short RampWindow (3 s) so a job lasting seconds benefits. The first
//     step that gains less ends the ramp: it is kept when it still gains at
//     least the hysteresis (5 %) and undone otherwise. After the ramp it
//     probes by +10 % (minimum 1, maximum 4) over the normal window. A probe
//     that does not gain is undone and followed by a hold; after the hold the
//     tuner trims one step to see whether fewer connections keep the goodput,
//     so the count settles at the useful level instead of the first level
//     that saturates. Holds grow when probes keep failing. A window error
//     rate above 2 % backs off to 0.75x at once.
//   - A cold start that is latency-bound does not wait for the ramp. After
//     ColdWindow (1 s) the tuner compares, from the servers' reply timing,
//     the time connections spent waiting for a reply to start against the
//     time they spent receiving. When they wait for at least half of their
//     busy time, goodput grows with the connection count (Little's law), so
//     it jumps once to the count that would keep them all receiving, limited
//     by the ceiling and any shared account allowance. That jump is judged
//     like a ramp step over the next RampWindow: it is undone when it did not
//     raise goodput, and it ends the ramp when it gained less than
//     proportionally. A nearby server whose replies start at once never
//     qualifies and ramps exactly as above.
//   - Only one server changes its connection count per window, globally, so a
//     change in one provider is never confused with another's. Back-offs go
//     first, then servers take turns round-robin. A window is per server: a
//     server in its ramp is judged every RampWindow, every other server every
//     Window. Any change re-baselines all servers (the settle sample), so
//     while one server ramps, the others' windows restart with each of its
//     steps and they are tuned once the ramp ends.
//   - A fallback server is never raised while a primary serves work, with one
//     exception. While a primary recently answered "no such article" and the
//     fallback has more queued than its connections can take, those articles
//     can only come from it: after ColdWindow it jumps to the most allowed,
//     ahead of other ramp steps, and is judged like a ramp step (undone when
//     goodput did not rise). Primaries that have everything never trigger it.
//   - A manual override pins a server; the tuner leaves it alone.
//
// Every change is recorded with its reason, in memory and in the database,
// as an aggregated decision (never per article).
package tuning

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// Decision kinds.
const (
	KindStart    = "start"     // initial value
	KindRamp     = "ramp"      // slow start doubling
	KindLatency  = "latency"   // cold-start jump for a latency-bound server
	KindProbe    = "probe"     // one measured step up
	KindTrim     = "trim"      // one measured step down to save connections
	KindBack     = "step_back" // a probe that did not help was undone
	KindBackoff  = "backoff"   // errors above the threshold
	KindCeiling  = "ceiling"   // the ceiling fell below the tuned value
	KindOverride = "override"  // manual override set
	KindClear    = "override_cleared"
)

// ErrInvalid is returned for an override outside 1..ceiling.
var ErrInvalid = errors.New("tuning: invalid override")

// ErrUnknown is returned for a server the tuner does not know.
var ErrUnknown = errors.New("tuning: unknown server")

// Lowered is a decision that lowered a server's connections, with the
// server's name for display.
type Lowered struct {
	Decision
	Name string `json:"name"`
}

// Decision is one recorded change of a server's connection count.
type Decision struct {
	ServerID  string    `json:"server_id,omitempty"`
	At        time.Time `json:"at"`
	From      int       `json:"from"`
	To        int       `json:"to"`
	Kind      string    `json:"kind"`
	Reason    string    `json:"reason"`
	Goodput   float64   `json:"goodput_bytes_per_sec"`
	ErrorRate float64   `json:"error_rate"`
}

// ServerInfo describes one server the tuner may tune.
type ServerInfo struct {
	ID, Name   string
	Fallback   bool
	Ceiling    int // configured connections, lowered by a learned provider cap
	Depth      int // pipeline depth: requests per connection
	Account    string
	AccountMax int // connections shared by the entries of Account; 0 = none
}

// Counters are cumulative per-server totals.
type Counters struct {
	Bytes  int64 // decoded bytes credited to the server
	OK     int64
	Failed int64 // failed attempts; missing articles are not errors
	// Missing counts the "no such article" replies of the server. They are
	// not errors; on a primary they are the work that falls to a fallback.
	Missing int64

	// Reply timing, summed over Replies answered requests: Wait is the time a
	// connection had a request outstanding but nothing was arriving, Xfer the
	// time the reply body was arriving. Zero when the server cannot tell.
	Replies    int64
	Wait, Xfer time.Duration
}

// Source is what the tuner reads and drives, implemented by servers.Manager.
type Source interface {
	// Servers lists the enabled, eligible servers.
	Servers() []ServerInfo
	Counters(id string) (Counters, bool)
	// Apply sets the effective connection limit of a server.
	Apply(id string, limit int)
}

// Pressure is the demand and resource picture the tuner samples.
type Pressure struct {
	Paused         bool
	Queued         map[string]int // segments waiting per server
	BandwidthLimit int64          // global limit, bytes per second; 0 = none
	MemoryBudget   int64
	WriteBacklog   int64

	// Cumulative totals the tuner differences over a window to tell a window
	// the server limited from one something else limited. All three are zero
	// when the source cannot tell, which never invalidates a window.
	//
	// StallNanos is the time download writers spent held back by the disk
	// (the dirty-data throttle), summed over writers. LimitWaitNanos is the
	// time they waited for a speed limit (global, category, schedule or job)
	// to release bytes. RunEvents counts job starts and ends.
	StallNanos     int64
	LimitWaitNanos int64
	RunEvents      int64
}

// Persisted is the saved state of one server.
type Persisted struct {
	Override  int // 0 = none
	Tuned     int
	Decisions []Decision // oldest first
}

// Store persists overrides, tuned values and decisions.
type Store interface {
	Load(ctx context.Context) (map[string]Persisted, error)
	SaveState(ctx context.Context, id string, override, tuned int) error
	SaveDecision(ctx context.Context, d Decision) error
}

// Resetter is what a Store may also implement to forget what was tuned: the
// decisions and tuned values, not the manual overrides (*Repo does).
type Resetter interface {
	ResetLearning(ctx context.Context) error
}

// Config holds the policy parameters. Zero values select the defaults.
type Config struct {
	Window        time.Duration // decision window (default 10 s)
	RampWindow    time.Duration // window of a server in its cold-start ramp (default 3 s, at most Window)
	ColdWindow    time.Duration // first look at a cold start for latency-bound servers (default 1 s, at most RampWindow)
	RampGain      float64       // share of the proportional goodput gain a ramp step must deliver (default 0.6)
	Samples       int           // samples per window (default 5); the first after a change settles
	Start         int           // initial connections (default 4)
	FallbackStart int           // initial connections of a fallback (default 2)
	Floor         int           // fewest connections of an enabled server (default 2)
	StepPct       float64       // probe step as a share of connections (default 0.10)
	StepMin       int           // default 1
	StepMax       int           // default 4
	Hysteresis    float64       // goodput change that counts (default 0.05)
	Hold          int           // valid windows to hold after a rejected probe (default 6)
	HoldDoublings int           // how often repeated failures double the hold (default 3)
	ErrRate       float64       // error rate that triggers a back-off (default 0.02)
	MinAttempts   int64         // fewest articles in a window to judge errors (default 20)
	Decrease      float64       // back-off factor (default 0.75)
	RelearnDrop   float64       // held goodput drop that restarts probing (default 0.20)
	MaxSlots      int           // total connections x depth allowed (0 = unlimited)
	History       int           // decisions kept per server (default 50)

	// OnLowered, when set, is called after a sample for every decision that
	// slowed a server down because of its errors (KindBackoff), so the UI can
	// tell the user and offer Undo (GONZBD-159). A window makes at most one
	// change, so this is at most one call per window, never per article.
	// It must not block.
	OnLowered func(Lowered)

	// ReplyHint, when set, names what a server has been answering ("502 too
	// many connections") so a back-off says which reply caused it; "" adds
	// nothing.
	ReplyHint func(serverID string) string

	Now    func() time.Time
	Logger *slog.Logger
}

func (c *Config) defaults() {
	set := func(p *int, v int) {
		if *p == 0 {
			*p = v
		}
	}
	setF := func(p *float64, v float64) {
		if *p == 0 {
			*p = v
		}
	}
	if c.Window <= 0 {
		c.Window = 10 * time.Second
	}
	if c.RampWindow <= 0 {
		c.RampWindow = 3 * time.Second
	}
	c.RampWindow = min(c.RampWindow, c.Window)
	if c.ColdWindow <= 0 {
		c.ColdWindow = time.Second
	}
	c.ColdWindow = min(c.ColdWindow, c.RampWindow)
	setF(&c.RampGain, 0.6)
	set(&c.Samples, 5)
	set(&c.Start, 4)
	set(&c.FallbackStart, 2)
	set(&c.Floor, 2)
	setF(&c.StepPct, 0.10)
	set(&c.StepMin, 1)
	set(&c.StepMax, 4)
	setF(&c.Hysteresis, 0.05)
	set(&c.Hold, 6)
	set(&c.HoldDoublings, 3)
	setF(&c.ErrRate, 0.02)
	if c.MinAttempts == 0 {
		c.MinAttempts = 20
	}
	setF(&c.Decrease, 0.75)
	setF(&c.RelearnDrop, 0.20)
	set(&c.History, 50)
	if c.Now == nil {
		c.Now = time.Now
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
}

// srv is the tuner's state for one server.
type srv struct {
	info     ServerInfo
	present  bool
	limit    int
	override int
	undoPin  bool // the override was set by Undo and ends when the server is edited

	// Window measurement.
	base    Counters
	baseAt  time.Time
	winOK   bool // enough work queued at every sample of the window
	hasBase bool
	basePr  Pressure // the cumulative pressure totals when the window began

	// Policy.
	pending  bool    // a probe awaits evaluation
	from     int     // connections before the pending probe
	ref      float64 // goodput the pending probe is compared with
	dir      int     // +1 probing up, -1 trimming
	slow     bool    // cold-start ramp
	cold     bool    // no ramp step yet: a latency-bound server may jump after ColdWindow
	paused   bool    // downloads were paused during the window
	note     string  // how the ramp ended, for the next decision's reason
	rampMsg  string  // the measured gain of the last ramp step
	trimKept bool    // the last trim was kept; the next one compares with ref
	holdLeft int
	fails    int
	errCap   int // ceiling after an error back-off, while holding
	heldRef  float64
	lastG    float64
	state    string

	decisions []Decision
	changes   int64
}

// Tuner decides connection counts. Create it with New.
type Tuner struct {
	cfg   Config
	src   Source
	press func() Pressure
	store Store

	sampleMu sync.Mutex // serialises Sample

	maxSlots atomic.Int64 // total connections x depth allowed; set by SetMaxSlots

	mu       sync.Mutex
	servers  map[string]*srv
	winStart time.Time
	rebase   bool   // the next sample re-baselines (settle after a change)
	rr       string // last server changed, for round-robin

	missTotal int64     // "no such article" replies of all primaries at the last sample
	missAt    time.Time // when that total last grew
	windows   int64
	outDecs   []Decision // recorded outside a sample, persisted by the next one
	outState  []stateRow
}

// New returns a Tuner. press and store may be nil.
func New(src Source, press func() Pressure, store Store, cfg Config) *Tuner {
	cfg.defaults()
	t := &Tuner{cfg: cfg, src: src, press: press, store: store, servers: map[string]*srv{}}
	t.maxSlots.Store(int64(cfg.MaxSlots))
	return t
}

// SetMaxSlots changes the most connections x depth the tuner may use in total,
// 0 = unlimited. The automatic memory budget moves it as the budget moves
// (GONZBD-259); it is safe to call at any time.
func (t *Tuner) SetMaxSlots(n int) { t.maxSlots.Store(int64(max(n, 0))) }

func (t *Tuner) slotCap() int { return int(t.maxSlots.Load()) }

// Load restores overrides, tuned values and decisions. Call before the first
// Initial or Sample.
func (t *Tuner) Load(ctx context.Context) error {
	if t.store == nil {
		return nil
	}
	m, err := t.store.Load(ctx)
	if err != nil {
		return err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	for id, p := range m {
		t.servers[id] = &srv{override: p.Override, limit: p.Tuned, decisions: trim(p.Decisions, t.cfg.History), dir: 1, slow: !measured(p.Decisions)}
	}
	return nil
}

// measured reports whether the decisions include a measured outcome, so a
// restart continues from the tuned value instead of ramping again.
func measured(ds []Decision) bool {
	for _, d := range ds {
		switch d.Kind {
		case KindProbe, KindTrim, KindBack, KindBackoff, KindCeiling:
			return true
		}
	}
	return false
}

// peekable reports whether s is at a cold start, where a latency-bound server
// may be judged after the shorter ColdWindow.
func (t *Tuner) peekable(s *srv) bool {
	return s.cold && s.slow && s.override == 0 && !s.pending && s.limit > 0
}

// minReplies is how many replies a latency judgement needs.
func (t *Tuner) minReplies(s *srv) int64 { return int64(max(8, s.limit)) }

// latencyTarget returns the connection count a latency-bound cold start should
// jump to, or 0 when it is not latency-bound (or has too little to judge).
// rep replies took wait waiting for the first byte and xfer receiving. A
// connection that waits for at least half of its busy time delivers goodput
// that grows with the connection count, so the count that would keep every
// connection receiving is limit x (wait+xfer)/xfer, clamped to what the
// ceiling, the account allowance and the slot budget allow.
func (t *Tuner) latencyTarget(s *srv, rep int64, wait, xfer time.Duration, ceil int, order []*srv) int {
	if rep < t.minReplies(s) || wait <= 0 || xfer < 0 || wait < xfer {
		return 0
	}
	to := ceil
	if xfer > 0 {
		to = min(to, int(math.Ceil(float64(s.limit)*float64(wait+xfer)/float64(xfer))))
	}
	if maxSlots := t.slotCap(); maxSlots > 0 {
		to = min(to, s.limit+(maxSlots-t.totalSlots(order))/max(1, s.info.Depth))
	}
	if to <= s.limit {
		return 0
	}
	return to
}

// latencyJump is latencyTarget over the counters since s's window began, for
// a cold start that has run ColdWindow with enough work queued.
func (t *Tuner) latencyJump(s *srv, now time.Time, cs map[string]Counters, order []*srv) int {
	if !t.peekable(s) || !s.winOK || now.Sub(s.baseAt) < t.cfg.ColdWindow {
		return 0
	}
	c := cs[s.info.ID]
	return t.latencyTarget(s, c.Replies-s.base.Replies, c.Wait-s.base.Wait, c.Xfer-s.base.Xfer, t.ceilingFor(s, order), order)
}

// carrying reports whether a primary answered "no such article" within the
// last ramp window, so a fallback's queue is demand it must serve.
func (t *Tuner) carrying(now time.Time) bool {
	return !t.missAt.IsZero() && now.Sub(t.missAt) <= t.cfg.RampWindow
}

// missJump reports whether the fallback s is backlogged with articles the
// primaries lack and has room to grow, and has had ColdWindow to show it.
func (t *Tuner) missJump(s *srv, now time.Time, order []*srv) bool {
	return s.info.Fallback && s.winOK && s.override == 0 && !s.pending && !s.paused &&
		t.carrying(now) && now.Sub(s.baseAt) >= t.cfg.ColdWindow && s.limit < t.ceilingFor(s, order)
}

func latencyReason(s *srv, to, ceil int, rep int64, wait, xfer time.Duration, g float64) string {
	share := 100 * float64(wait) / float64(wait+xfer)
	why := "enough for every connection to keep receiving"
	if to >= ceil {
		why = "the most allowed"
	}
	return fmt.Sprintf("latency start: connections waited %.0f%% of their busy time for replies (%s waiting and %s receiving per article, over %d articles), so goodput %s grows with connections; %d to %d connections, %s",
		share, dur(wait, rep), dur(xfer, rep), rep, rate(g), s.limit, to, why)
}

// dur formats the mean of total over n.
func dur(total time.Duration, n int64) string {
	if n <= 0 {
		return "0 ms"
	}
	return fmt.Sprintf("%.0f ms", float64(total)/float64(n)/float64(time.Millisecond))
}

// windowFor is the length of the window that judges s.
func (t *Tuner) windowFor(s *srv) time.Duration {
	if s.slow && s.override == 0 {
		return t.cfg.RampWindow
	}
	return t.cfg.Window
}

func trim(d []Decision, n int) []Decision {
	if len(d) > n {
		d = d[len(d)-n:]
	}
	return d
}

func (t *Tuner) startFor(info ServerInfo) int {
	n := t.cfg.Start
	if info.Fallback {
		n = t.cfg.FallbackStart
	}
	return max(1, min(n, info.Ceiling))
}

// stateLocked returns the state of info's server, creating it at the start
// value. changed is true when the caller must Apply the limit.
func (t *Tuner) stateLocked(info ServerInfo, now time.Time) (s *srv, changed bool) {
	s = t.servers[info.ID]
	if s == nil {
		s = &srv{dir: 1, slow: true}
		t.servers[info.ID] = s
	}
	s.info, s.present = info, true
	switch {
	case s.override > 0:
		if want := min(s.override, info.Ceiling); want != s.limit {
			s.limit, changed = want, true
		}
	case s.limit <= 0:
		s.limit, changed = t.startFor(info), true
		s.slow = s.limit < info.Ceiling // nothing to ramp at the ceiling
		s.cold = s.slow
		if len(s.decisions) == 0 {
			t.outDecs = append(t.outDecs, t.record(s, now, 0, s.limit, KindStart,
				fmt.Sprintf("start at %d connections (ceiling %d)", s.limit, info.Ceiling), 0, 0))
		}
		t.outState = append(t.outState, stateRow{info.ID, 0, s.limit})
	}
	return s, changed
}

// Initial returns the connection limit a server starts with: its override,
// the value tuned before a restart (never above the ceiling), or the
// conservative start. The manager calls it when it builds a fetcher.
func (t *Tuner) Initial(info ServerInfo) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	s, _ := t.stateLocked(info, t.cfg.Now())
	return max(1, min(s.limit, info.Ceiling))
}

// Run samples until ctx ends. It samples Window/Samples apart, and
// RampWindow/Samples apart while a server is in its cold-start ramp.
func (t *Tuner) Run(ctx context.Context) error {
	every := func() time.Duration {
		if t.cold() {
			return t.cfg.ColdWindow / time.Duration(t.cfg.Samples)
		}
		if t.ramping() {
			return t.cfg.RampWindow / time.Duration(t.cfg.Samples)
		}
		return t.cfg.Window / time.Duration(t.cfg.Samples)
	}
	cur := t.cfg.ColdWindow / time.Duration(t.cfg.Samples) // the first tick is early; every() takes over after it
	tk := time.NewTicker(cur)
	defer tk.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case now := <-tk.C:
			t.sample(ctx, now)
			if d := every(); d != cur {
				cur = d
				tk.Reset(d)
			}
		}
	}
}

// cold reports whether a server is still at its cold start.
func (t *Tuner) cold() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, s := range t.servers {
		if s.present && t.peekable(s) {
			return true
		}
	}
	return false
}

// ramping reports whether a server is in its cold-start ramp.
func (t *Tuner) ramping() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, s := range t.servers {
		if s.present && s.slow && s.override == 0 {
			return true
		}
	}
	return false
}

// Sample takes one sample at now and decides when a window is complete. Run
// calls it on a ticker; tests drive it with a fake clock.
func (t *Tuner) Sample(now time.Time) { t.sample(context.Background(), now) }

type action struct {
	id    string
	limit int
}

type stateRow struct {
	id              string
	override, tuned int
}

func (t *Tuner) sample(ctx context.Context, now time.Time) {
	t.sampleMu.Lock()
	defer t.sampleMu.Unlock()
	infos := t.src.Servers()
	cs := make(map[string]Counters, len(infos))
	for _, in := range infos {
		if c, ok := t.src.Counters(in.ID); ok {
			cs[in.ID] = c
		}
	}
	var pr Pressure
	if t.press != nil {
		pr = t.press()
	}
	t.mu.Lock()
	acts, decs, states := t.sampleLocked(now, infos, cs, pr)
	var lowered []Lowered
	if t.cfg.OnLowered != nil {
		for _, d := range decs {
			if d.Kind == KindBackoff && d.To < d.From {
				name := d.ServerID
				if s := t.servers[d.ServerID]; s != nil && s.info.Name != "" {
					name = s.info.Name
				}
				lowered = append(lowered, Lowered{Decision: d, Name: name})
			}
		}
	}
	t.mu.Unlock()
	for _, a := range acts {
		t.src.Apply(a.id, a.limit)
	}
	t.persist(ctx, decs, states)
	for _, l := range lowered {
		t.cfg.OnLowered(l)
	}
}

func (t *Tuner) persist(ctx context.Context, decs []Decision, states []stateRow) {
	if t.store == nil {
		return
	}
	for _, d := range decs {
		if err := t.store.SaveDecision(ctx, d); err != nil {
			t.cfg.Logger.Warn("tuning: saving decision failed", "server", d.ServerID, "err", err)
		}
	}
	for _, s := range states {
		if err := t.store.SaveState(ctx, s.id, s.override, s.tuned); err != nil {
			t.cfg.Logger.Warn("tuning: saving state failed", "server", s.id, "err", err)
		}
	}
}

// measurement is one server's window.
type measurement struct {
	s        *srv
	g        float64 // goodput, bytes per second
	errRate  float64
	attempts int64
	valid    bool
	el       float64 // seconds the window has run
	rep      int64
	wait     time.Duration
	xfer     time.Duration
	// carrying is set on a fallback while a primary recently answered "no
	// such article": the fallback is then the only way to get those articles,
	// so its queue is real demand and not spare capacity.
	carrying bool
	// errOnly is set when the disk or a limit, not the server, set the
	// window's goodput: only the error back-off may act on it.
	errOnly bool
}

func (t *Tuner) sampleLocked(now time.Time, infos []ServerInfo, cs map[string]Counters, pr Pressure) (acts []action, decs []Decision, states []stateRow) {
	present := map[string]bool{}
	var order []*srv
	for _, in := range infos {
		if _, ok := cs[in.ID]; !ok {
			continue
		}
		present[in.ID] = true
		s, changed := t.stateLocked(in, now)
		if changed {
			acts = append(acts, action{in.ID, s.limit})
		}
		order = append(order, s)
	}
	for id, s := range t.servers {
		if !present[id] {
			s.present = false
		}
	}
	sort.Slice(order, func(i, j int) bool { return order[i].info.ID < order[j].info.ID })
	defer func() {
		decs = append(decs, t.outDecs...)
		for _, r := range t.outState {
			if s := t.servers[r.id]; s != nil { // current values: an override may have been set since
				states = append(states, stateRow{r.id, s.override, s.limit})
			}
		}
		t.outDecs, t.outState = nil, nil
	}()

	var miss int64
	for _, s := range order {
		if !s.info.Fallback {
			miss += cs[s.info.ID].Missing
		}
	}
	if miss > t.missTotal {
		t.missAt = now
	}
	t.missTotal = miss

	if t.winStart.IsZero() || t.rebase {
		t.rebaseLocked(now, order, cs, pr)
		return acts, decs, states
	}
	for _, s := range order {
		if pr.Paused {
			s.paused = true
		}
		if !s.hasBase {
			s.base, s.baseAt, s.hasBase, s.winOK, s.basePr = cs[s.info.ID], now, true, false, pr
			continue
		}
		if pr.Queued[s.info.ID] <= s.limit*max(1, s.info.Depth) {
			s.winOK = false
		} else if !s.winOK && t.peekable(s) {
			// A cold start whose window missed its work (the job had not begun):
			// start the window now that the work is queued, so the first look
			// comes ColdWindow after the download began, not after a later window.
			t.rebaseOne(s, now, cs, pr)
		}
	}
	due := false
	for _, s := range order {
		if s.hasBase && (now.Sub(s.baseAt) >= t.windowFor(s) || t.latencyJump(s, now, cs, order) > 0 || t.missJump(s, now, order)) {
			due = true
		}
	}
	if !due {
		return acts, decs, states
	}

	changed := t.evaluateLocked(now, order, cs, pr, &acts, &decs, &states)
	t.windows++
	if changed {
		t.rebase = true
		t.winStart = now
		return acts, decs, states
	}
	// No change: only the servers whose window ended start a new one.
	for _, s := range order {
		if now.Sub(s.baseAt) >= t.windowFor(s) {
			t.rebaseOne(s, now, cs, pr)
		}
	}
	return acts, decs, states
}

func (t *Tuner) rebaseLocked(now time.Time, order []*srv, cs map[string]Counters, pr Pressure) {
	t.winStart, t.rebase = now, false
	for _, s := range order {
		t.rebaseOne(s, now, cs, pr)
	}
}

func (t *Tuner) rebaseOne(s *srv, now time.Time, cs map[string]Counters, pr Pressure) {
	s.base, s.baseAt, s.hasBase, s.paused, s.basePr = cs[s.info.ID], now, true, false, pr
	s.winOK = pr.Queued[s.info.ID] > s.limit*max(1, s.info.Depth)
}

type proposal struct {
	s      *srv
	to     int
	kind   string
	reason string
	prio   int // 0 first
	commit func()
	g, er  float64
}

func (t *Tuner) evaluateLocked(now time.Time, order []*srv, cs map[string]Counters, pr Pressure, acts *[]action, decs *[]Decision, states *[]stateRow) bool {
	cfg := t.cfg
	ms := make([]measurement, 0, len(order))
	var sum float64
	primaryServing := false
	for _, s := range order {
		m := measurement{s: s}
		el := now.Sub(s.baseAt).Seconds()
		c := cs[s.info.ID]
		if el > 0 {
			m.g = float64(c.Bytes-s.base.Bytes) / el
		}
		m.attempts = (c.OK - s.base.OK) + (c.Failed - s.base.Failed)
		if m.attempts > 0 {
			m.errRate = float64(c.Failed-s.base.Failed) / float64(m.attempts)
		}
		m.valid = s.winOK && el >= t.windowFor(s).Seconds()*0.9
		m.el = el
		m.rep, m.wait, m.xfer = c.Replies-s.base.Replies, c.Wait-s.base.Wait, c.Xfer-s.base.Xfer
		s.lastG = m.g
		sum += m.g
		if !s.info.Fallback && m.g > 0 {
			primaryServing = true
		}
		m.carrying = s.info.Fallback && t.carrying(now)
		ms = append(ms, m)
	}
	// Conditions that make every window unusable.
	throttled := pr.BandwidthLimit > 0 && sum >= 0.9*float64(pr.BandwidthLimit)
	writeBound := pr.MemoryBudget > 0 && float64(pr.WriteBacklog) >= 0.8*float64(pr.MemoryBudget)
	conns := 0
	for _, s := range order {
		conns += s.limit
	}
	for i := range ms {
		if why := t.notServerBound(ms[i].s, ms[i].el, conns, pr); why != "" && ms[i].valid {
			ms[i].valid, ms[i].errOnly = false, true
			continue
		}
		if s := ms[i].s; !ms[i].valid && !ms[i].errOnly && s.winOK && t.peekable(s) && ms[i].el >= cfg.ColdWindow.Seconds()*0.9 {
			ms[i].valid = true // the policy only acts on a latency-bound cold start here
		}
		if s := ms[i].s; !ms[i].valid && !ms[i].errOnly && t.missJump(s, now, order) {
			ms[i].valid = true // the policy only acts on the fallback jump here
		}
		if ms[i].s.paused || throttled || writeBound {
			ms[i].valid = false
		}
	}

	var props []proposal
	for i := range ms {
		m := &ms[i]
		s := m.s
		if s.override > 0 {
			s.state = "pinned"
			continue
		}
		ceil := t.ceilingFor(s, order)
		if s.limit > ceil {
			props = append(props, proposal{s: s, to: ceil, kind: KindCeiling, prio: 0, g: m.g, er: m.errRate,
				reason: fmt.Sprintf("ceiling lowered to %d (provider or account limit)", ceil),
				commit: func() { s.pending, s.holdLeft, s.trimKept = false, cfg.Hold, false }})
			continue
		}
		if m.errOnly {
			s.state = "idle"
			if p, ok := t.errorBackoff(m, proposal{s: s, g: m.g, er: m.errRate}); ok {
				props = append(props, p)
			}
			continue
		}
		if !m.valid {
			s.state = "idle"
			continue
		}
		if p, ok := t.policy(m, ceil, order, primaryServing); ok {
			props = append(props, p)
		}
	}
	if len(props) == 0 {
		return false
	}
	// One change per window: back-offs and ceilings first, then round-robin
	// after the server changed last.
	sort.SliceStable(props, func(i, j int) bool {
		if props[i].prio != props[j].prio {
			return props[i].prio < props[j].prio
		}
		return t.rrKey(props[i].s.info.ID) < t.rrKey(props[j].s.info.ID)
	})
	p := props[0]
	from := p.s.limit
	p.commit()
	p.s.limit = p.to
	p.s.changes++
	t.rr = p.s.info.ID
	*decs = append(*decs, t.record(p.s, now, from, p.to, p.kind, p.reason, p.g, p.er))
	*acts = append(*acts, action{p.s.info.ID, p.to})
	*states = append(*states, stateRow{p.s.info.ID, p.s.override, p.to})
	return true
}

// Shares of the window's connection time above which something other than the
// server set the goodput, so the window decides nothing.
const (
	stallShare = 0.10 // writers held by the disk
	limitShare = 0.10 // writers waiting for a speed limit
)

// notServerBound says why the window of s was not limited by the server, or
// "" when it was: the disk held the writers back, a speed limit applied, or a
// job started or ended in it. Its goodput then says nothing about connections.
func (t *Tuner) notServerBound(s *srv, el float64, conns int, pr Pressure) string {
	if el <= 0 {
		return ""
	}
	connTime := el * float64(max(conns, 1)) * 1e9
	switch {
	case float64(pr.StallNanos-s.basePr.StallNanos) >= stallShare*connTime:
		return "disk"
	case float64(pr.LimitWaitNanos-s.basePr.LimitWaitNanos) >= limitShare*connTime:
		return "limit"
	case pr.RunEvents != s.basePr.RunEvents:
		return "job"
	}
	return ""
}

// rrKey orders ids so the one after the last changed comes first.
func (t *Tuner) rrKey(id string) string {
	if id > t.rr {
		return "0" + id
	}
	return "1" + id
}

// ceilingFor is the most connections s may use: its ceiling, lowered by the
// room its account allowance leaves next to the other entries of the account.
func (t *Tuner) ceilingFor(s *srv, order []*srv) int {
	c := s.info.Ceiling
	if s.info.Account != "" && s.info.AccountMax > 0 {
		used := 0
		for _, o := range order {
			if o != s && o.info.Account == s.info.Account {
				used += o.limit
			}
		}
		c = min(c, max(1, s.info.AccountMax-used))
	}
	return max(c, 1)
}

func (t *Tuner) floorFor(s *srv) int { return max(1, min(t.cfg.Floor, s.info.Ceiling)) }

func (t *Tuner) step(limit int, slow bool) int {
	if slow {
		return max(limit, 1)
	}
	st := int(float64(limit)*t.cfg.StepPct + 0.999)
	return max(t.cfg.StepMin, min(st, t.cfg.StepMax))
}

func (t *Tuner) holdFor(s *srv) int {
	return t.cfg.Hold << min(max(s.fails-1, 0), t.cfg.HoldDoublings)
}

func (t *Tuner) totalSlots(order []*srv) int {
	n := 0
	for _, o := range order {
		n += o.limit * max(1, o.info.Depth)
	}
	return n
}

// errorBackoff proposes the back-off for a window whose article error rate is
// above the threshold. It judges errors only, so it also serves windows the
// disk or a limit set the goodput of.
func (t *Tuner) errorBackoff(m *measurement, base proposal) (proposal, bool) {
	cfg := t.cfg
	s, er := m.s, m.errRate
	if m.attempts >= cfg.MinAttempts && er > cfg.ErrRate && s.limit > t.floorFor(s) {
		to := max(t.floorFor(s), int(float64(s.limit)*cfg.Decrease))
		if to >= s.limit {
			to = s.limit - 1
		}
		p := base
		p.to, p.kind, p.prio = to, KindBackoff, 0
		p.reason = fmt.Sprintf("backoff: %.1f%% of articles failed (above %.0f%%), %d to %d connections", er*100, cfg.ErrRate*100, s.limit, to)
		if cfg.ReplyHint != nil {
			if h := cfg.ReplyHint(s.info.ID); h != "" {
				p.reason += "; the server answers: " + h
			}
		}
		p.commit = func() {
			s.pending, s.dir, s.slow, s.fails, s.ref, s.trimKept = false, 1, false, 0, 0, false
			s.holdLeft, s.errCap = cfg.Hold, to
		}
		return p, true
	}
	return proposal{}, false
}

// policy turns one valid window of one server into at most one proposal.
func (t *Tuner) policy(m *measurement, ceil int, order []*srv, primaryServing bool) (proposal, bool) {
	cfg := t.cfg
	cfg.MaxSlots = t.slotCap()
	s := m.s
	g, er := m.g, m.errRate
	base := proposal{s: s, g: g, er: er}
	if s.holdLeft > 0 {
		s.holdLeft--
	}

	if t.peekable(s) {
		if to := t.latencyTarget(s, m.rep, m.wait, m.xfer, ceil, order); to > 0 && (!s.info.Fallback || !primaryServing) {
			p := base
			p.to, p.kind, p.prio = to, KindLatency, 2
			p.reason = latencyReason(s, to, ceil, m.rep, m.wait, m.xfer, g)
			from := s.limit
			p.commit = func() {
				s.pending, s.from, s.ref, s.state, s.cold = true, from, g, "probing", false
			}
			return p, true
		}
		if m.el < t.windowFor(s).Seconds()*0.9 && !m.carrying {
			return proposal{}, false // an early look: keep waiting for the ramp window
		}
		s.cold = false // judged at the ordinary ramp window: the cold start is over
	}

	// Errors cost articles, not just speed: back off at once.
	if p, ok := t.errorBackoff(m, base); ok {
		return p, true
	}
	if s.holdLeft == 0 {
		s.errCap = 0
	}

	if s.pending {
		gain := 0.0
		if s.ref > 0 {
			gain = (g - s.ref) / s.ref
		}
		kept := (s.dir > 0 && gain >= cfg.Hysteresis) || (s.dir < 0 && gain >= -cfg.Hysteresis)
		if s.dir > 0 && s.slow {
			// Ramp step: continue only while the gain is roughly proportional.
			expected := float64(s.limit)/float64(max(s.from, 1)) - 1
			s.rampMsg = fmt.Sprintf("last step %d to %d raised goodput %+.0f%% (proportional %+.0f%%, ramp needs %+.0f%%)",
				s.from, s.limit, gain*100, expected*100, expected*cfg.RampGain*100)
			if kept && gain < cfg.RampGain*expected {
				s.slow = false
				s.note = "ramp ended at the knee: " + s.rampMsg + "; "
			}
		}
		if !kept {
			p := base
			p.to, p.kind, p.prio = s.from, KindBack, 1
			if s.dir > 0 {
				p.reason = fmt.Sprintf("step back: %d to %d connections changed goodput by %+.1f%%, below the %.0f%% needed", s.from, s.limit, gain*100, cfg.Hysteresis*100)
			} else {
				p.reason = fmt.Sprintf("step back: %d to %d connections cost %.1f%% goodput, more than the %.0f%% allowed", s.from, s.limit, -gain*100, cfg.Hysteresis*100)
			}
			ref, dir := s.ref, -s.dir
			p.commit = func() {
				s.pending, s.slow, s.trimKept, s.heldRef = false, false, false, ref
				s.fails++
				s.holdLeft, s.dir = t.holdFor(s), dir
			}
			return p, true
		}
		s.pending = false
		if s.dir > 0 {
			s.fails, s.ref, s.heldRef, s.trimKept = 0, g, g, false
		} else {
			s.trimKept = true // keep comparing with the goodput before the first trim
		}
	}
	if s.holdLeft > 0 {
		s.state = "holding"
		if s.heldRef > 0 && g < s.heldRef*(1-cfg.RelearnDrop) {
			// The environment changed: start again.
			s.holdLeft, s.fails, s.dir, s.slow, s.heldRef, s.trimKept = 0, 0, 1, false, 0, false
		}
		return proposal{}, false
	}
	if g <= 0 {
		return proposal{}, false
	}

	if s.dir > 0 {
		if s.info.Fallback && primaryServing && !m.carrying {
			s.state = "idle"
			return proposal{}, false
		}
		room := ceil - s.limit
		if s.errCap > 0 {
			room = min(room, s.errCap-s.limit)
		}
		step := min(t.step(s.limit, s.slow), room)
		jump := m.carrying && s.info.Fallback
		if jump {
			step = room
		}
		if cfg.MaxSlots > 0 {
			step = min(step, (cfg.MaxSlots-t.totalSlots(order))/max(1, s.info.Depth))
		}
		if step <= 0 {
			s.state = "settled"
			s.slow = false // at a limit: later steps are measured ones
			return proposal{}, false
		}
		to := s.limit + step
		p := base
		p.to, p.prio = to, 2
		if jump {
			p.prio = 1
		}
		if s.slow {
			p.kind, p.reason = KindRamp, fmt.Sprintf("slow start: %d to %d connections, goodput %s", s.limit, to, rate(g))
			if s.rampMsg != "" {
				p.reason += "; " + s.rampMsg
			}
		} else {
			p.kind, p.reason = KindProbe, fmt.Sprintf("%sprobe +%d: %d to %d connections, goodput %s", s.note, step, s.limit, to, rate(g))
			s.note = ""
		}
		from := s.limit
		p.commit = func() { s.pending, s.from, s.ref, s.state = true, from, g, "probing" }
		return p, true
	}
	// Trimming: would fewer connections keep the goodput?
	fl := t.floorFor(s)
	if s.limit <= fl {
		s.dir = 1
		return proposal{}, false
	}
	to := max(fl, s.limit-t.step(s.limit, false))
	p := base
	p.to, p.kind, p.prio = to, KindTrim, 2
	p.reason = fmt.Sprintf("trim -%d: %d to %d connections, goodput %s; kept if goodput stays within %.0f%%", s.limit-to, s.limit, to, rate(g), cfg.Hysteresis*100)
	from, ref := s.limit, g
	if s.trimKept && s.ref > 0 {
		ref = s.ref
	}
	p.commit = func() { s.pending, s.from, s.ref, s.state = true, from, ref, "probing" }
	return p, true
}

func rate(bps float64) string {
	switch {
	case bps >= 1<<20:
		return fmt.Sprintf("%.1f MB/s", bps/(1<<20))
	case bps >= 1<<10:
		return fmt.Sprintf("%.0f KB/s", bps/(1<<10))
	}
	return fmt.Sprintf("%.0f B/s", bps)
}

// record appends a decision to s and returns it.
func (t *Tuner) record(s *srv, now time.Time, from, to int, kind, reason string, g, er float64) Decision {
	d := Decision{ServerID: s.info.ID, At: now, From: from, To: to, Kind: kind, Reason: reason, Goodput: g, ErrorRate: er}
	s.decisions = append(s.decisions, d)
	s.decisions = trim(s.decisions, t.cfg.History)
	t.cfg.Logger.Info("tuning: connections changed", "server", s.info.Name, "from", from, "to", to, "kind", kind, "reason", reason)
	return d
}

// Status is the tuning state of one server for the API and the UI.
type Status struct {
	ServerID  string     `json:"server_id"`
	Tuned     int        `json:"tuned"`
	Ceiling   int        `json:"ceiling"`
	Override  *int       `json:"override"`
	Mode      string     `json:"mode"` // "auto", or "pin" while Override holds the count
	State     string     `json:"state"`
	Goodput   float64    `json:"goodput_bytes_per_sec"`
	Window    float64    `json:"window_seconds"`
	Decisions []Decision `json:"decisions"` // newest first
}

func (t *Tuner) statusLocked(id string, s *srv) Status {
	st := Status{ServerID: id, Tuned: s.limit, Ceiling: s.info.Ceiling, Mode: "auto", State: s.state, Goodput: s.lastG, Window: t.cfg.Window.Seconds()}
	if s.override > 0 {
		o := s.override
		st.Override, st.State, st.Mode = &o, "pinned", "pin"
	}
	if st.State == "" {
		st.State = "starting"
	}
	st.Decisions = make([]Decision, 0, len(s.decisions))
	for i := len(s.decisions) - 1; i >= 0; i-- {
		st.Decisions = append(st.Decisions, s.decisions[i])
	}
	return st
}

// Status returns the tuning state of a server.
func (t *Tuner) Status(id string) (Status, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	s := t.servers[id]
	if s == nil || s.info.ID == "" {
		return Status{}, false
	}
	return t.statusLocked(id, s), true
}

// Snapshot is the tuning picture for metrics and diagnostics.
type Snapshot struct {
	Windows int64            `json:"windows"`
	Servers []ServerSnapshot `json:"servers"`
}

// ServerSnapshot is one server in a Snapshot.
type ServerSnapshot struct {
	ServerID     string    `json:"server_id"`
	Name         string    `json:"name"`
	Fallback     bool      `json:"fallback"`
	Tuned        int       `json:"tuned"`
	Ceiling      int       `json:"ceiling"`
	Override     int       `json:"override"` // 0 = none
	State        string    `json:"state"`
	Goodput      float64   `json:"goodput_bytes_per_sec"`
	Changes      int64     `json:"changes"`
	LastDecision *Decision `json:"last_decision,omitempty"`
}

// Snapshot returns the current state of every known server, ordered by id.
func (t *Tuner) Snapshot() Snapshot {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := Snapshot{Windows: t.windows}
	for id, s := range t.servers {
		if s.info.ID == "" {
			continue
		}
		st := t.statusLocked(id, s)
		ss := ServerSnapshot{ServerID: id, Name: s.info.Name, Fallback: s.info.Fallback, Tuned: s.limit, Ceiling: s.info.Ceiling,
			State: st.State, Goodput: s.lastG, Changes: s.changes}
		if s.override > 0 {
			ss.Override = s.override
		}
		if len(s.decisions) > 0 {
			d := s.decisions[len(s.decisions)-1]
			ss.LastDecision = &d
		}
		out.Servers = append(out.Servers, ss)
	}
	sort.Slice(out.Servers, func(i, j int) bool { return out.Servers[i].ServerID < out.Servers[j].ServerID })
	return out
}

// SetOverride pins a server at n connections (1..ceiling), or releases it
// with n == nil so tuning resumes from the current count.
func (t *Tuner) SetOverride(ctx context.Context, id string, n *int) (Status, error) {
	return t.setOverride(ctx, id, n, "", false)
}

// ErrNothingToUndo is returned by Undo when the server's latest tuner
// decision did not lower its connections, or the count has changed since.
var ErrNothingToUndo = errors.New("tuning: nothing to undo")

// Undo restores the connection count a server had before the tuner lowered
// it, and pins it there (GONZBD-159). The pin lasts until the user clears it
// (SetOverride with nil, "auto" in the API) or edits the server
// (ServerEdited); until then the tuner leaves the server alone, which is the
// point: it lowered the count because of errors, and the user chose to keep
// the higher one. It fails with ErrNothingToUndo when the latest decision is
// not a lowering, the server has since been changed by the user or by the
// tuner, or the server is already pinned.
func (t *Tuner) Undo(ctx context.Context, id string) (Status, error) {
	t.mu.Lock()
	s := t.servers[id]
	if s == nil || s.info.ID == "" {
		t.mu.Unlock()
		return Status{}, ErrUnknown
	}
	if s.override > 0 || len(s.decisions) == 0 {
		t.mu.Unlock()
		return Status{}, ErrNothingToUndo
	}
	d := s.decisions[len(s.decisions)-1]
	switch d.Kind {
	case KindBackoff, KindTrim, KindBack:
	default:
		t.mu.Unlock()
		return Status{}, ErrNothingToUndo
	}
	if d.To >= d.From || s.limit != d.To {
		t.mu.Unlock()
		return Status{}, ErrNothingToUndo
	}
	n := min(d.From, s.info.Ceiling)
	t.mu.Unlock()
	return t.setOverride(ctx, id, &n, fmt.Sprintf("undo: restored %d connections (the tuner had lowered them to %d); pinned until you clear the pin or edit the server", n, d.To), true)
}

// ServerEdited releases the pin that Undo set on a server the user has just
// edited, so tuning resumes. A pin the user set by hand stays: editing a
// server does not take away a choice made on purpose.
func (t *Tuner) ServerEdited(ctx context.Context, id string) {
	t.mu.Lock()
	s := t.servers[id]
	release := s != nil && s.override > 0 && s.undoPin
	t.mu.Unlock()
	if release {
		_, _ = t.setOverride(ctx, id, nil, "", false)
	}
}

func (t *Tuner) setOverride(ctx context.Context, id string, n *int, reason string, undo bool) (Status, error) {
	now := t.cfg.Now()
	t.mu.Lock()
	s := t.servers[id]
	if s == nil || s.info.ID == "" {
		t.mu.Unlock()
		return Status{}, ErrUnknown
	}
	var d Decision
	from := s.limit
	if n == nil {
		if s.override == 0 {
			st := t.statusLocked(id, s)
			t.mu.Unlock()
			return st, nil
		}
		s.override, s.undoPin = 0, false
		s.pending, s.holdLeft, s.fails, s.dir, s.slow, s.ref, s.heldRef, s.trimKept = false, 0, 0, 1, false, 0, 0, false
		s.winOK = false
		d = t.record(s, now, from, from, KindClear, fmt.Sprintf("override removed; tuning resumes from %d connections", from), 0, 0)
	} else {
		if *n < 1 || *n > s.info.Ceiling {
			t.mu.Unlock()
			return Status{}, fmt.Errorf("%w: the override must be between 1 and %d", ErrInvalid, s.info.Ceiling)
		}
		s.override, s.limit, s.pending, s.undoPin = *n, *n, false, undo
		if reason == "" {
			reason = fmt.Sprintf("override: pinned at %d connections by the user", *n)
		}
		d = t.record(s, now, from, *n, KindOverride, reason, 0, 0)
	}
	st := t.statusLocked(id, s)
	limit, ov := s.limit, s.override
	t.mu.Unlock()
	t.src.Apply(id, limit)
	t.persist(ctx, []Decision{d}, []stateRow{{id, ov, limit}})
	return st, nil
}
