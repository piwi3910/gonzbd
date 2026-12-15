package tuning

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"sync"
	"time"
)

// Endpoint tuning (GONZBD-247). A server with several endpoints (addresses of
// the same account) has them in an order of preference. In failover mode the
// first healthy one carries every connection; in load-balance mode the order
// is the tie-break and the probe order. The endpoint tuner watches what each
// endpoint measured and, when an alternative has been consistently more stable
// or faster than the preferred one, moves it to the front. Each move is
// recorded as a decision with the numbers behind it; the user can undo it,
// which also locks the order, or lock it up front with the server's switch.
//
// The rules (EndpointConfig has the numbers):
//
//   - The tuner takes a sample every Every. A sample is the change of each
//     endpoint's counters since the last one: requests answered, errors,
//     bytes and transfer time, how often it went down and for how long.
//   - A candidate overtakes the preferred endpoint only when one rule holds in
//     each of the last Consecutive samples, and those samples span at least
//     MinObservation. Both endpoints need MinRequests in every sample, except
//     that a preferred endpoint that was down needs none: it carried nothing.
//   - Stability: the preferred endpoint went down, or was down for at least a
//     fifth of the sample, while the candidate stayed up and answered.
//   - Errors: the preferred endpoint's error rate is at least ErrorGap above
//     the candidate's.
//   - Speed: the candidate transferred at least SpeedGain times as fast as the
//     preferred endpoint (bytes per second of transfer time of a connection)
//     with an error rate no more than MaxErrorWorse above it.
//   - After a move the server's endpoints are left alone for Cooldown.

// Endpoint decision kinds.
const (
	// KindEndpointOrder is a change of the order of a server's endpoints.
	KindEndpointOrder = "endpoint_order"
)

// Endpoint errors.
var (
	// ErrNothingToUndoEndpoints means there is no reordering of this server to
	// take back, or the order has been changed since.
	ErrNothingToUndoEndpoints = errors.New("tuning: no endpoint reordering to undo")
	// ErrUnknownEndpointServer is returned for a server with no endpoints to
	// tune.
	ErrUnknownEndpointServer = errors.New("tuning: unknown server")
)

// EndpointRef names an endpoint.
type EndpointRef struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Host  string `json:"host"`
	Port  int    `json:"port"`
}

// Name is the label, else host and port.
func (r EndpointRef) Name() string {
	if r.Label != "" {
		return r.Label
	}
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

// EndpointServer is a server with several endpoints, as the tuner sees it.
type EndpointServer struct {
	ID, Name string
	// Order is the endpoints in order of preference.
	Order []EndpointRef
	// Locked is set while the user keeps the tuner from reordering.
	Locked bool
}

// EndpointFigures are the cumulative counters of one endpoint.
type EndpointFigures struct {
	ID      string
	OK      int64
	Missing int64
	Failed  int64
	Bytes   int64
	// Xfer is the time reply bodies were arriving on the endpoint's
	// connections: Bytes over Xfer is the speed of a connection.
	Xfer    time.Duration
	Downs   int64         // times the endpoint was marked down
	DownFor time.Duration // total time it spent down
}

// EndpointSource is what the endpoint tuner reads and drives, implemented by
// servers.Manager.
type EndpointSource interface {
	// EndpointServers lists the enabled servers that have more than one
	// endpoint.
	EndpointServers() []EndpointServer
	EndpointFigures(serverID string) []EndpointFigures
	// ReorderEndpoints stores and applies a new order (endpoint ids).
	ReorderEndpoints(ctx context.Context, serverID string, order []string) error
	// LockEndpoints turns the tuner's right to reorder off.
	LockEndpoints(ctx context.Context, serverID string) error
}

// EndpointFigure is the evidence for one endpoint in a decision, summed over
// the samples it was judged on.
type EndpointFigure struct {
	ID        string  `json:"id"`
	Label     string  `json:"label"`
	Requests  int64   `json:"requests"`
	ErrorRate float64 `json:"error_rate"`
	// SpeedBytesPerSec is the bytes per second of transfer time of a
	// connection, 0 when too little was transferred to say.
	SpeedBytesPerSec float64 `json:"speed_bytes_per_sec"`
	Downs            int64   `json:"downs"`
	DownSeconds      float64 `json:"down_seconds"`
}

// EndpointDecision is one recorded reordering of a server's endpoints.
type EndpointDecision struct {
	ID       int64            `json:"id"`
	ServerID string           `json:"server_id,omitempty"`
	At       time.Time        `json:"at"`
	Kind     string           `json:"kind"`
	Reason   string           `json:"reason"`
	Before   []string         `json:"order_before"`
	After    []string         `json:"order_after"`
	Figures  []EndpointFigure `json:"figures"`
	Undone   bool             `json:"undone"`
}

// EndpointStore persists endpoint decisions.
type EndpointStore interface {
	SaveEndpointDecision(ctx context.Context, d EndpointDecision) (int64, error)
	// EndpointDecisions returns the newest decisions of a server, oldest first.
	EndpointDecisions(ctx context.Context) (map[string][]EndpointDecision, error)
	MarkEndpointDecisionUndone(ctx context.Context, id int64) error
}

// EndpointConfig holds the thresholds. Zero values select the defaults.
type EndpointConfig struct {
	Every          time.Duration // sample spacing (default 5 min)
	MinObservation time.Duration // least time the evidence spans (default 15 min)
	Consecutive    int           // samples that must agree (default 3)
	MinRequests    int64         // requests an endpoint needs in a sample (default 50)
	ErrorGap       float64       // error rate gap that counts (default 0.02)
	SpeedGain      float64       // speed ratio that counts (default 1.25)
	MaxErrorWorse  float64       // error rate a faster candidate may exceed by (default 0.005)
	MinXfer        time.Duration // transfer time a speed needs (default 2 s)
	Cooldown       time.Duration // quiet time after a move (default 6 h)
	History        int           // decisions kept per server (default 50)
	Now            func() time.Time
	Logger         *slog.Logger
	// OnDecision, when set, is told of every reordering (the activity log).
	OnDecision func(server EndpointServer, d EndpointDecision)
}

func (c *EndpointConfig) defaults() {
	if c.Every <= 0 {
		c.Every = 5 * time.Minute
	}
	if c.MinObservation <= 0 {
		c.MinObservation = 15 * time.Minute
	}
	if c.Consecutive <= 0 {
		c.Consecutive = 3
	}
	if c.MinRequests <= 0 {
		c.MinRequests = 50
	}
	if c.ErrorGap <= 0 {
		c.ErrorGap = 0.02
	}
	if c.SpeedGain <= 0 {
		c.SpeedGain = 1.25
	}
	if c.MaxErrorWorse <= 0 {
		c.MaxErrorWorse = 0.005
	}
	if c.MinXfer <= 0 {
		c.MinXfer = 2 * time.Second
	}
	if c.Cooldown <= 0 {
		c.Cooldown = 6 * time.Hour
	}
	if c.History <= 0 {
		c.History = 50
	}
	if c.Now == nil {
		c.Now = time.Now
	}
	if c.Logger == nil {
		c.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
}

// sample is the change of one endpoint's counters over one sample interval.
type sample struct {
	ok, missing, failed, bytes int64
	xfer                       time.Duration
	downs                      int64
	downFor                    time.Duration
}

func (s sample) requests() int64 { return s.ok + s.missing + s.failed }

func (s sample) errRate() float64 {
	if n := s.requests(); n > 0 {
		return float64(s.failed) / float64(n)
	}
	return 0
}

func (s sample) add(o sample) sample {
	s.ok += o.ok
	s.missing += o.missing
	s.failed += o.failed
	s.bytes += o.bytes
	s.xfer += o.xfer
	s.downs += o.downs
	s.downFor += o.downFor
	return s
}

type window struct {
	from, to time.Time
	by       map[string]sample
}

type epState struct {
	prev      map[string]EndpointFigures
	prevAt    time.Time
	windows   []window
	lastMove  time.Time
	decisions []EndpointDecision // oldest first
}

// EndpointTuner reorders the endpoints of servers. Create it with
// NewEndpointTuner.
type EndpointTuner struct {
	cfg   EndpointConfig
	src   EndpointSource
	store EndpointStore

	sampleMu sync.Mutex
	mu       sync.Mutex
	servers  map[string]*epState
}

// NewEndpointTuner returns a tuner; store may be nil.
func NewEndpointTuner(src EndpointSource, store EndpointStore, cfg EndpointConfig) *EndpointTuner {
	cfg.defaults()
	return &EndpointTuner{cfg: cfg, src: src, store: store, servers: map[string]*epState{}}
}

// Load restores the decisions made before a restart.
func (t *EndpointTuner) Load(ctx context.Context) error {
	if t.store == nil {
		return nil
	}
	m, err := t.store.EndpointDecisions(ctx)
	if err != nil {
		return err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	for id, ds := range m {
		st := t.stateLocked(id)
		st.decisions = ds
		if n := len(ds); n > 0 {
			st.lastMove = ds[n-1].At
		}
	}
	return nil
}

func (t *EndpointTuner) stateLocked(id string) *epState {
	st := t.servers[id]
	if st == nil {
		st = &epState{}
		t.servers[id] = st
	}
	return st
}

// Run samples every Every until ctx ends.
func (t *EndpointTuner) Run(ctx context.Context) error {
	tk := time.NewTicker(t.cfg.Every)
	defer tk.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-tk.C:
			t.sample(ctx, t.cfg.Now())
		}
	}
}

// Sample takes one sample at now, deciding where the evidence allows. Run
// calls it on a ticker; tests drive it with a fake clock.
func (t *EndpointTuner) Sample(now time.Time) { t.sample(context.Background(), now) }

func (t *EndpointTuner) sample(ctx context.Context, now time.Time) {
	t.sampleMu.Lock()
	defer t.sampleMu.Unlock()
	servers := t.src.EndpointServers()
	present := map[string]bool{}
	for _, sv := range servers {
		present[sv.ID] = true
		figs := map[string]EndpointFigures{}
		for _, f := range t.src.EndpointFigures(sv.ID) {
			figs[f.ID] = f
		}
		t.mu.Lock()
		st := t.stateLocked(sv.ID)
		w, ok := t.windowLocked(st, figs, now)
		if ok {
			st.windows = append(st.windows, w)
			if len(st.windows) > t.cfg.Consecutive {
				st.windows = st.windows[len(st.windows)-t.cfg.Consecutive:]
			}
		}
		dec, ok := t.judgeLocked(sv, st, now)
		t.mu.Unlock()
		if ok {
			t.apply(ctx, sv, dec)
		}
	}
	t.mu.Lock()
	for id := range t.servers {
		if !present[id] {
			t.servers[id].prev, t.servers[id].windows = nil, nil // the server lost its endpoints or is off
		}
	}
	t.mu.Unlock()
}

// windowLocked turns the counters into the change since the previous sample.
// The first sample of a server only sets the baseline.
func (t *EndpointTuner) windowLocked(st *epState, figs map[string]EndpointFigures, now time.Time) (window, bool) {
	prev, prevAt := st.prev, st.prevAt
	st.prev, st.prevAt = figs, now
	if prev == nil {
		return window{}, false
	}
	w := window{from: prevAt, to: now, by: map[string]sample{}}
	for id, f := range figs {
		p, ok := prev[id]
		if !ok {
			continue
		}
		w.by[id] = sample{
			ok: max(f.OK-p.OK, 0), missing: max(f.Missing-p.Missing, 0), failed: max(f.Failed-p.Failed, 0),
			bytes: max(f.Bytes-p.Bytes, 0), xfer: max(f.Xfer-p.Xfer, 0), downs: max(f.Downs-p.Downs, 0), downFor: max(f.DownFor-p.DownFor, 0),
		}
	}
	return w, true
}

// rule names a reason an endpoint may overtake the preferred one.
type rule struct {
	name string
	// holds reports whether it holds in one window for preferred p and
	// candidate c.
	holds func(t *EndpointTuner, w window, p, c sample) bool
}

var endpointRules = []rule{
	{"stability", func(t *EndpointTuner, w window, p, c sample) bool {
		span := w.to.Sub(w.from)
		unstable := p.downs > 0 || p.downFor*5 >= span
		return unstable && c.downs == 0 && c.downFor == 0 && c.requests() >= t.cfg.MinRequests
	}},
	{"errors", func(t *EndpointTuner, w window, p, c sample) bool {
		return p.requests() >= t.cfg.MinRequests && c.requests() >= t.cfg.MinRequests &&
			p.errRate()-c.errRate() >= t.cfg.ErrorGap
	}},
	{"speed", func(t *EndpointTuner, w window, p, c sample) bool {
		ps, pok := t.speed(p)
		cs, cok := t.speed(c)
		return pok && cok && p.requests() >= t.cfg.MinRequests && c.requests() >= t.cfg.MinRequests &&
			cs >= ps*t.cfg.SpeedGain && c.errRate() <= p.errRate()+t.cfg.MaxErrorWorse
	}},
}

// speed is bytes per second of transfer time, with whether there was enough
// transfer to say.
func (t *EndpointTuner) speed(s sample) (float64, bool) {
	if s.xfer < t.cfg.MinXfer || s.bytes <= 0 {
		return 0, false
	}
	return float64(s.bytes) / s.xfer.Seconds(), true
}

// judgeLocked decides whether a candidate overtakes the preferred endpoint of
// sv. It returns the decision to apply.
func (t *EndpointTuner) judgeLocked(sv EndpointServer, st *epState, now time.Time) (EndpointDecision, bool) {
	if sv.Locked || len(sv.Order) < 2 || len(st.windows) < t.cfg.Consecutive {
		return EndpointDecision{}, false
	}
	first, last := st.windows[0], st.windows[len(st.windows)-1]
	if last.to.Sub(first.from) < t.cfg.MinObservation {
		return EndpointDecision{}, false
	}
	if !st.lastMove.IsZero() && now.Sub(st.lastMove) < t.cfg.Cooldown {
		return EndpointDecision{}, false
	}
	pref := sv.Order[0]
	type win struct {
		cand EndpointRef
		rule string
		c    sample
	}
	var best *win
	for _, cand := range sv.Order[1:] {
		for _, r := range endpointRules {
			all := true
			var cs sample
			for _, w := range st.windows {
				p, pok := w.by[pref.ID]
				c, cok := w.by[cand.ID]
				if !pok || !cok || !r.holds(t, w, p, c) {
					all = false
					break
				}
				cs = cs.add(c)
			}
			if !all {
				continue
			}
			if best == nil || cs.errRate() < best.c.errRate() {
				best = &win{cand: cand, rule: r.name, c: cs}
			}
			break
		}
	}
	if best == nil {
		return EndpointDecision{}, false
	}
	var ps, cs sample
	for _, w := range st.windows {
		ps = ps.add(w.by[pref.ID])
		cs = cs.add(w.by[best.cand.ID])
	}
	span := last.to.Sub(first.from)
	before := make([]string, len(sv.Order))
	for i, e := range sv.Order {
		before[i] = e.ID
	}
	after := []string{best.cand.ID}
	for _, id := range before {
		if id != best.cand.ID {
			after = append(after, id)
		}
	}
	d := EndpointDecision{
		ServerID: sv.ID, At: now, Kind: KindEndpointOrder, Before: before, After: after,
		Figures: []EndpointFigure{figureOf(pref, ps, t), figureOf(best.cand, cs, t)},
		Reason:  t.reason(best.rule, pref, best.cand, ps, cs, span, len(st.windows)),
	}
	return d, true
}

func figureOf(ref EndpointRef, s sample, t *EndpointTuner) EndpointFigure {
	f := EndpointFigure{ID: ref.ID, Label: ref.Name(), Requests: s.requests(), ErrorRate: s.errRate(), Downs: s.downs, DownSeconds: s.downFor.Seconds()}
	if sp, ok := t.speed(s); ok {
		f.SpeedBytesPerSec = sp
	}
	return f
}

// reason is the sentence behind a decision: what was compared and the numbers.
func (t *EndpointTuner) reason(rule string, pref, cand EndpointRef, ps, cs sample, span time.Duration, windows int) string {
	over := fmt.Sprintf("over the last %s (%d samples)", span.Round(time.Minute), windows)
	pn, cn := pref.Name(), cand.Name()
	switch rule {
	case "stability":
		return fmt.Sprintf("%s moved ahead of %s: %s %s went down %d times and was down %s, while %s stayed up and answered %d requests",
			cn, pn, over, pn, ps.downs, ps.downFor.Round(time.Second), cn, cs.requests())
	case "errors":
		return fmt.Sprintf("%s moved ahead of %s: %s %s had %.1f%% errors in %d requests against %.1f%% in %d on %s (it takes a gap of %.1f points)",
			cn, pn, over, pn, ps.errRate()*100, ps.requests(), cs.errRate()*100, cs.requests(), cn, t.cfg.ErrorGap*100)
	default:
		psp, _ := t.speed(ps)
		csp, _ := t.speed(cs)
		return fmt.Sprintf("%s moved ahead of %s: %s a connection to %s transferred at %s against %s on %s (it takes %.2f times as fast), errors %.1f%% against %.1f%%",
			cn, pn, over, cn, rateText(csp), rateText(psp), pn, t.cfg.SpeedGain, cs.errRate()*100, ps.errRate()*100)
	}
}

func rateText(bps float64) string { return rate(bps) }

// apply reorders through the source and records the decision.
func (t *EndpointTuner) apply(ctx context.Context, sv EndpointServer, d EndpointDecision) {
	if err := t.src.ReorderEndpoints(ctx, sv.ID, d.After); err != nil {
		t.cfg.Logger.Warn("tuning: reordering endpoints failed", "server", sv.Name, "err", err)
		return
	}
	t.record(ctx, sv, d)
	t.cfg.Logger.Info("tuning: endpoints reordered", "server", sv.Name, "reason", d.Reason)
}

// record saves d, keeps it in memory and clears the evidence, which belonged
// to the order that was just changed.
func (t *EndpointTuner) record(ctx context.Context, sv EndpointServer, d EndpointDecision) EndpointDecision {
	if t.store != nil {
		if id, err := t.store.SaveEndpointDecision(ctx, d); err != nil {
			t.cfg.Logger.Warn("tuning: saving endpoint decision failed", "server", sv.Name, "err", err)
		} else {
			d.ID = id
		}
	}
	t.mu.Lock()
	st := t.stateLocked(sv.ID)
	st.decisions = append(st.decisions, d)
	if n := len(st.decisions); n > t.cfg.History {
		st.decisions = slices.Clone(st.decisions[n-t.cfg.History:])
	}
	st.windows, st.lastMove = nil, d.At
	t.mu.Unlock()
	if t.cfg.OnDecision != nil {
		t.cfg.OnDecision(sv, d)
	}
	return d
}

// EndpointStatus is what the API shows of a server's endpoint tuning.
type EndpointStatus struct {
	// Decisions are the reorderings, newest first.
	Decisions []EndpointDecision `json:"decisions"`
	// CanUndo is set while the newest decision can be taken back: the order is
	// still the one it made.
	CanUndo bool `json:"can_undo"`
}

// Status returns the decisions of a server and whether the newest can be
// undone, given the server's current order.
func (t *EndpointTuner) Status(serverID string, current []string) EndpointStatus {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := EndpointStatus{Decisions: []EndpointDecision{}}
	st := t.servers[serverID]
	if st == nil {
		return out
	}
	for i := len(st.decisions) - 1; i >= 0; i-- {
		out.Decisions = append(out.Decisions, st.decisions[i])
	}
	_, out.CanUndo = undoable(st, current)
	return out
}

// undoable is the newest decision, if it is not undone and the order is still
// the one it made.
func undoable(st *epState, current []string) (EndpointDecision, bool) {
	if len(st.decisions) == 0 {
		return EndpointDecision{}, false
	}
	d := st.decisions[len(st.decisions)-1]
	if d.Undone || !slices.Equal(d.After, current) {
		return EndpointDecision{}, false
	}
	return d, true
}

// Undo takes the newest reordering of a server back: the endpoints return to
// the order before it, and the order is locked so the tuner does not make the
// same move again. ErrNothingToUndoEndpoints when the newest decision is
// already undone or the order has changed since.
func (t *EndpointTuner) Undo(ctx context.Context, serverID string) (EndpointStatus, error) {
	var sv *EndpointServer
	for _, s := range t.src.EndpointServers() {
		if s.ID == serverID {
			s := s
			sv = &s
		}
	}
	if sv == nil {
		return EndpointStatus{}, ErrUnknownEndpointServer
	}
	current := make([]string, len(sv.Order))
	for i, e := range sv.Order {
		current[i] = e.ID
	}
	t.mu.Lock()
	st := t.servers[serverID]
	var d EndpointDecision
	ok := false
	if st != nil {
		d, ok = undoable(st, current)
	}
	t.mu.Unlock()
	if !ok {
		return EndpointStatus{}, ErrNothingToUndoEndpoints
	}
	if err := t.src.ReorderEndpoints(ctx, serverID, d.Before); err != nil {
		return EndpointStatus{}, err
	}
	if err := t.src.LockEndpoints(ctx, serverID); err != nil {
		return EndpointStatus{}, err
	}
	if t.store != nil && d.ID != 0 {
		if err := t.store.MarkEndpointDecisionUndone(ctx, d.ID); err != nil {
			t.cfg.Logger.Warn("tuning: marking endpoint decision undone failed", "server", serverID, "err", err)
		}
	}
	t.mu.Lock()
	for i := range st.decisions {
		if st.decisions[i].ID == d.ID && slices.Equal(st.decisions[i].After, d.After) {
			st.decisions[i].Undone = true
		}
	}
	st.windows = nil
	t.mu.Unlock()
	return t.Status(serverID, d.Before), nil
}

// ResetLearning forgets the endpoint decisions, in memory and in the store.
// The servers' "let tuning reorder endpoints" switches are settings, not
// learning, and stay.
func (t *EndpointTuner) ResetLearning(ctx context.Context) error {
	t.sampleMu.Lock()
	defer t.sampleMu.Unlock()
	if r, ok := t.store.(interface{ ResetEndpointDecisions(context.Context) error }); ok {
		if err := r.ResetEndpointDecisions(ctx); err != nil {
			return err
		}
	}
	t.mu.Lock()
	t.servers = map[string]*epState{}
	t.mu.Unlock()
	return nil
}

// Decisions returns a server's decisions, newest first.
func (t *EndpointTuner) Decisions(serverID string) []EndpointDecision {
	return t.Status(serverID, nil).Decisions
}
