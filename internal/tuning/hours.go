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

// The provider-hours tuner (GONZBD-243) acts on what BuildHourModel learned.
// Per server it has a mode:
//
//   - off: the server's hours are not looked at.
//   - suggest (the default): the learned hours are shown, nothing is changed.
//   - apply: in a marked hour the server drops in priority for new articles,
//     or, when the admin allows holds for it, is held. The change starts when
//     the hour starts and ends when the hour is over; each start and end is a
//     recorded decision with the numbers behind it, and Undo lifts it at once
//     and puts the server back to suggest.
//
// It never acts when there is no other server to use: another enabled server
// that is not itself marked worse at the same hour must exist. The download
// engine adds the second guard: a held server is still asked for an article
// every other server has reported missing, so the server that alone holds an
// article is never cut off from it.

// Hour modes.
const (
	HoursOff     = "off"
	HoursSuggest = "suggest"
	HoursApply   = "apply"
)

// Hour decision kinds.
const (
	// KindHourLower is a server dropping in priority in a marked hour.
	KindHourLower = "hour_lower"
	// KindHourHold is a server being held in a marked hour.
	KindHourHold = "hour_hold"
	// KindHourRestore ends a lowering or hold: the hour is over, the mode was
	// changed, or the admin undid it.
	KindHourRestore = "hour_restore"
)

// Hour errors.
var (
	// ErrNothingToUndoHours means no priority lowering or hold of this server is
	// in force.
	ErrNothingToUndoHours = errors.New("tuning: no provider-hours change to undo")
	// ErrUnknownHourServer is returned for a server that does not exist.
	ErrUnknownHourServer = errors.New("tuning: unknown server")
	// ErrBadHourMode is returned for a mode that is not off, suggest or apply.
	ErrBadHourMode = errors.New("tuning: the mode must be off, suggest or apply")
)

// HourServer is a server as the hours tuner sees it.
type HourServer struct {
	ID, Name string
	Enabled  bool
	Fallback bool
}

// HourAdjust is what the tuner asks of the routing for a server.
type HourAdjust struct {
	// Lower drops the server behind the other servers of its role for new
	// articles.
	Lower bool
	// Hold keeps new articles from the server unless every other server has
	// reported the article missing.
	Hold bool
}

// HourSource is what the hours tuner reads and drives, implemented in cmd on
// the servers manager and the statistics.
type HourSource interface {
	// HourServers lists the configured servers.
	HourServers() []HourServer
	// ServerHours returns the hourly rows from since on.
	ServerHours(ctx context.Context, since time.Time) ([]HourRow, error)
	// SetHourAdjust applies (or, with the zero value, lifts) the adjustment.
	SetHourAdjust(serverID string, a HourAdjust)
}

// HourSetting is a server's provider-hours switch.
type HourSetting struct {
	Mode      string `json:"mode"`
	AllowHold bool   `json:"allow_hold"`
}

// HourDecision is one recorded start or end of an adjustment.
type HourDecision struct {
	ID       int64       `json:"id"`
	ServerID string      `json:"server_id,omitempty"`
	At       time.Time   `json:"at"`
	Kind     string      `json:"kind"`
	Weekday  int         `json:"weekday"`
	Hour     int         `json:"hour"`
	Reason   string      `json:"reason"`
	Figures  HourFigures `json:"figures"`
	Undone   bool        `json:"undone"`
}

// HourStore persists the settings and decisions.
type HourStore interface {
	HourSettings(ctx context.Context) (map[string]HourSetting, error)
	SaveHourSetting(ctx context.Context, serverID string, s HourSetting) error
	SaveHourDecision(ctx context.Context, d HourDecision) (int64, error)
	HourDecisions(ctx context.Context) (map[string][]HourDecision, error)
	MarkHourDecisionUndone(ctx context.Context, id int64) error
}

// HourConfig holds the tuner's options. Zero values select the defaults.
type HourConfig struct {
	// Every is how often the tuner looks at the clock (default one minute).
	Every time.Duration
	// ModelEvery is how often the model is rebuilt from the statistics
	// (default 10 minutes).
	ModelEvery time.Duration
	// Zone is the zone the hours are read in: the scheduler's.
	Zone    func() *time.Location
	History int // decisions kept per server (default 50)
	Now     func() time.Time
	Logger  *slog.Logger
	// OnDecision, when set, is told of every start and end (the activity log).
	OnDecision func(server HourServer, d HourDecision)
}

func (c *HourConfig) defaults() {
	if c.Every <= 0 {
		c.Every = time.Minute
	}
	if c.ModelEvery <= 0 {
		c.ModelEvery = 10 * time.Minute
	}
	if c.Zone == nil {
		c.Zone = func() *time.Location { return time.UTC }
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

// activeAdj is an adjustment in force.
type activeAdj struct {
	kind     string // KindHourLower or KindHourHold
	decision int64
	weekday  int
	hour     int
}

// HourTuner decides the provider hours. Create it with NewHourTuner.
type HourTuner struct {
	cfg   HourConfig
	src   HourSource
	store HourStore

	evalMu sync.Mutex // one evaluation or change at a time

	mu        sync.Mutex
	settings  map[string]HourSetting
	models    map[string]HourModel
	modelAt   time.Time
	modelZone string
	active    map[string]activeAdj
	decisions map[string][]HourDecision // oldest first
}

// NewHourTuner returns a tuner; store may be nil.
func NewHourTuner(src HourSource, store HourStore, cfg HourConfig) *HourTuner {
	cfg.defaults()
	return &HourTuner{cfg: cfg, src: src, store: store, settings: map[string]HourSetting{}, models: map[string]HourModel{},
		active: map[string]activeAdj{}, decisions: map[string][]HourDecision{}}
}

// Load restores the settings and the decisions made before a restart, and puts
// back an adjustment that was in force: the next evaluation lifts it if its
// hour is over.
func (t *HourTuner) Load(ctx context.Context) error {
	if t.store == nil {
		return nil
	}
	settings, err := t.store.HourSettings(ctx)
	if err != nil {
		return err
	}
	decs, err := t.store.HourDecisions(ctx)
	if err != nil {
		return err
	}
	t.mu.Lock()
	t.settings, t.decisions = settings, decs
	var restore []string
	for id, ds := range decs {
		if len(ds) == 0 {
			continue
		}
		last := ds[len(ds)-1]
		if (last.Kind == KindHourLower || last.Kind == KindHourHold) && !last.Undone && t.setting(id).Mode == HoursApply {
			t.active[id] = activeAdj{kind: last.Kind, decision: last.ID, weekday: last.Weekday, hour: last.Hour}
			restore = append(restore, id)
		}
	}
	t.mu.Unlock()
	for _, id := range restore {
		t.mu.Lock()
		a := t.active[id]
		t.mu.Unlock()
		t.src.SetHourAdjust(id, adjustOf(a.kind))
	}
	return nil
}

func adjustOf(kind string) HourAdjust {
	return HourAdjust{Lower: kind == KindHourLower, Hold: kind == KindHourHold}
}

func (t *HourTuner) setting(id string) HourSetting {
	if s, ok := t.settings[id]; ok && s.Mode != "" {
		return s
	}
	return HourSetting{Mode: HoursSuggest}
}

// Run evaluates every Every until ctx ends.
func (t *HourTuner) Run(ctx context.Context) error {
	tk := time.NewTicker(t.cfg.Every)
	defer tk.Stop()
	t.evaluate(ctx, t.cfg.Now())
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-tk.C:
			t.evaluate(ctx, t.cfg.Now())
		}
	}
}

// Evaluate looks at the clock once. Run calls it on a ticker; tests drive it
// with a fake clock.
func (t *HourTuner) Evaluate(now time.Time) { t.evaluate(context.Background(), now) }

// zone is the zone in force, never nil.
func (t *HourTuner) zone() *time.Location {
	if loc := t.cfg.Zone(); loc != nil {
		return loc
	}
	return time.UTC
}

// refreshModels rebuilds the models when they are old or the zone changed.
func (t *HourTuner) refreshModels(ctx context.Context, servers []HourServer, now time.Time, force bool) {
	loc := t.zone()
	t.mu.Lock()
	fresh := !force && !t.modelAt.IsZero() && now.Sub(t.modelAt) < t.cfg.ModelEvery && t.modelZone == loc.String() && now.Sub(t.modelAt) >= 0
	t.mu.Unlock()
	if fresh {
		return
	}
	rows, err := t.src.ServerHours(ctx, now.Add(-HourWindow))
	if err != nil {
		t.cfg.Logger.Warn("tuning: reading the hourly statistics failed", "err", err)
		return
	}
	by := map[string][]HourRow{}
	for _, r := range rows {
		by[r.ServerID] = append(by[r.ServerID], r)
	}
	models := make(map[string]HourModel, len(servers))
	for _, sv := range servers {
		models[sv.ID] = BuildHourModel(by[sv.ID], now, loc)
	}
	t.mu.Lock()
	t.models, t.modelAt, t.modelZone = models, now, loc.String()
	t.mu.Unlock()
}

// HourNow is where a server stands in the current hour.
type HourNow struct {
	Weekday int `json:"weekday"`
	Hour    int `json:"hour"`
	// Bad is set when the current hour is marked worse for the server.
	Bad bool `json:"bad"`
	// Action is what the mode would do (suggest) or does (apply): "lower" or
	// "hold"; empty when the hour is not marked or nothing can be done.
	Action string `json:"action,omitempty"`
	// Applied is set while the change is in force.
	Applied bool `json:"applied"`
	// Blocked says why a marked hour is left alone: there is no other server
	// to use.
	Blocked string `json:"blocked,omitempty"`
}

// plan works out what to do for a server in the current hour.
func (t *HourTuner) plan(sv HourServer, servers []HourServer, wd, hour int) (now HourNow, kind string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.planLocked(sv, servers, wd, hour)
}

func (t *HourTuner) badAt(id string, wd, hour int) bool {
	m, ok := t.models[id]
	if !ok || !m.Enough {
		return false
	}
	c, ok := m.Cell(wd, hour)
	return ok && c.Bad
}

func (t *HourTuner) planLocked(sv HourServer, servers []HourServer, wd, hour int) (now HourNow, kind string) {
	now = HourNow{Weekday: wd, Hour: hour, Bad: t.badAt(sv.ID, wd, hour)}
	if !now.Bad || !sv.Enabled {
		return now, ""
	}
	// Another enabled server must be there to take the articles and must not be
	// worse itself at this hour. A primary is replaced by a primary only: a
	// fallback server is for what the primaries lack and costs.
	alt := false
	for _, o := range servers {
		if o.ID == sv.ID || !o.Enabled || (o.Fallback && !sv.Fallback) || t.badAt(o.ID, wd, hour) {
			continue
		}
		alt = true
	}
	if !alt {
		now.Blocked = "no other server that is not also worse at this hour"
		return now, ""
	}
	kind = KindHourLower
	if t.setting(sv.ID).AllowHold {
		kind = KindHourHold
	}
	now.Action = "lower"
	if kind == KindHourHold {
		now.Action = "hold"
	}
	return now, kind
}

func (t *HourTuner) evaluate(ctx context.Context, now time.Time) {
	t.evalMu.Lock()
	defer t.evalMu.Unlock()
	servers := t.src.HourServers()
	t.refreshModels(ctx, servers, now, false)
	loc := t.zone()
	local := now.In(loc)
	wd, hour := Weekday0(local), local.Hour()
	present := map[string]bool{}
	for _, sv := range servers {
		present[sv.ID] = true
		t.mu.Lock()
		set := t.setting(sv.ID)
		act, isActive := t.active[sv.ID]
		t.mu.Unlock()
		if set.Mode != HoursApply {
			if isActive {
				why := "the server's provider hours are now set to " + set.Mode
				t.lift(ctx, sv, act, now, why)
			}
			continue
		}
		_, kind := t.plan(sv, servers, wd, hour)
		switch {
		case kind == "" && isActive:
			t.lift(ctx, sv, act, now, t.endReason(sv, act, wd, hour))
		case kind != "" && isActive && act.kind == kind:
			t.mu.Lock() // still inside a marked stretch: follow it, no new decision
			act.weekday, act.hour = wd, hour
			t.active[sv.ID] = act
			t.mu.Unlock()
		case kind != "":
			if isActive {
				t.lift(ctx, sv, act, now, "the way this server is held at this hour changed")
			}
			t.start(ctx, sv, kind, wd, hour, now)
		}
	}
	t.mu.Lock()
	for id := range t.models {
		if !present[id] {
			delete(t.models, id)
		}
	}
	for id := range t.active {
		if !present[id] {
			delete(t.active, id)
		}
	}
	t.mu.Unlock()
}

func (t *HourTuner) endReason(sv HourServer, act activeAdj, wd, hour int) string {
	t.mu.Lock()
	defer t.mu.Unlock()
	if m, ok := t.models[sv.ID]; !ok || !m.Enough {
		return "there is not enough data about this server's hours any more"
	}
	return fmt.Sprintf("%s %02d:00 is not marked worse for this server (it was %s %02d:00)", WeekdayName(wd), hour, WeekdayName(act.weekday), act.hour)
}

func (t *HourTuner) start(ctx context.Context, sv HourServer, kind string, wd, hour int, now time.Time) {
	t.mu.Lock()
	cell, _ := t.models[sv.ID].Cell(wd, hour)
	t.mu.Unlock()
	verb := "lowered in priority"
	if kind == KindHourHold {
		verb = "held"
	}
	d := HourDecision{ServerID: sv.ID, At: now, Kind: kind, Weekday: wd, Hour: hour, Figures: cell.HourFigures,
		Reason: fmt.Sprintf("%s is %s for this hour. %s", sv.Name, verb, cell.Reason)}
	t.src.SetHourAdjust(sv.ID, adjustOf(kind))
	d = t.record(ctx, sv, d)
	t.mu.Lock()
	t.active[sv.ID] = activeAdj{kind: kind, decision: d.ID, weekday: wd, hour: hour}
	t.mu.Unlock()
	t.cfg.Logger.Info("tuning: provider hour", "server", sv.Name, "reason", d.Reason)
}

// lift ends an adjustment and records why.
func (t *HourTuner) lift(ctx context.Context, sv HourServer, act activeAdj, now time.Time, why string) {
	t.src.SetHourAdjust(sv.ID, HourAdjust{})
	t.mu.Lock()
	delete(t.active, sv.ID)
	t.mu.Unlock()
	verb := "back at its normal priority"
	if act.kind == KindHourHold {
		verb = "no longer held"
	}
	d := HourDecision{ServerID: sv.ID, At: now, Kind: KindHourRestore, Weekday: act.weekday, Hour: act.hour,
		Reason: fmt.Sprintf("%s is %s: %s", sv.Name, verb, why)}
	t.record(ctx, sv, d)
	t.cfg.Logger.Info("tuning: provider hour ended", "server", sv.Name, "reason", d.Reason)
}

func (t *HourTuner) record(ctx context.Context, sv HourServer, d HourDecision) HourDecision {
	if t.store != nil {
		if id, err := t.store.SaveHourDecision(ctx, d); err != nil {
			t.cfg.Logger.Warn("tuning: saving provider-hours decision failed", "server", sv.Name, "err", err)
		} else {
			d.ID = id
		}
	}
	t.mu.Lock()
	ds := append(t.decisions[sv.ID], d)
	if n := len(ds); n > t.cfg.History {
		ds = slices.Clone(ds[n-t.cfg.History:])
	}
	t.decisions[sv.ID] = ds
	t.mu.Unlock()
	if t.cfg.OnDecision != nil {
		t.cfg.OnDecision(sv, d)
	}
	return d
}

func (t *HourTuner) serverByID(id string) (HourServer, bool) {
	for _, s := range t.src.HourServers() {
		if s.ID == id {
			return s, true
		}
	}
	return HourServer{}, false
}

// HourStatus is what the API shows of a server's provider hours.
type HourStatus struct {
	HourSetting
	// Zone is the time zone the weekdays and hours are in: the scheduler's.
	Zone string `json:"zone"`
	HourModel
	Now HourNow `json:"now"`
	// Decisions are the starts and ends, newest first.
	Decisions []HourDecision `json:"decisions"`
	// CanUndo is set while an adjustment of this server is in force.
	CanUndo bool `json:"can_undo"`
}

// Status returns the state of a server's provider hours.
func (t *HourTuner) Status(ctx context.Context, id string) (HourStatus, error) {
	t.evalMu.Lock()
	defer t.evalMu.Unlock()
	servers := t.src.HourServers()
	sv, ok := t.findServer(servers, id)
	if !ok {
		return HourStatus{}, ErrUnknownHourServer
	}
	now := t.cfg.Now()
	t.refreshModels(ctx, servers, now, false)
	loc := t.zone()
	local := now.In(loc)
	wd, hour := Weekday0(local), local.Hour()
	t.mu.Lock()
	defer t.mu.Unlock()
	out := HourStatus{HourSetting: t.setting(id), Zone: loc.String(), Decisions: []HourDecision{}}
	out.HourModel = t.models[id]
	if out.Cells == nil {
		out.Cells = []HourCell{}
		out.Why = "no data yet"
	}
	out.Now, _ = t.planLocked(sv, servers, wd, hour)
	_, out.Now.Applied = t.active[id]
	out.CanUndo = out.Now.Applied
	ds := t.decisions[id]
	for i := len(ds) - 1; i >= 0; i-- {
		out.Decisions = append(out.Decisions, ds[i])
	}
	return out, nil
}

func (t *HourTuner) findServer(servers []HourServer, id string) (HourServer, bool) {
	for _, s := range servers {
		if s.ID == id {
			return s, true
		}
	}
	return HourServer{}, false
}

// Set changes a server's mode and whether it may be held. Leaving apply lifts
// an adjustment in force.
func (t *HourTuner) Set(ctx context.Context, id string, s HourSetting) (HourStatus, error) {
	if s.Mode != HoursOff && s.Mode != HoursSuggest && s.Mode != HoursApply {
		return HourStatus{}, ErrBadHourMode
	}
	t.evalMu.Lock()
	sv, ok := t.serverByID(id)
	if !ok {
		t.evalMu.Unlock()
		return HourStatus{}, ErrUnknownHourServer
	}
	if t.store != nil {
		if err := t.store.SaveHourSetting(ctx, id, s); err != nil {
			t.evalMu.Unlock()
			return HourStatus{}, err
		}
	}
	t.mu.Lock()
	t.settings[id] = s
	act, isActive := t.active[id]
	t.mu.Unlock()
	if isActive && (s.Mode != HoursApply || (act.kind == KindHourHold) != s.AllowHold) {
		why := "the server's provider hours are now set to " + s.Mode
		if s.Mode == HoursApply {
			why = "the admin changed whether this server may be held"
		}
		t.lift(ctx, sv, act, t.cfg.Now(), why)
	}
	t.evalMu.Unlock()
	if s.Mode == HoursApply {
		t.evaluate(ctx, t.cfg.Now())
	}
	return t.Status(ctx, id)
}

// Undo lifts the adjustment in force on a server at once and puts the server
// back to suggest, so it is not made again. ErrNothingToUndoHours when none is
// in force.
func (t *HourTuner) Undo(ctx context.Context, id string) (HourStatus, error) {
	t.evalMu.Lock()
	sv, ok := t.serverByID(id)
	if !ok {
		t.evalMu.Unlock()
		return HourStatus{}, ErrUnknownHourServer
	}
	t.mu.Lock()
	act, isActive := t.active[id]
	set := t.setting(id)
	t.mu.Unlock()
	if !isActive {
		t.evalMu.Unlock()
		return HourStatus{}, ErrNothingToUndoHours
	}
	set.Mode = HoursSuggest
	if t.store != nil {
		if err := t.store.SaveHourSetting(ctx, id, set); err != nil {
			t.evalMu.Unlock()
			return HourStatus{}, err
		}
		if act.decision != 0 {
			if err := t.store.MarkHourDecisionUndone(ctx, act.decision); err != nil {
				t.cfg.Logger.Warn("tuning: marking provider-hours decision undone failed", "server", id, "err", err)
			}
		}
	}
	t.mu.Lock()
	t.settings[id] = set
	ds := t.decisions[id]
	for i := range ds {
		if ds[i].ID == act.decision {
			ds[i].Undone = true
		}
	}
	t.mu.Unlock()
	t.lift(ctx, sv, act, t.cfg.Now(), "the admin undid it; the server's provider hours are set to suggest only")
	t.evalMu.Unlock()
	return t.Status(ctx, id)
}

// ServerEdited forgets what is held for a server that was removed. The tuner
// otherwise follows servers by itself.
func (t *HourTuner) ServerEdited(id string) {
	t.mu.Lock()
	delete(t.models, id)
	t.modelAt = time.Time{}
	t.mu.Unlock()
}

// ResetLearning forgets the decisions, in memory and in the store. The
// servers' switches are settings, not learning, and stay. Adjustments in force
// are lifted.
func (t *HourTuner) ResetLearning(ctx context.Context) error {
	t.evalMu.Lock()
	defer t.evalMu.Unlock()
	if r, ok := t.store.(interface{ ResetHourDecisions(context.Context) error }); ok {
		if err := r.ResetHourDecisions(ctx); err != nil {
			return err
		}
	}
	t.mu.Lock()
	ids := make([]string, 0, len(t.active))
	for id := range t.active {
		ids = append(ids, id)
	}
	t.active = map[string]activeAdj{}
	t.decisions = map[string][]HourDecision{}
	t.models, t.modelAt = map[string]HourModel{}, time.Time{}
	t.mu.Unlock()
	for _, id := range ids {
		t.src.SetHourAdjust(id, HourAdjust{})
	}
	return nil
}

// ServerName is the name of a server, or its id when it is gone.
func (t *HourTuner) ServerName(id string) string {
	if s, ok := t.serverByID(id); ok && s.Name != "" {
		return s.Name
	}
	return id
}
