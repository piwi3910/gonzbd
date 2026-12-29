package plugins

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/notify"
	"github.com/piwi3910/gonzo/internal/outbound"
	"github.com/piwi3910/gonzo/internal/store"
)

// Bounds of the manager.
const (
	// MaxPlugins bounds the plugin directories that are read.
	MaxPlugins = 64
	// DefaultMaxFailures is how many failures in a row switch a plugin off.
	DefaultMaxFailures = 5
	// QueueSize bounds the events waiting for one plugin; one beyond it is dropped.
	QueueSize = 64
	// SyncBudget bounds all synchronous plugins of one hook together, so many
	// plugins cannot hold a job for the sum of their limits.
	SyncBudget = 10 * time.Second
	// asyncCalls is how many invocations of one plugin run at the same time.
	asyncCalls = 2
)

// Options configure a Manager.
type Options struct {
	Store *store.Store
	// Dir is the directory the plugins live in: <config>/plugins.
	Dir  string
	Jobs Jobs
	// Activity records an entry in the activity log; nil drops them.
	Activity func(activity.Event)
	// Proxy is the outbound proxy of the plugins' HTTP.
	Proxy  *outbound.Proxy
	Logger *slog.Logger
	// Version is the running Gonzo version, for min_gonzo.
	Version string
	// MaxFailures overrides DefaultMaxFailures (tests).
	MaxFailures int
	// AllowUnsigned reports whether a package that is not signed by a trusted key may be installed
	// or updated (the allow_unsigned_plugins setting, GONZBD-342). Nil means it may not. Plugins
	// installed earlier are not affected.
	AllowUnsigned func(context.Context) bool
	// Loaders replaces the loader of a kind (tests).
	Loaders map[Kind]Loader
}

// plugin is one plugin directory.
type plugin struct {
	manifest Manifest
	dir      string
	// loadErr is why the manifest or the plugin is unusable; "" when it is fine.
	loadErr string

	logs  *pluginLog
	stats *pluginStats

	mu     sync.Mutex
	state  State
	inst   Instance
	queue  chan queued
	stop   chan struct{}
	sem    chan struct{}
	wg     sync.WaitGroup
	drops  atomic.Int64
	dropAt atomic.Int64
}

// networkRevoked reports whether an admin took the plugin's network access away.
func (p *plugin) networkRevoked() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.state.NetworkRevoked
}

type queued struct{ ev Event }

// Manager owns the plugins: it finds them, switches them on and off, delivers
// events and isolates their failures.
type Manager struct {
	o    Options
	log  *slog.Logger
	repo repo

	mu      sync.RWMutex
	plugins map[string]*plugin
	loaders map[Kind]Loader
	closed  bool

	touchMu sync.Mutex
	touched map[string]time.Time

	inst installer
}

// NewManager returns a Manager. Call Scan to read the plugin directory.
func NewManager(o Options) *Manager {
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	if o.MaxFailures <= 0 {
		o.MaxFailures = DefaultMaxFailures
	}
	m := &Manager{o: o, log: o.Logger, repo: repo{st: o.Store}, plugins: map[string]*plugin{}, touched: map[string]time.Time{},
		loaders: map[Kind]Loader{KindJS: loadJS, KindWasm: loadWasm, KindRemote: loadRemote}}
	for k, l := range o.Loaders {
		m.loaders[k] = l
	}
	m.cleanStaging()
	return m
}

func (m *Manager) activity(e activity.Event) {
	if m.o.Activity != nil {
		m.o.Activity(e)
	}
}

// deny records a refused host call.
func (m *Manager) deny(p *plugin, op string, need Capability) {
	p.logs.add(m, "warn", fmt.Sprintf("refused %s: the plugin did not declare the %q capability", op, need), false)
}

// Scan reads the plugin directory: it adds what is new, replaces a plugin
// whose manifest changed and drops what is gone. Enabled plugins start.
func (m *Manager) Scan(ctx context.Context) error {
	if err := m.repo.pruneJobAdded(ctx); err != nil {
		m.log.Warn("plugins: cannot prune the job.added records", "err", err)
	}
	found := map[string]*plugin{}
	entries, err := os.ReadDir(m.o.Dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("plugins: reading %s: %w", m.o.Dir, err)
	}
	for _, e := range entries {
		if len(found) >= MaxPlugins {
			m.log.Warn("plugins: too many plugin directories, the rest are ignored", "max", MaxPlugins)
			break
		}
		name := e.Name()
		dir := filepath.Join(m.o.Dir, name)
		if st, err := os.Stat(dir); err != nil || !st.IsDir() || !idPattern.MatchString(name) {
			continue
		}
		p := &plugin{dir: dir, logs: newPluginLog(name), stats: &pluginStats{}}
		man, err := LoadManifest(dir)
		if err != nil {
			p.manifest.ID, p.manifest.Name, p.loadErr = name, name, err.Error()
		} else {
			p.manifest = man
			if man.MinGonzo != "" && !VersionAtLeast(m.o.Version, man.MinGonzo) {
				p.loadErr = fmt.Sprintf("needs Gonzo %s or newer, this is %s", man.MinGonzo, m.o.Version)
			}
		}
		found[name] = p
	}

	m.mu.Lock()
	old := m.plugins
	next := map[string]*plugin{}
	var stop []*plugin
	for id, p := range found {
		if o, ok := old[id]; ok && o.loadErr == p.loadErr && reflect.DeepEqual(o.manifest, p.manifest) && o.dir == p.dir {
			next[id] = o // unchanged: keep its instance, queue and log
			continue
		}
		if o, ok := old[id]; ok {
			stop = append(stop, o)
			p.logs, p.stats = o.logs, o.stats
		}
		next[id] = p
	}
	for id, o := range old {
		if _, ok := found[id]; !ok {
			stop = append(stop, o)
		}
	}
	m.plugins = next
	m.mu.Unlock()
	for _, p := range stop {
		m.deactivate(p)
	}
	for _, p := range sortedPlugins(next) {
		if err := m.restore(ctx, p); err != nil {
			m.log.Warn("plugins: restoring state", "plugin", p.manifest.ID, "err", err)
		}
	}
	return nil
}

func sortedPlugins(mp map[string]*plugin) []*plugin {
	out := make([]*plugin, 0, len(mp))
	for _, p := range mp {
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b *plugin) int {
		switch {
		case a.manifest.ID < b.manifest.ID:
			return -1
		case a.manifest.ID > b.manifest.ID:
			return 1
		}
		return 0
	})
	return out
}

func (m *Manager) list() []*plugin {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return sortedPlugins(m.plugins)
}

func (m *Manager) get(id string) *plugin {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.plugins[id]
}

// restore loads the stored state of p and starts it when it was enabled.
func (m *Manager) restore(ctx context.Context, p *plugin) error {
	st, found, err := m.repo.state(ctx, p.manifest.ID)
	if err != nil {
		return err
	}
	p.mu.Lock()
	if p.inst != nil { // an unchanged plugin that is running
		p.mu.Unlock()
		return nil
	}
	if found {
		p.state = st
	}
	want := found && st.Enabled && p.loadErr == ""
	p.mu.Unlock()
	if !want {
		return nil
	}
	if err := m.activate(ctx, p); err != nil {
		m.autoDisable(ctx, p, "could not start: "+err.Error())
	}
	return nil
}

// activate loads p and starts its event worker.
func (m *Manager) activate(ctx context.Context, p *plugin) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.inst != nil {
		return nil
	}
	if p.loadErr != "" {
		return errors.New(p.loadErr)
	}
	load := m.loaders[p.manifest.Kind]
	if load == nil {
		return fmt.Errorf("no runtime for %s plugins", p.manifest.Kind)
	}
	lctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	inst, err := load(lctx, m, p)
	if err != nil {
		return err
	}
	p.inst = inst
	p.queue = make(chan queued, QueueSize)
	p.stop = make(chan struct{})
	p.sem = make(chan struct{}, asyncCalls)
	p.wg.Add(1)
	go m.worker(p, p.queue, p.stop) //nolint:gosec // the worker outlives the request that enabled the plugin
	p.state.Enabled = true
	return nil
}

// deactivate stops p's worker and closes its instance.
func (m *Manager) deactivate(p *plugin) { m.stopPlugin(p, true) }

// stopPlugin is deactivate; wait says whether to wait for the worker, which a
// call made from the worker itself must not.
func (m *Manager) stopPlugin(p *plugin, wait bool) {
	p.mu.Lock()
	inst, stop := p.inst, p.stop
	p.inst, p.queue, p.stop = nil, nil, nil
	p.state.Enabled = false
	p.mu.Unlock()
	if stop != nil {
		close(stop)
	}
	if wait {
		p.wg.Wait()
	}
	if inst != nil {
		_ = inst.Close()
	}
	m.flushStats(p, true)
}

// Close stops every plugin.
func (m *Manager) Close() {
	m.mu.Lock()
	m.closed = true
	ps := sortedPlugins(m.plugins)
	m.mu.Unlock()
	for _, p := range ps {
		m.deactivate(p)
	}
}

// Enable switches a plugin on. A remote plugin gets its credentials the first
// time, and they are returned once.
func (m *Manager) Enable(ctx context.Context, id string) (Info, *Credentials, error) {
	return m.EnableApproved(ctx, id, Requested{})
}

// EnableApproved is Enable for an admin who approved what the plugin asks for. A
// plugin installed through the manager whose manifest now asks for more than was
// approved (its files were replaced by hand) is refused until approve covers it.
func (m *Manager) EnableApproved(ctx context.Context, id string, approve Requested) (Info, *Credentials, error) {
	p := m.get(id)
	if p == nil {
		return Info{}, nil, ErrNotFound
	}
	if p.loadErr != "" {
		return Info{}, nil, fmt.Errorf("%w: %s", ErrUnusable, p.loadErr)
	}
	needs, err := m.approvedFor(ctx, p)
	if err != nil {
		return Info{}, nil, err
	}
	if miss := needs.minus(approve); !miss.empty() {
		return Info{}, nil, fmt.Errorf("%w: %s", ErrApprovalRequired, describeRequested(miss))
	}
	if !needs.empty() {
		if rec, found, rerr := m.repo.install(ctx, id); rerr == nil && found {
			raw, _ := readLimited(filepath.Join(p.dir, ManifestFile), 128<<10)
			rec.Approved = requestedOf(p.manifest, raw)
			_ = m.repo.saveInstall(ctx, id, rec)
		}
	}
	var creds *Credentials
	if p.manifest.Kind == KindRemote {
		if _, ok, err := m.repo.keyInfo(ctx, id); err != nil {
			return Info{}, nil, err
		} else if !ok {
			c, err := m.repo.rotate(ctx, id)
			if err != nil {
				return Info{}, nil, err
			}
			creds = &c
		}
	}
	if err := m.activate(ctx, p); err != nil {
		return Info{}, nil, fmt.Errorf("%w: %s", ErrUnusable, scrub(err.Error()))
	}
	p.mu.Lock()
	p.state.Enabled, p.state.DisabledReason, p.state.Failures, p.state.LastError = true, "", 0, ""
	st := p.state
	p.mu.Unlock()
	if err := m.repo.save(ctx, id, st); err != nil {
		return Info{}, nil, err
	}
	p.logs.add(m, "info", "enabled", false)
	return m.info(ctx, p), creds, nil
}

// ErrNoNetwork is returned when the plugin asks for no network access, so there is nothing to revoke or grant.
var ErrNoNetwork = errors.New("plugins: the plugin does not ask for network access")

// SetNetwork grants the plugin's http capability (granted) or revokes it again. It takes effect
// from the next host call of a running plugin and needs no reinstall. It reports whether
// anything changed.
func (m *Manager) SetNetwork(ctx context.Context, id string, granted bool) (Info, bool, error) {
	p := m.get(id)
	if p == nil {
		return Info{}, false, ErrNotFound
	}
	if !p.manifest.Has(CapHTTP) {
		return Info{}, false, ErrNoNetwork
	}
	p.mu.Lock()
	changed := p.state.NetworkRevoked == granted
	p.state.NetworkRevoked = !granted
	p.mu.Unlock()
	if changed {
		if err := m.repo.setNetworkRevoked(ctx, id, !granted); err != nil {
			p.mu.Lock()
			p.state.NetworkRevoked = granted
			p.mu.Unlock()
			return Info{}, false, err
		}
		if granted {
			p.logs.add(m, "info", "network access granted", false)
		} else {
			p.logs.add(m, "info", "network access revoked", false)
		}
	}
	return m.info(ctx, p), changed, nil
}

// Disable switches a plugin off.
func (m *Manager) Disable(ctx context.Context, id string) (Info, error) {
	p := m.get(id)
	if p == nil {
		return Info{}, ErrNotFound
	}
	m.deactivate(p)
	p.mu.Lock()
	p.state.Enabled, p.state.DisabledReason = false, ""
	st := p.state
	p.mu.Unlock()
	if err := m.repo.save(ctx, id, st); err != nil {
		return Info{}, err
	}
	p.logs.add(m, "info", "disabled", false)
	return m.info(ctx, p), nil
}

// autoDisable switches p off because it keeps failing (or cannot start) and
// says why in its state, its log and the activity log.
func (m *Manager) autoDisable(ctx context.Context, p *plugin, why string) {
	m.stopPlugin(p, false)
	p.mu.Lock()
	p.state.Enabled, p.state.DisabledReason = false, why
	st := p.state
	p.mu.Unlock()
	if err := m.repo.save(context.WithoutCancel(ctx), p.manifest.ID, st); err != nil {
		m.log.Warn("plugins: saving state", "plugin", p.manifest.ID, "err", err)
	}
	p.logs.add(m, "error", "disabled automatically: "+why, false)
	m.activity(activity.Event{Type: "plugin.disabled", Source: activity.SourcePlugin, Level: activity.LevelError,
		Title: "Plugin " + p.manifest.Name + " was switched off", Detail: why, TargetType: "plugin", TargetID: p.manifest.ID})
}

// RotateKey makes new credentials for a remote plugin; they are returned once.
func (m *Manager) RotateKey(ctx context.Context, id string) (Credentials, error) {
	p := m.get(id)
	if p == nil {
		return Credentials{}, ErrNotFound
	}
	if p.manifest.Kind != KindRemote {
		return Credentials{}, fmt.Errorf("%w: only remote plugins have a key", ErrUnusable)
	}
	return m.repo.rotate(ctx, id)
}

// RevokeKey deletes the credentials of a remote plugin.
func (m *Manager) RevokeKey(ctx context.Context, id string) error {
	if m.get(id) == nil {
		return ErrNotFound
	}
	gone, err := m.repo.revokeKey(ctx, id)
	if err == nil && !gone {
		return ErrNotFound
	}
	return err
}

// Logs returns a plugin's log, oldest first.
func (m *Manager) Logs(id string) ([]LogEntry, error) {
	p := m.get(id)
	if p == nil {
		return nil, ErrNotFound
	}
	return p.logs.entries(), nil
}

// Errors of the manager.
var (
	ErrNotFound = errors.New("plugins: no such plugin")
	ErrUnusable = errors.New("plugins: the plugin cannot be used")
)

// ---- delivery ----

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (m *Manager) active(hook string) []*plugin {
	var out []*plugin
	for _, p := range m.list() {
		p.mu.Lock()
		ok := p.inst != nil && p.manifest.Has(CapEvents) && p.manifest.Subscribed(hook)
		p.mu.Unlock()
		if ok {
			out = append(out, p)
		}
	}
	return out
}

// invoke runs one call of p: it recovers a panic, enforces the plugin's time
// limit (with a grace after it, so a plugin that ignores it cannot hold the
// caller), and records the outcome: a failure is logged and counted, and
// failures in a row switch the plugin off.
func (m *Manager) invoke(ctx context.Context, p *plugin, ev Event) (*Reply, error) {
	p.mu.Lock()
	inst, sem := p.inst, p.sem
	p.mu.Unlock()
	if inst == nil {
		return nil, errors.New("the plugin is not running")
	}
	select {
	case sem <- struct{}{}:
		defer func() { <-sem }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	cctx, cancel := context.WithTimeout(ctx, time.Duration(p.manifest.Timeout())*time.Millisecond)
	defer cancel()
	h := &Host{m: m, p: p, hook: ev.Type}
	if ev.Type == HookBeforePublish {
		h.files, _ = ctx.Value(stagingKey{}).(string)
	}
	began := time.Now()
	type result struct {
		reply *Reply
		err   error
	}
	ch := make(chan result, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				ch <- result{err: fmt.Errorf("the plugin panicked: %v", r)}
			}
		}()
		r, err := inst.Handle(cctx, h, ev)
		ch <- result{r, err}
	}()
	var res result
	select {
	case res = <-ch:
	case <-cctx.Done():
		t := time.NewTimer(graceAfterDeadline)
		select {
		case res = <-ch:
			t.Stop()
		case <-t.C:
			res = result{err: ErrAbandoned}
		}
	}
	if res.err == nil && errors.Is(cctx.Err(), context.DeadlineExceeded) {
		// A reply that came after the deadline does not count: the job went on without it.
		res = result{err: &LimitError{What: "time", Detail: "the reply came after the time limit"}}
	}
	if res.err == nil && res.reply != nil && !res.reply.Change.Empty() {
		if !ev.Reply {
			res.reply = nil // an event that cannot be changed: the reply is ignored
		}
	}
	if res.err == nil && res.reply != nil && len(res.reply.Store) > 0 {
		if ev.Reply {
			res.err = h.applyStore(ctx, res.reply.Store)
		}
		res.reply.Store = nil
	}
	m.ensureStats(ctx, p)
	if p.stats.add(time.Since(began), res.err != nil, h.mem.Load()) {
		m.flushStats(p, false)
	}
	m.record(ctx, p, ev.Type, res.err)
	if res.err != nil {
		return nil, res.err
	}
	return res.reply, nil
}

type stagingKey struct{}

// WithStagingDir returns a context under which the plugins of postprocess.before_publish
// may use the "files" capability on dir: the job's staging folder, the tree that is
// about to be published.
func WithStagingDir(ctx context.Context, dir string) context.Context {
	return context.WithValue(ctx, stagingKey{}, dir)
}

// applyStore writes the Store of a reply to the plugin's storage.
func (h *Host) applyStore(ctx context.Context, store map[string]string) error {
	if !h.p.manifest.Has(CapKV) {
		h.m.deny(h.p, "store", CapKV)
		return herr(CodeDenied, "a reply's store needs the %q capability, which this plugin did not declare", CapKV)
	}
	if len(store) > MaxReplyStore {
		return herr(CodeLimit, "a reply stores at most %d keys", MaxReplyStore)
	}
	keys := make([]string, 0, len(store))
	for k := range store {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		v := store[k]
		if !validKVKey(k) || strings.HasPrefix(k, SettingsPrefix) || strings.Index(k, ".") < 1 || strings.HasSuffix(k, ".") {
			return herr(CodeBadRequest, "store key %q must have a prefix (\"tags.<id>\"), 1 to %d characters without control characters, and not start with %q", k, MaxKVKeyBytes, SettingsPrefix)
		}
		if len(v) > MaxKVValueBytes || !utf8.ValidString(v) {
			return herr(CodeLimit, "a value is text of at most %d bytes", MaxKVValueBytes)
		}
	}
	for _, k := range keys {
		if err := h.m.repo.kvSetRecent(ctx, h.p.manifest.ID, k, store[k]); err != nil {
			return err
		}
	}
	return nil
}

// record counts the outcome of a call.
func (m *Manager) record(ctx context.Context, p *plugin, hook string, err error) {
	now := time.Now()
	p.mu.Lock()
	p.state.LastCallAt = now
	var save bool
	var disable string
	if err == nil {
		save = p.state.Failures > 0
		p.state.Failures = 0
	} else {
		p.state.Failures++
		p.state.LastError = scrub(err.Error())
		save = true
		if p.state.Failures >= m.o.MaxFailures && p.inst != nil {
			disable = fmt.Sprintf("%d failures in a row, the last at %s: %s", p.state.Failures, hook, p.state.LastError)
		}
	}
	st := p.state
	p.mu.Unlock()
	if err != nil {
		p.logs.add(m, "error", "skipped "+hook+": "+scrub(err.Error()), false)
	}
	if disable != "" {
		m.autoDisable(ctx, p, disable)
		return
	}
	if save {
		if serr := m.repo.save(context.WithoutCancel(ctx), p.manifest.ID, st); serr != nil {
			m.log.Warn("plugins: saving state", "plugin", p.manifest.ID, "err", serr)
		}
	}
}

// RunSync runs a synchronous hook for j: each subscribed plugin in turn, and
// the changes they reply with are applied. A plugin that errors, times out or
// crashes is skipped: the job goes on unchanged by it. A plugin that fails the
// job stops the rest, and its reason is returned (at job.added the job is
// already failed; at postprocess.before_publish the caller fails it).
func (m *Manager) RunSync(ctx context.Context, hook string, j JobInfo) (failReason string) {
	if !Synchronous(hook) {
		return ""
	}
	ps := m.active(hook)
	if len(ps) == 0 {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, SyncBudget)
	defer cancel()
	for _, p := range ps {
		if ctx.Err() != nil {
			return ""
		}
		ev := Event{ID: newID(), Type: hook, At: time.Now().UTC().Format(time.RFC3339), Job: &j, Reply: true}
		reply, err := m.invoke(ctx, p, ev)
		if err != nil || reply == nil || reply.Change.Empty() {
			continue
		}
		h := &Host{m: m, p: p, hook: hook}
		reason, aerr := h.applyChange(ctx, j.ID, reply.Change)
		if aerr != nil {
			m.record(ctx, p, hook, aerr)
			continue
		}
		if reply.Change.Fail != nil {
			p.logs.add(m, "info", "failed job "+j.ID+" at "+hook+": "+*reply.Change.Fail, false)
			if reason == "" {
				reason = *reply.Change.Fail
			}
			return reason
		}
		if cur, gerr := m.o.Jobs.Get(ctx, j.ID); gerr == nil {
			j = cur // the next plugin sees the job as it is now
		}
	}
	return ""
}

// JobAdded runs the job.added hook at most once per job, ever: the claim is
// stored, so a job started again after a restart does not fire it again. If the
// claim cannot be stored the hook is skipped (and logged) rather than risk a
// second run.
//
// The claim is the gate in front of a dispatch, so when a plugin is going to
// get the hook it is stored and durable before the hook runs and the caller
// waits for it (a crash after the plugin was called must not call it again).
// When no plugin subscribes there is nothing to dispatch and no answer is
// needed, so the claim only rides the next batch of the store's writer.
func (m *Manager) JobAdded(ctx context.Context, j JobInfo) (failReason string) {
	if len(m.active(HookJobAdded)) == 0 {
		if err := m.repo.claimJobAddedLazy(ctx, j.ID); err != nil {
			m.log.Warn("plugin: cannot record the job.added hook", "job", j.ID, "err", err)
		}
		return ""
	}
	first, err := m.repo.claimJobAdded(ctx, j.ID)
	if err != nil {
		m.log.Error("plugin: cannot record the job.added hook, skipping it", "job", j.ID, "err", err)
		return ""
	}
	if !first {
		return ""
	}
	return m.RunSync(ctx, HookJobAdded, j)
}

// Notify is an activity listener: it queues the events plugins subscribed to.
// It never blocks and does no I/O on the caller's goroutine.
func (m *Manager) Notify(e activity.Event) {
	key := notify.EventKey(e.Type)
	if key == "" {
		return
	}
	for _, p := range m.active(key) {
		ev := Event{ID: newID(), Type: key, At: e.At.UTC().Format(time.RFC3339), Level: e.Level, Title: e.Title, Detail: e.Detail}
		if e.TargetType == "job" && e.TargetID != "" {
			ev.Job = &JobInfo{ID: e.TargetID}
		}
		m.enqueue(p, ev)
	}
}

func (m *Manager) enqueue(p *plugin, ev Event) {
	p.mu.Lock()
	q := p.queue
	p.mu.Unlock()
	if q == nil {
		return
	}
	select {
	case q <- queued{ev}:
	default:
		p.drops.Add(1)
		now := time.Now().Unix()
		if last := p.dropAt.Load(); now-last >= 10 && p.dropAt.CompareAndSwap(last, now) {
			p.logs.add(m, "warn", fmt.Sprintf("the plugin is too slow: %d events were dropped", p.drops.Swap(0)), false)
		}
	}
}

// worker delivers the queued events of one plugin, one after the other, so a
// slow plugin delays only itself.
func (m *Manager) worker(p *plugin, q <-chan queued, stop <-chan struct{}) {
	defer p.wg.Done()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		select {
		case <-stop:
			cancel()
		case <-ctx.Done():
		}
	}()
	for {
		select {
		case <-stop:
			return
		case it := <-q:
			ev := it.ev
			if ev.Job != nil && m.o.Jobs != nil {
				if j, err := m.o.Jobs.Get(ctx, ev.Job.ID); err == nil {
					ev.Job = &j
				}
			}
			_, _ = m.invoke(ctx, p, ev)
		}
	}
}

// ---- information ----

// Info describes a plugin for the API.
type Info struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	Version      string          `json:"version"`
	Description  string          `json:"description,omitempty"`
	Kind         Kind            `json:"kind"`
	Entry        string          `json:"entry,omitempty"`
	Capabilities []Capability    `json:"capabilities"`
	Hooks        []string        `json:"hooks"`
	Hosts        []string        `json:"hosts"`
	MinGonzo     string          `json:"min_gonzo,omitempty"`
	Limits       Limits          `json:"limits"`
	Settings     json.RawMessage `json:"settings,omitempty"`
	// UI is what the plugin adds to the interface.
	UI *UI `json:"ui,omitempty"`
	// State is "enabled", "disabled" or "unusable" (the manifest is invalid or
	// the plugin needs a newer Gonzo).
	State   string `json:"state"`
	Enabled bool   `json:"enabled"`
	// DisabledReason says why a plugin that was running is off: it failed too often.
	DisabledReason string `json:"disabled_reason,omitempty"`
	// Error is why the plugin is unusable.
	Error      string    `json:"error,omitempty"`
	Failures   int       `json:"failures"`
	LastError  string    `json:"last_error,omitempty"`
	LastCallAt time.Time `json:"last_call_at,omitzero"`
	Key        *KeyInfo  `json:"key,omitempty"`
	// UISlots lists the interface slots the plugin declares, as kind:id.
	UISlots []string `json:"ui_slots"`
	// Install says where the plugin came from; nil for a folder put there by hand.
	Install *InstallRecord `json:"install,omitempty"`
	// ApprovalNeeded is what the manifest asks for beyond what was approved at install.
	ApprovalNeeded *Requested `json:"approval_needed,omitempty"`
	// Stats is the resource use, set by Get.
	Stats *Stats `json:"stats,omitempty"`
	// Network is the plugin's network access: what it asks for, whether an admin lets it, and the
	// allow-list of hosts. Nil when the plugin asks for none (no http capability).
	Network *NetworkInfo `json:"network,omitempty"`
}

// NetworkInfo is the network grant of a plugin (GONZBD-342).
type NetworkInfo struct {
	// Granted is false once an admin revoked the http capability; its host calls are refused.
	Granted bool `json:"granted"`
	// Hosts is the allow-list the manifest declares: the only hosts a granted plugin can reach.
	Hosts []string `json:"hosts"`
}

func (m *Manager) info(ctx context.Context, p *plugin) Info {
	p.mu.Lock()
	st := p.state
	running := p.inst != nil
	p.mu.Unlock()
	man := p.manifest
	i := Info{
		ID: man.ID, Name: man.Name, Version: man.Version, Description: man.Description, Kind: man.Kind, Entry: man.Entry,
		Capabilities: nonNil(man.Capabilities), Hooks: nonNil(man.Hooks), Hosts: nonNil(man.Hosts), MinGonzo: man.MinGonzo,
		Limits: Limits{TimeoutMS: man.Timeout(), MemoryMB: man.MemoryMB()}, Settings: man.Settings, UI: man.UI,
		State: "disabled", Enabled: running, DisabledReason: st.DisabledReason, Error: p.loadErr, Failures: st.Failures,
		LastError: st.LastError, LastCallAt: st.LastCallAt,
	}
	if man.Has(CapHTTP) {
		i.Network = &NetworkInfo{Granted: !st.NetworkRevoked, Hosts: nonNil(man.Hosts)}
	}
	switch {
	case p.loadErr != "":
		i.State = "unusable"
	case running:
		i.State = "enabled"
	}
	if man.Kind == KindRemote {
		if k, ok, err := m.repo.keyInfo(ctx, man.ID); err == nil && ok {
			i.Key = &k
		}
	}
	raw, _ := readLimited(filepath.Join(p.dir, ManifestFile), 128<<10)
	i.UISlots = uiSlots(raw)
	if rec, ok, err := m.repo.install(ctx, man.ID); err == nil && ok {
		rec.SourceURL = redactURL(rec.SourceURL) // it can carry a token
		i.Install = &rec
		if need := requestedOf(man, raw).minus(rec.Approved); !need.empty() {
			i.ApprovalNeeded = &need
		}
	}
	return i
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// List describes every plugin, by id.
func (m *Manager) List(ctx context.Context) []Info {
	ps := m.list()
	out := make([]Info, len(ps))
	for i, p := range ps {
		out[i] = m.info(ctx, p)
	}
	return out
}

// Get describes one plugin.
func (m *Manager) Get(ctx context.Context, id string) (Info, error) {
	p := m.get(id)
	if p == nil {
		return Info{}, ErrNotFound
	}
	i := m.info(ctx, p)
	u := m.usage(ctx, p)
	i.Stats = &u
	return i, nil
}

// IdentifyPluginKey is the lookup the authentication layer makes for a bearer
// value that starts with KeyPrefix. scope is "read" for a plugin with the
// job.read capability and "write" for one with job.write; a plugin with
// neither, or one that is switched off, has no key that works.
func (m *Manager) IdentifyPluginKey(ctx context.Context, secret string) (id, name, prefix, scope string, ok bool, err error) {
	pid, err := m.repo.byKeyHash(ctx, secret)
	if err != nil || pid == "" {
		return "", "", "", "", false, err
	}
	p := m.get(pid)
	if p == nil {
		return "", "", "", "", false, nil
	}
	p.mu.Lock()
	running := p.inst != nil
	p.mu.Unlock()
	if !running {
		return "", "", "", "", false, nil
	}
	switch {
	case p.manifest.Has(CapJobWrite):
		scope = "write"
	case p.manifest.Has(CapJobRead):
		scope = "read"
	default:
		return "", "", "", "", false, nil
	}
	if k, found, kerr := m.repo.keyInfo(ctx, pid); kerr == nil && found {
		prefix = k.Prefix
	}
	m.touchMu.Lock()
	due := time.Since(m.touched[pid]) > time.Minute
	if due {
		m.touched[pid] = time.Now()
	}
	m.touchMu.Unlock()
	if due {
		m.repo.touchKey(context.WithoutCancel(ctx), pid)
	}
	return pid, p.manifest.Name, prefix, scope, true, nil
}
