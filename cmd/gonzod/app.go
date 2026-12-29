package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	openapi "github.com/piwi3910/gonzo/api"
	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/api"
	"github.com/piwi3910/gonzo/internal/apikeys"
	"github.com/piwi3910/gonzo/internal/apispec"
	"github.com/piwi3910/gonzo/internal/auth"
	"github.com/piwi3910/gonzo/internal/backup"
	"github.com/piwi3910/gonzo/internal/backup/remote"
	"github.com/piwi3910/gonzo/internal/buildinfo"
	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/clientimport"
	"github.com/piwi3910/gonzo/internal/clients"
	"github.com/piwi3910/gonzo/internal/config"
	"github.com/piwi3910/gonzo/internal/crossretry"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/diagnose"
	"github.com/piwi3910/gonzo/internal/directunpack"
	"github.com/piwi3910/gonzo/internal/dl"
	"github.com/piwi3910/gonzo/internal/dscp"
	"github.com/piwi3910/gonzo/internal/engine"
	"github.com/piwi3910/gonzo/internal/events"
	"github.com/piwi3910/gonzo/internal/forecast"
	"github.com/piwi3910/gonzo/internal/hardlink"
	"github.com/piwi3910/gonzo/internal/httpdl"
	"github.com/piwi3910/gonzo/internal/httpserver"
	"github.com/piwi3910/gonzo/internal/indexers"
	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/integrations"
	"github.com/piwi3910/gonzo/internal/integrations/mqtt"
	"github.com/piwi3910/gonzo/internal/jdimport"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/linespeed"
	"github.com/piwi3910/gonzo/internal/membudget"
	"github.com/piwi3910/gonzo/internal/metrics"
	"github.com/piwi3910/gonzo/internal/metrics/collect"
	"github.com/piwi3910/gonzo/internal/netdns"
	"github.com/piwi3910/gonzo/internal/nntp"
	"github.com/piwi3910/gonzo/internal/notify"
	"github.com/piwi3910/gonzo/internal/nzbgetimport"
	"github.com/piwi3910/gonzo/internal/outbound"
	"github.com/piwi3910/gonzo/internal/owner"
	"github.com/piwi3910/gonzo/internal/par2state"
	"github.com/piwi3910/gonzo/internal/passwordsrc"
	"github.com/piwi3910/gonzo/internal/plugins"
	"github.com/piwi3910/gonzo/internal/postproc"
	"github.com/piwi3910/gonzo/internal/privdrop"
	"github.com/piwi3910/gonzo/internal/qbitapi"
	"github.com/piwi3910/gonzo/internal/qbitimport"
	"github.com/piwi3910/gonzo/internal/queuepolicy"
	"github.com/piwi3910/gonzo/internal/queuestate"
	"github.com/piwi3910/gonzo/internal/remotedl"
	"github.com/piwi3910/gonzo/internal/retention"
	"github.com/piwi3910/gonzo/internal/rss"
	"github.com/piwi3910/gonzo/internal/sabapi"
	"github.com/piwi3910/gonzo/internal/sabimport"
	"github.com/piwi3910/gonzo/internal/schedule"
	"github.com/piwi3910/gonzo/internal/seeding"
	"github.com/piwi3910/gonzo/internal/servers"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/sorting"
	"github.com/piwi3910/gonzo/internal/stages"
	"github.com/piwi3910/gonzo/internal/stats"
	"github.com/piwi3910/gonzo/internal/storage"
	"github.com/piwi3910/gonzo/internal/store"
	"github.com/piwi3910/gonzo/internal/stream"
	"github.com/piwi3910/gonzo/internal/syshealth"
	"github.com/piwi3910/gonzo/internal/timedstatus"
	"github.com/piwi3910/gonzo/internal/torrentdl"
	"github.com/piwi3910/gonzo/internal/torrentnet"
	"github.com/piwi3910/gonzo/internal/transmissionimport"
	"github.com/piwi3910/gonzo/internal/tuning"
	"github.com/piwi3910/gonzo/internal/unimported"
	"github.com/piwi3910/gonzo/internal/unwanted"
	"github.com/piwi3910/gonzo/internal/update"
	"github.com/piwi3910/gonzo/internal/worker"
)

// reconcileHook, when set by a test, runs after startup reconciliation and
// before readiness turns true.
var reconcileHook func(context.Context)

// workerOptionsHook, when set by a test, adjusts the worker supervisor
// options (for example to re-exec the test binary as Gonzo).
var workerOptionsHook func(*worker.Options)

// stageOptionsHook, when set by a test, adjusts the post-processing stages
// (publish failure injection, direct-unpack stand-ins).
var stageOptionsHook func(*stages.Options)

// pipelineOptionsHook, when set by a test, adjusts the pipeline options (a
// short retry backoff).
var pipelineOptionsHook func(*postproc.Options)

// debridOptionsHook, when set by a test, adjusts the debrid manager's options (the address of a
// fake service).
var debridOptionsHook func(*debrid.Options)

// startedHook, when set by a test, runs at the end of start (for example to
// run a long worker task under the supervisor).
var startedHook func(*app)

// engineOptionsHook, when set (by a test or by the faulttest build tag, see
// faulttest.go), adjusts the engine options.
var engineOptionsHook func(*engine.Options)

// app is the assembled set of components behind `gonzod serve`.
type app struct {
	health    *syshealth.Service
	engine    *engine.Engine
	servers   *servers.Manager
	bus       *events.Bus
	pipe      *postproc.Pipeline
	du        *directunpack.Manager
	links     *hardlink.Manager
	intake    *intake.Service
	httpDL    *httpdl.Downloader    // web file downloads (GONZBD-224)
	remoteDL  *remotedl.Downloader  // remote file downloads (GONZBD-226)
	torrentDL *torrentdl.Downloader // BitTorrent downloads (GONZBD-228)
	plugins   *plugins.Manager      // GONZBD-197
	diag      *diagnose.Runner      // GONZBD-83
	tuner     *tuning.Tuner         // adaptive connection tuning (GONZBD-77..79)
	etuner    *tuning.EndpointTuner // endpoint order tuning (GONZBD-247)
	htuner    *tuning.HourTuner     // provider bad hours (GONZBD-243)
	wg        sync.WaitGroup
	sup       *worker.Supervisor
	folders   *storage.Folders   // live storage settings (GONZBD-153)
	srv       *httpserver.Server // for tests that list the registered routes (GONZBD-214)
	quota     *quotaParts        // the download allowance of each user (GONZBD-242)

	// Shutdown handles (see shutdown): the watcher and the engine stop
	// before the rest of the app, so intake closes first and the engine's
	// final checkpoint happens before workers are cancelled.
	watchStop context.CancelFunc
	engStop   context.CancelFunc
	engDone   chan struct{}

	ctx    context.Context
	logger *slog.Logger
	jobs   *job.Repo
	inc    string
}

// processRetries bounds how often process re-runs a pipeline that stopped on
// a store error; processRetryWait is the base of the wait between runs.
const processRetries = 8

var processRetryWait = 2 * time.Second

// process runs post-processing of a job in the background; shutdown waits
// for it (wait). When the pipeline stops on an error that is not a
// cancellation (the database was locked or busy, say), the job would sit in
// its current state until the next restart, so the run is repeated after a
// backoff; the pipeline resumes at the job's recorded state.
func (a *app) process(id string) {
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		var err error
		for attempt := 1; ; attempt++ {
			err = a.pipe.Process(a.ctx, id)
			if err == nil || ctxErr(err) == nil || errors.Is(err, postproc.ErrBusy) || errors.Is(err, postproc.ErrWrongState) {
				break
			}
			a.logger.Error("post-processing stopped", "job", id, "err", err, "attempt", attempt)
			if attempt >= processRetries {
				break
			}
			select {
			case <-a.ctx.Done():
				err = a.ctx.Err()
			case <-time.After(processRetryWait << min(attempt-1, 4)):
				continue
			}
			break
		}
		if !errors.Is(err, postproc.ErrBusy) && a.du != nil {
			// The pipeline has used (or discarded) the direct-unpack result.
			a.du.Release(id)
		}
	}()
}

// reprocess re-runs post-processing of a failed job from the files it kept.
func (a *app) reprocess(ctx context.Context, id string) error {
	dir, err := a.folders.JobDir(id) // the folder the job's files are in
	if err != nil {
		return err
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return api.ErrNoRetainedData
	}
	// The run that failed the job registers until it returns, a moment after
	// the job shows as failed: starting before it is gone would find the
	// pipeline busy and leave the job in verifying with nothing running it.
	if err := a.pipe.WaitStopped(ctx, id); err != nil {
		return err
	}
	// A failed job re-enters the pipeline at its first stage.
	if err := a.jobs.Transition(ctx, id, job.Verifying, ""); err != nil {
		return err
	}
	a.process(id)
	return nil
}

// controller adapts the engine and the post-processing pipeline to
// api.Controller.
type controller struct {
	*engine.Engine
	pipe *postproc.Pipeline
	du   *directunpack.Manager
	// links removes the early output links of a job that is cancelled.
	links *hardlink.Manager
}

func (c *controller) PausePostProcessing(paused bool) { c.pipe.SetPaused(paused) }

// Cancel stops post-processing workers first so no worker still reads the
// files when the engine deletes them.
func (c *controller) Cancel(ctx context.Context, jobID string, deleteData bool) error {
	if err := c.stopWorkers(ctx, jobID); err != nil {
		return err
	}
	return c.Engine.Cancel(ctx, jobID, deleteData)
}

// stopPostProcessing cancels the job's post-processing run and its direct
// unpack, which waits for their workers to end; it does not wait for the run.
func (c *controller) stopPostProcessing(jobID string) {
	c.pipe.Cancel(jobID)
	c.links.Discard(jobID)
	if c.du != nil {
		c.du.Cancel(jobID) // unblocks a stage waiting for direct unpack, too
	}
}

// stopWorkers cancels the job's post-processing and direct unpack and waits
// until their worker process groups are gone (SIGTERM, SIGKILL after the grace
// period), so nothing still reads or writes the job's files when they are
// removed and no worker outlives the job.
func (c *controller) stopWorkers(ctx context.Context, jobID string) error {
	c.stopPostProcessing(jobID)
	if err := c.pipe.CancelAndWait(ctx, jobID); err != nil {
		return fmt.Errorf("waiting for the workers of %s to stop: %w", jobID, err)
	}
	return nil
}

// Discard is Cancel for a job a bulk cancel already moved to cancelled: it
// stops the post-processing workers, then removes what the job left.
func (c *controller) Discard(ctx context.Context, jobID string, deleteData bool) error {
	if err := c.stopWorkers(ctx, jobID); err != nil {
		return err
	}
	return c.Engine.Discard(ctx, jobID, deleteData)
}

// accountLimiters hands out one nntp.AccountLimiter per provider account so
// server entries on the same account share its connection allowance.
type accountLimiters struct {
	mu sync.Mutex
	m  map[string]*nntp.AccountLimiter
	// faults lets the endpoint sets of all servers see a fault of this machine.
	faults *nntp.FaultGroup
}

// get returns the limiter of the server's account, creating it on first use,
// or nil for a server without an account.
func (a *accountLimiters) get(s servers.Server) *nntp.AccountLimiter {
	if s.AccountID == "" || s.AccountMaxConns < 1 {
		return nil
	}
	return a.set(s.AccountID, s.AccountMaxConns)
}

// set makes the allowance of account id n connections for every pool that
// already shares it, and returns its limiter.
func (a *accountLimiters) set(id string, n int) *nntp.AccountLimiter {
	a.mu.Lock()
	defer a.mu.Unlock()
	l, ok := a.m[id]
	if !ok {
		l = nntp.NewAccountLimiter(n)
		a.m[id] = l
		return l
	}
	l.SetMax(n)
	return l
}

// stopper closes a fetcher and stops what runs beside it.
type stopper struct {
	io.Closer
	stop context.CancelFunc
}

func (s stopper) Close() error {
	s.stop()
	return s.Closer.Close()
}

// newEndpointSet builds the fetcher of a server with several endpoints
// (GONZBD-247): one pool per endpoint inside the server's one connection
// ceiling, and the probes of the endpoints that are down.
func newEndpointSet(s servers.Server, acc *accountLimiters, logger *slog.Logger, onEvent func(servers.Server, nntp.EndpointEvent)) (dl.Fetcher, int, io.Closer) {
	depth := max(1, s.PipelineDepth)
	eps := make([]nntp.Endpoint, 0, len(s.Endpoints))
	for _, e := range s.Endpoints {
		eps = append(eps, nntp.Endpoint{ID: e.ID, Label: e.Label, Host: e.Host, Port: e.Port, TLS: e.TLS})
	}
	set := nntp.NewEndpointSet(nntp.EndpointOptions{
		Base: nntp.Config{
			Username: s.Username, Password: s.Password,
			IPVersion: s.IPNumber(), Proxy: s.EffectiveProxy,
			DialTimeout: 30 * time.Second, IOTimeout: 60 * time.Second,
		},
		Endpoints: eps, MaxConns: s.MaxConns, PipelineDepth: depth, Account: acc.get(s),
		Mode: s.Mode(), DistinctSpools: s.DistinctSpools(), Group: acc.faults,
		Logger:  logger.With("server", s.Name),
		OnEvent: func(ev nntp.EndpointEvent) { onEvent(s, ev) },
	})
	ctx, cancel := context.WithCancel(context.Background())
	go set.Run(ctx)
	return set, s.MaxConns * depth, stopper{Closer: set, stop: cancel}
}

// newFetcher builds the production fetcher for a server: an nntp.Pool, or an
// nntp.EndpointSet for a server with several endpoints.
func newFetcher(acc *accountLimiters, logger *slog.Logger, onEvent func(servers.Server, nntp.EndpointEvent)) func(servers.Server) (dl.Fetcher, int, io.Closer) {
	return func(s servers.Server) (dl.Fetcher, int, io.Closer) {
		if len(s.Endpoints) > 1 {
			return newEndpointSet(s, acc, logger, onEvent)
		}
		depth := max(1, s.PipelineDepth)
		p := nntp.NewPool(nntp.Config{
			Host: s.Host, Port: s.Port, TLS: s.TLS,
			Username: s.Username, Password: s.Password,
			IPVersion: s.IPNumber(), Proxy: s.EffectiveProxy, // GONZBD-183
			DialTimeout: 30 * time.Second, IOTimeout: 60 * time.Second,
		}, nntp.PoolOptions{
			MaxConns: s.MaxConns, PipelineDepth: depth, Account: acc.get(s),
			Logger: logger.With("server", s.Name),
		})
		return p, s.MaxConns * depth, p
	}
}

// start builds every component on the open store, registers routes and the
// auth middleware on srv, reconciles interrupted work and starts the
// background loops. It returns once the app may report ready.
func start(ctx context.Context, cfg config.Config, st *store.Store, srv *httpserver.Server, logger *slog.Logger) (*app, error) {
	stageCounts := stats.NewStageCounts(st, nil, logger) // GONZBD-159
	// BEGIN storage settings (GONZBD-153): the environment gives the initial
	// folders and thresholds, what was saved in Settings wins over it.
	folders := storage.NewFolders(storage.Settings{
		IncompleteDir: cfg.IncompleteDir, CompleteDir: cfg.CompleteDir,
		MinFreeBytes: cfg.MinFreeIncomplete, MinFreeCompleteBytes: cfg.MinFreeComplete,
		UnimportedAfterMinutes: storage.DefaultUnimportedAfterMinutes,
	})
	storageSvc := storage.NewService(st, folders)
	legacyFloor := int64(0) // the scheduler's low-disk threshold from before the two were one setting
	if ov, err := schedule.NewRepo(st).Overrides(ctx); err == nil {
		legacyFloor = ov.LowDisk.MinFreeBytes
	}
	if err := storageSvc.Load(ctx, legacyFloor); err != nil {
		return nil, err
	}
	publishOwnership := storage.PublishOptions{
		// The engine records the download files it fsynced at its checkpoints;
		// publishing them does not fsync them a second time.
		Durable:       storage.NewDurableSet(),
		OnCrossDevice: stageCounts.CrossDevice,
		Ownership:     func() *storage.Ownership { return folders.Ownership(privdrop.CanChown()) },
		OnOwnership: func(r storage.OwnershipResult) {
			if r.OwnerSkipped != "" {
				logger.Warn("published files keep their owner", "reason", r.OwnerSkipped)
			}
		},
	}
	// END storage settings
	for _, d := range []string{folders.Incomplete(), folders.Complete()} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			return nil, fmt.Errorf("create %s: %w", d, err)
		}
	}
	jobs := job.NewRepo(st)
	// BEGIN queue order (GONZBD-157)
	lineSpeedMoved := func(linespeed.Figure) {} // set once the scheduler exists
	lineSpeed, lerr := linespeed.New(ctx, linespeed.Options{
		Repo:     linespeed.NewRepo(st),
		OnChange: func(f linespeed.Figure) { lineSpeedMoved(f) },
	})
	if lerr != nil {
		return nil, fmt.Errorf("load the line speed: %w", lerr)
	}
	qPolicy := queuepolicy.NewRepo(st)
	qOrder := newQueueOrder(qPolicy, lineSpeed)
	jobs.SetPlacement(qOrder.placement)
	// END queue order
	sets := settings.New(st)
	protocols := newProtocolSwitch(sets) // GONZBD-308: a protocol the user switched off takes no new job
	jobs.SetGate(sets.ProtocolGate)
	// GONZBD-289: the container environment names the torrent port
	sets.FixTorrentListenPort(cfg.TorrentPort)
	catRepo := categories.NewRepo(st) // GONZBD-137: shared by intake, the engine and direct unpack
	bus := events.NewBus(500 * time.Millisecond)
	// BEGIN metrics (GONZBD-81, -82, -84)
	tele := newTelemetry(bus)
	tele.stages = stageCounts
	// The chart history of the last 24 hours comes back before the sampler starts; the downtime stays a gap.
	tele.series = &metrics.SeriesStore{St: st, Log: logger}
	if lerr := tele.series.Load(ctx, tele.sampler.Series, time.Now()); lerr != nil {
		logger.Warn("the chart history could not be loaded", "err", lerr)
	}
	var err error
	if tele.access, err = metrics.NewAccess(ctx, sets, cfg.MetricsEnabled); err != nil { // GONZBD-150
		return nil, fmt.Errorf("load the metrics settings: %w", err)
	}
	// END metrics
	limiters := &accountLimiters{m: map[string]*nntp.AccountLimiter{}, faults: nntp.NewFaultGroup()}
	// GONZBD-183: the global SOCKS5 proxy for news server connections.
	newsProxy := &outbound.NewsProxy{}
	if v, _, err := sets.Get(ctx, settings.KeyNewsProxy); err == nil && v != "" {
		if err := newsProxy.Set(v); err != nil {
			logger.Warn("ignoring the stored news server proxy", "err", err)
		}
	}
	// GONZBD-343: the DNS servers of outbound connections; unset means the system resolver. Set before
	// anything dials.
	netdns.Default.OnFailure = func(server, code string) {
		logger.Warn("a configured DNS server is failing; the next one is tried", "server", server, "code", code)
	}
	if v, _, err := sets.Get(ctx, settings.KeyDNSServers); err == nil && v != "" {
		var list []string
		err := json.Unmarshal([]byte(v), &list)
		if err == nil {
			err = netdns.Default.Set(list)
		}
		if err != nil {
			logger.Warn("ignoring the stored DNS servers", "err", err)
		}
	}
	// GONZBD-344: the IPv6 mode of outbound connections; unset means enabled.
	if v, _, err := sets.Get(ctx, settings.KeyIPv6Mode); err == nil && v != "" {
		if m, err := netdns.ParseIPv6Mode(v); err == nil {
			netdns.Default.SetIPv6(m)
		} else {
			logger.Warn("ignoring the stored IPv6 mode", "err", err)
		}
	}
	// GONZBD-258: DSCP marking per traffic class, off unless an admin turned it on.
	marker := dscp.New(logger)
	if v, _, err := sets.Get(ctx, settings.KeyDSCP); err == nil {
		if c, err := dscp.Unmarshal(v); err != nil {
			logger.Warn("ignoring the stored traffic marking", "err", err)
		} else {
			marker.Set(c)
		}
	}
	nntp.SetDefaultControl(marker.Control(dscp.Usenet))
	notify.SetDialControl(marker.Control(dscp.API))
	srv.OnAccept(func(c net.Conn) { marker.Mark(dscp.Web, c) })
	endpointEvent := func(servers.Server, nntp.EndpointEvent) {} // set once the activity log exists (GONZBD-247)
	mgr := servers.NewManager(servers.NewRepo(st), servers.ManagerOptions{
		NewFetcher:  newFetcher(limiters, logger, func(s servers.Server, ev nntp.EndpointEvent) { endpointEvent(s, ev) }),
		SyncAccount: func(id string, n int) { limiters.set(id, n) },
		Logger:      logger,
		NewsProxy:   newsProxy.Get,
		OnTest:      func(_ servers.Server, r servers.TestResult) { api.NoteServerTested(ctx, sets, r.OK) }, // GONZBD-140
	})
	sabProgress := sabapi.NewProgressTracker() // SABnzbd queue speed/ETA (GONZBD-62)
	// GONZBD-126: the same engine progress feeds the native queue API and the
	// queue.summary event.
	qstate := queuestate.New(queuestate.Options{Jobs: jobs, Settings: sets, Bus: bus})
	qstate.Watch(jobs)
	// BEGIN activity log and notifications (GONZBD-135)
	// GONZBD-345: the live switch of certificate verification for indexers, webhooks and remote sources.
	tlsPolicy := loadTLSPolicy(ctx, sets, logger)
	notify.WebhookTLS = tlsPolicy
	// GONZBD-154: the outbound proxy of URL fetches, webhooks and the update check.
	outProxy := &outbound.Proxy{}
	if v, _, err := sets.Get(ctx, settings.KeyOutboundProxy); err == nil && v != "" {
		if err := outProxy.Set(v); err != nil {
			logger.Warn("ignoring the stored outbound proxy", "err", err)
		}
	}
	actv := newActivity(st, jobs, bus, mgr, qstate, logger, cfg.CompleteDir, outProxy.Func(nil), cfg.PublicURL+cfg.BaseURL)
	updates := update.New(update.Options{
		Settings: sets, Version: buildinfo.Version, Logger: logger,
		Client: &http.Client{Timeout: 15 * time.Second, Transport: &http.Transport{Proxy: outProxy.Func(http.ProxyFromEnvironment), DialContext: netdns.Dial(&net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second})}},
		Notify: func(ctx context.Context, r update.Release) {
			actv.svc.Note(ctx, activity.Event{Type: "update.available", Source: activity.SourceSettings, Level: activity.LevelInfo,
				Title: "Gonzo " + r.Version + " is available", Detail: r.URL})
		},
	})
	// END activity log
	geoDB := openGeo(cfg.GeoDB, logger) // GONZBD-332
	a := &app{bus: bus, servers: mgr, ctx: ctx, logger: logger, jobs: jobs, inc: cfg.IncompleteDir, folders: folders,
		watchStop: func() {}, engStop: func() {}, engDone: make(chan struct{}), srv: srv}
	// GONZBD-350: HTTPS from a certificate authority, off unless an admin turned it on. The service
	// ends with the app context; the challenge answer is mounted only while it is on.
	acmeSvc := newACME(ctx, cfg.StateDir, sets, srv, actv.svc, outProxy.Func(http.ProxyFromEnvironment), logger)
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		<-ctx.Done()
		acmeSvc.Close()
	}()
	var sched *schedule.Scheduler // created below; the closures read it once the app runs
	wo := worker.Options{
		Limits: map[string]int{"repair": cfg.RepairWorkers, "extract": cfg.ExtractWorkers},
		Nice:   cfg.WorkerNice, Logger: logger,
		// GONZBD-145: children started inside the worker-priority window run at
		// its nice value, unless the configured one is already lower priority.
		NiceFunc: func() int {
			if n, ok := sched.WorkerNice(); ok {
				return max(n, cfg.WorkerNice)
			}
			return cfg.WorkerNice
		},
	}
	if workerOptionsHook != nil {
		workerOptionsHook(&wo)
	}
	par2Repo := par2state.NewRepo(st) // shared: the engine's inline report reaches the repair stage through it
	so := stages.Options{
		Jobs: jobs, Store: st, Par2: par2Repo, Supervisor: worker.NewSupervisor(wo),
		IncompleteDir: cfg.IncompleteDir, CompleteDir: cfg.CompleteDir, Folders: folders, Publish: publishOwnership,
		MaxExtractDepth: cfg.MaxExtractDepth, CleanupArchives: cfg.CleanupArchives, Logger: logger,
		Prefs: func(ctx context.Context, j job.Job) stages.Prefs {
			return cleanPrefs(ctx, catRepo, sets, cfg.DirectUnpack, j)
		},
	}
	so.Policy = stagePolicy(catRepo, sets, logger) // GONZBD-174, GONZBD-176
	// GONZBD-229: finished torrents seed from their own folder; the manager exists once the torrent downloader does.
	var seedPtr atomic.Pointer[seeding.Manager]
	var engPtr atomic.Pointer[engine.Engine] // the seeding asks it for the limits of the torrent client
	so.Seeding = seedProxy{&seedPtr}
	sorters := sorting.NewRepo(st) // GONZBD-191
	// The subscribed password lists (GONZBD-235) exist once intake does; the policy reads them through this.
	var pwSvc atomic.Pointer[passwordsrc.Service]
	so.Policy = withSubscribedPasswords(so.Policy, pwSvc.Load, logger)
	so.Sorting = sorters
	// GONZBD-188: verified non-archive files are hard-linked into the output
	// folder while a job downloads, when its category (else the default) says so.
	links := hardlink.New(hardlink.Options{
		Store: st, Folders: folders, Logger: logger,
		Enabled: func(ctx context.Context, j job.Job) bool {
			// A job a sorter takes is placed by the sorter, not into a folder named from the job.
			if sel, _, err := sorters.For(ctx, sorting.Job{Name: j.Name, Category: j.Category, ViaAPI: j.ViaAPI}); err != nil || sel != nil {
				return false
			}
			return hardLinkFor(ctx, catRepo, sets, j)
		},
	})
	a.links = links
	so.Early = links
	jobs.OnChange(links.ObserveJob)
	if stageOptionsHook != nil {
		stageOptionsHook(&so)
	}
	du := directunpack.New(directunpack.Options{
		// Whether a job unpacks early is decided per job (category, else the
		// post-processing default), see OnJobStart.
		Supervisor: so.Supervisor, IncompleteDir: cfg.IncompleteDir, Logger: logger, Enabled: true,
		// 7z and ZIP sets unpack early unless the post-processing setting says no.
		Archives: func() bool { return directUnpackArchivesOn(ctx, sets) },
		// The files its workers fsynced are not fsynced again at publish.
		Durable: publishOwnership.Durable,
	})
	a.du = du
	a.sup = so.Supervisor
	if so.DirectUnpacked == nil {
		so.DirectUnpacked = du.DirectUnpacked
	}
	so.OnProgress = qstate.StageProgress        // GONZBD-141: live verify, repair and extract progress
	plug := &pluginHooks{}                      // GONZBD-197: the manager is made once intake exists
	so.BeforePublish = plug.beforePublish(jobs) // postprocess.before_publish runs on the staged output (GONZBD-200)
	set := stages.New(so)
	po := postproc.Options{
		Jobs: jobs, Store: st, Supervisor: so.Supervisor, Stages: set.Stages(), Finalize: set.Finalize, Logger: logger,
	}
	po.OnStage = tele.onStage // metrics (GONZBD-81)
	// Post-processing starts while the download's final checkpoint still
	// fsyncs; the engine opens the gate when the commit that records it returned.
	po.DurablePending = func(id string) bool { return a.engine != nil && a.engine.DurablePending(id) }
	po.AwaitDurable = func(ctx context.Context, id string) error {
		if a.engine == nil {
			return ctx.Err()
		}
		return a.engine.AwaitDurable(ctx, id)
	}
	if pipelineOptionsHook != nil {
		pipelineOptionsHook(&po)
	}
	a.pipe = postproc.New(po)
	// BEGIN diagnostics benchmark (GONZBD-83)
	diagObs := diagnose.NewObserver()
	a.diag = diagnose.New(diagnose.Options{
		Servers: mgr.Eligible, Articles: diagnose.JobArticles(jobs), Dir: cfg.IncompleteDir,
		Observed: diagObs.Rate, Logger: logger, Context: ctx,
	})
	// END diagnostics benchmark
	// BEGIN provider ranking and completion forecast (GONZBD-204, GONZBD-203)
	providers := stats.NewProviders(stats.ProvidersOptions{
		Store: st, Logger: logger,
		Servers: func() []stats.ProviderServer {
			snaps := mgr.Snapshots()
			out := make([]stats.ProviderServer, 0, len(snaps))
			for _, s := range snaps {
				out = append(out, stats.ProviderServer{ID: s.ID, Name: s.Name, Fallback: s.Fallback, Enabled: s.Enabled})
			}
			return out
		},
	})
	if err := providers.Load(ctx); err != nil {
		logger.Warn("loading what the servers measured", "err", err)
	}
	if on, err := sets.ServerRanking(ctx); err != nil {
		logger.Warn("reading the server ranking setting", "err", err)
	} else {
		providers.SetEnabled(on)
	}
	forecasts := forecast.New(st, nil, logger)
	jobs.OnChange(forecasts.Observe)
	// END provider ranking and completion forecast
	// BEGIN web file downloads (GONZBD-224): through the outbound proxy and its address policy, like every
	// other request Gonzo makes for the user.
	webGuard := outbound.Guard{
		Proxy: outProxy.Func(nil),
		AllowPrivate: func(ctx context.Context) bool {
			if v, ok, err := sets.URLFetchAllowPrivate(ctx); err == nil && ok {
				return v
			}
			return cfg.URLFetchAllowPrivate
		},
	}
	httpDL := httpdl.New(httpdl.Options{
		Store: st, Jobs: jobs, Logger: logger,
		Client: httpdl.ClientOptions{
			Guard:  webGuard,
			Marker: marker,
		},
		PerHost: cachedInt(time.Second, func() int {
			n, _ := sets.HTTPConnsPerHost(ctx)
			return n
		}),
	})
	a.httpDL = httpDL
	// END web file downloads
	// BEGIN debrid services (GONZBD-227): the calls to a service go through the same proxy and address
	// policy; its files are downloaded by httpDL above.
	debridOpts := debrid.Options{
		Accounts:   debrid.NewAccounts(st),
		HTTP:       debrid.NewHTTPClient(webGuard, nil),
		SlotsInUse: jobs.DebridSlotsInUse, // GONZBD-295: an account whose slots are all taken is skipped
	}
	if debridOptionsHook != nil {
		debridOptionsHook(&debridOpts)
	}
	debridMgr := debrid.NewManager(debridOpts)
	// GONZBD-295: the accounts are checked now and then (token, premium days left); a premium that
	// ends within seven days raises one notice.
	debridMonitor := debrid.NewMonitor(debrid.MonitorOptions{Manager: debridMgr, Logger: logger, Notify: debridPremiumNotice(actv.svc)})
	debridCleaner := debrid.NewCleaner(jobs, debridMgr, logger)
	jobs.OnChange(debridCleaner.Observe)
	usenetCleaner := debrid.NewUsenetCleaner(jobs, debridMgr, logger) // GONZBD-296: NZBs sent to TorBox Usenet
	jobs.OnChange(usenetCleaner.Observe)
	// END debrid services
	// BEGIN remote file downloads (GONZBD-226): FTP, FTPS, SFTP, WebDAV and S3, with the clients of the remote
	// backups; S3 and WebDAV go through the outbound proxy.
	remoteSources := remotedl.NewSources(st)
	remoteEnv := func() remote.Env { return remote.Env{Proxy: outProxy.Func(http.ProxyFromEnvironment)} }
	remoteDL := remotedl.New(remotedl.Options{Store: st, Jobs: jobs, Sources: remoteSources, Env: remoteEnv, Logger: logger, Open: remotedl.OpenVia(tlsPolicy)})
	a.remoteDL = remoteDL
	remoteCleaner := remotedl.NewCleaner(remotedl.CleanerOptions{Store: st, Jobs: jobs, Sources: remoteSources, Env: remoteEnv, Logger: logger, Open: remotedl.OpenVia(tlsPolicy)})
	jobs.OnChange(remoteCleaner.Observe) // the remote copy is deleted only once a job is completed, that is published
	// END remote file downloads
	// BEGIN torrents (GONZBD-228): the torrent client starts with the first torrent job and stops with the
	// last; trackers are reached through the outbound proxy and the address policy of web files; the
	// listening port is a setting. The state of the pieces is kept in the state directory.
	// GONZBD-230: torrent traffic can be bound to a network interface (a VPN) or a SOCKS5 proxy; with
	// that path down the client stops and does not start (the kill switch). The default is direct.
	torrentPath := &torrentnet.Resolver{Config: func() torrentnet.Config {
		n, err := sets.TorrentNet(ctx)
		if err != nil { // an unreadable setting must not open the default route
			return torrentnet.Config{Mode: "unreadable settings"}
		}
		return torrentnet.Config{Mode: torrentnet.Mode(n.Mode), Interface: n.Interface, Proxy: n.Proxy}
	}}
	torrentDL := torrentdl.New(torrentdl.Options{
		Jobs: jobs, StateDir: filepath.Join(cfg.StateDir, "torrent"), Logger: logger, UploadPaused: sets.SeedingPausedCached,
		ListenPort: cachedInt(time.Second, func() int {
			n, _ := sets.TorrentListenPort(ctx)
			return n
		}),
		PortMapping: func() bool {
			n, _ := sets.TorrentNet(ctx)
			return n.PortMapping
		},
		Peering: cachedPeering(time.Second, func() torrentdl.Peering {
			p, err := sets.TorrentPeering(ctx)
			if err != nil { // an unreadable setting keeps the defaults
				p = settings.DefaultTorrentPeering()
			}
			return torrentdl.Peering{MaxPeers: p.MaxPeers, Encryption: p.Encryption, DHT: p.DHT, PEX: p.PEX}
		}),
		Path: torrentPath,
		// GONZBD-250: a magnet link added without a choice of files takes every file the unwanted-extension rules do not refuse.
		Unwanted: func(ctx context.Context) func(string) bool {
			r, err := sets.Unwanted(ctx)
			if err != nil || !r.Active() {
				return nil
			}
			return r.UnwantedListed
		},
		// GONZBD-327: the kill switch changing state is one coded activity entry (and so one notification).
		OnPath: func(c torrentdl.PathChange) {
			actv.svc.Note(ctx, notify.KillSwitchEvent(c.Down, c.Code, c.Params))
		},
		Network: torrentdl.Network{
			Control:   webGuard.Control,
			HTTPProxy: webGuard.ProxyFor,
		},
	})
	torrentDL.Start(ctx)
	a.torrentDL = torrentDL
	// GONZBD-251: the limits in force, the alternative speeds and the cap of the global limit applied.
	// The engine reads them each tick; the seeding keeps a cached copy for the torrent client.
	speedLimits := func() engine.SpeedLimits {
		l, err := sets.EffectiveSpeedLimits(ctx)
		if err != nil {
			logger.Warn("reading the speed limits", "err", err)
		}
		return engine.SpeedLimits{Global: l.Global, Usenet: l.Usenet, Direct: l.Direct, HTTP: l.HTTP, Remote: l.Remote, Debrid: l.Debrid, Torrent: l.Torrent, TorrentUp: l.TorrentUp}
	}
	torrentLimit := cachedInt64(time.Second, func() int64 { return speedLimits().Torrent })
	torrentUpLimit := cachedInt64(time.Second, func() int64 { return speedLimits().TorrentUp })
	// BEGIN seeding (GONZBD-229): a finished torrent is published like any job and keeps uploading from its own
	// folder until its category's or the global ratio or seed time limit; the client stays up meanwhile.
	seedMgr := seeding.New(ctx, seeding.Options{
		Jobs: jobs, Torrents: torrentDL, Folders: folders, Logger: logger, Paused: sets.SeedingPausedCached,
		// GONZBD-327: a seed that reached its goal is one coded activity entry (and so one notification).
		OnGoal: func(g seeding.Goal) {
			actv.svc.Note(ctx, notify.SeedingGoalEvent(g.JobID, g.Name, g.Reason, g.Ratio, g.Minutes, g.Uploaded))
		},
		// The upload numbers of a seeding torrent go out on topic "job" with every check (GONZBD-309).
		OnTick: func(j job.Job) {
			p := qstate.View(j).Progress
			p.BytesDone = p.BytesTotal
			bus.Publish("job", j.ID, p)
		},
		Policy: func(ctx context.Context, j job.Job) seeding.Policy {
			g, err := sets.Seeding(ctx)
			if err != nil {
				return seeding.Policy{Enabled: true} // a failed read ends nothing
			}
			c, _ := catRepo.Get(ctx, j.Category)
			return seeding.PolicyFor(g, c)
		},
		Limits: func() torrentdl.Limits {
			return torrentdl.Limits{ClientDown: torrentLimit(), ClientUp: torrentUpLimit()}
		},
	})
	seedPtr.Store(seedMgr)
	a.goRun(logger, "seeding", func() error { seedMgr.Wait(); return nil })
	// END seeding
	// END torrents
	engOpts := engine.Options{
		Torrent: torrentDL, Limits: speedLimits, SeedKeeps: seedMgr.Keeps,
		// A torrent job whose network path is down stays queued instead of taking a slot (GONZBD-230).
		Admitters: []engine.Admitter{engine.NetworkAdmitter(torrentDL.PathDown), engine.ProtocolAdmitter(protocols.Disabled), engine.ProtocolPausedAdmitter(sets.ProtocolsPausedCached)},
		HTTP:      httpDL, Debrid: debridMgr, Remote: remoteDL, OnDebridFailover: debridFailoverNote(actv.svc),
		Jobs: jobs, Store: st, Servers: mgr, Usage: mgr, Articles: providers, Ranking: providers, Events: diagObs.Tee(sabProgress.Tee(qstate.Tee(bus))), Logger: logger,
		IncompleteDir: cfg.IncompleteDir, CompleteDir: cfg.CompleteDir, Folders: folders, Publish: publishOwnership,
		MinFreeIncomplete: cfg.MinFreeIncomplete, MinFreeComplete: cfg.MinFreeComplete,
		SmallFirst: qOrder.smallBytes, // GONZBD-157
		// GONZBD-178: hold jobs whose newest article is younger than the delay.
		PropagationDelay: func() time.Duration {
			n, err := sets.PropagationDelay(ctx)
			if err != nil {
				return 0
			}
			return time.Duration(n) * time.Minute
		},
		// Jobs downloaded at once; the engine also starts the next job when
		// connections sit idle (spill.go).
		MaxJobs: func() int {
			n, err := sets.ActiveJobs(ctx)
			if err != nil {
				return settings.DefaultActiveJobs
			}
			return n
		},
		// Jobs of one protocol downloaded at once, on top of the number above (GONZBD-307).
		// The queue list asks for every queued job, so the caps are read once a second at most.
		MaxJobsByKind: cachedCaps(time.Second, func() map[job.Kind]int {
			m, err := sets.ActiveJobsByProtocol(ctx)
			if err != nil {
				return nil
			}
			return m
		}),
		// Fail a job early when its missing articles exceed what PAR2 can repair.
		FailHopeless: func() bool {
			on, err := sets.FailHopelessJobs(ctx)
			return err != nil || on
		},
		MemoryBudget:          cfg.MemoryBudget,
		FsyncLag:              fsyncLag(cfg.FsyncLag.Std()),
		PostProcessReconciles: true,
		// The pipeline publishes; the engine only hands the job over.
		OnDownloaded: func(_ context.Context, id string) {
			du.JobDone(id)
			a.process(id)
		},
		BeforeStart: func(ctx context.Context, j job.Job) (job.Job, bool) { return plug.beforeStart(ctx, jobs, j) }, // GONZBD-197
		OnJobStart: func(j job.Job, files []string) {
			if j.PostProcess < categories.PPUnpack {
				return // the job's category does not extract, so nothing unpacks early
			}
			if !directUnpackFor(ctx, catRepo, sets, cfg.DirectUnpack, j) {
				return
			}
			pw := j.Password
			if pw == "" {
				_, pw = job.SplitNamePassword(j.Name)
			}
			du.StartJob(j.ID, files, pw)
		},
		// The last volume of a 7z or ZIP set holds its index: it is fetched first
		// when the job unpacks early (engine lastfirst.go).
		ArchiveLastFirst: func(j job.Job) bool {
			return j.PostProcess >= categories.PPUnpack && directUnpackFor(ctx, catRepo, sets, cfg.DirectUnpack, j) && directUnpackArchivesOn(ctx, sets)
		},
		OnFileComplete: du.FileComplete,
		Par2Names:      du,
		OnFileVerified: func(j job.Job, path, name string) { links.Link(j, path, name) },
		OnMissing: func(ctx context.Context, id string, total int, by map[string]int) {
			if err := jobs.RecordMissing(ctx, id, total, by); err != nil {
				logger.Warn("recording missing articles", "job", id, "err", err)
			}
		},
		Par2State:        par2Repo,
		CategoryPolicies: categoryPolicies(catRepo), // GONZBD-137
		// GONZBD-145: no new job starts while the incomplete or the complete
		// folder is below the scheduler's free-space threshold.
		StartFloor: func() int64 { return sched.DiskFloor() },
		OnStartHold: func(held bool, reason string) {
			if held {
				actv.svc.Emit(activity.Event{
					Type: "storage.low_disk", Source: activity.SourceStorage, Level: activity.LevelWarn,
					Title: "Low disk space: new downloads wait", Detail: reason,
				})
				return
			}
			actv.svc.Emit(activity.Event{
				Type: "storage.low_disk_over", Source: activity.SourceStorage, Level: activity.LevelInfo,
				Title: "Free space is back: new downloads start",
			})
		},
	}
	// GONZBD-242, GONZBD-253: the allowance of a user, and the fair order between users.
	quotas, qerr := newQuota(ctx, st, jobs, actv.disp.JobHeld, logger)
	if qerr != nil {
		return nil, fmt.Errorf("load the user allowances: %w", qerr)
	}
	quotas.engineOptions(&engOpts, qOrder.fairOrder)
	// GONZBD-296: a category's NZBs go to TorBox Usenet when the own servers lack articles, or always.
	engOpts.TorboxUsenet = torboxPolicy(catRepo, debridMgr)
	engOpts.OnTorboxFallback = func(id string) { du.Cancel(id) }
	if engineOptionsHook != nil {
		engineOptionsHook(&engOpts)
	}
	eng := engine.New(engOpts)
	engPtr.Store(eng)
	a.engine = eng
	// A job entering the queue starts at once, not at the next scheduler tick.
	jobs.OnChange(func(j job.Job) {
		if j.State == job.Queued {
			eng.Wake()
		}
	})
	quotas.bind(eng)
	a.quota = quotas
	qstate.SetHold(eng.DownloadHold) // GONZBD-179
	mgr.SetHealthSource(func(id string) (servers.Health, bool) {
		for _, h := range eng.ServerHealth() {
			if h.ID == id {
				return servers.Health{Down: h.Down, Failures: h.Failures, Since: h.Since, NextRetry: h.NextRetry, LastError: h.LastError, Skipped: h.Skipped}, true
			}
		}
		return servers.Health{}, false
	}) // GONZBD-113
	// BEGIN adaptive tuning (GONZBD-77, -78, -79)
	// Configured connection counts are ceilings; the tuner decides actual use.
	// Total slots stay within the memory budget (1 MiB per slot, ADR-12).
	a.tuner = tuning.New(mgr.TuningSource(), func() tuning.Pressure {
		p := eng.Pressure()
		return tuning.Pressure{Paused: p.Paused, Queued: p.Queued, BandwidthLimit: p.BandwidthLimit,
			MemoryBudget: p.MemoryBudget, WriteBacklog: p.WriteBacklog,
			StallNanos: p.StallNanos, LimitWaitNanos: p.LimitWaitNanos, RunEvents: p.RunEvents}
	}, tuning.NewRepo(st), tuning.Config{MaxSlots: int(eng.Pressure().MemoryBudget >> 20), Logger: logger,
		// A cold start begins at the ceiling: a download lasts seconds to minutes,
		// and a ramp from 4 connections spent the first seconds of it below the
		// speed the server allows. The tuner trims what the goodput does not need.
		Start: math.MaxInt32,
		// One event per lowered server and window, never per article (GONZBD-159).
		OnLowered: func(l tuning.Lowered) { bus.Publish("tuner", l.ServerID, l) },
		// A back-off names the reply that caused it.
		ReplyHint: mgr.Replies().TopError})
	if err := a.tuner.Load(ctx); err != nil {
		return nil, fmt.Errorf("load tuning state: %w", err)
	}
	mgr.SetTuner(a.tuner)
	// END adaptive tuning
	// BEGIN memory budget (GONZBD-259)
	// memory_budget 0 sizes the buffer budget from the requests in flight and
	// the memory limit; a set value stays fixed.
	budgetCtl := startBudget(cfg.MemoryBudget, eng, a.tuner, budgetInputs(eng, mgr.Snapshots, membudget.DefaultCgroupRoot, membudget.Physical))
	if budgetCtl != nil {
		mgr.SetOnReload(budgetCtl.Poke)
	}
	// END memory budget
	// BEGIN server endpoints (GONZBD-247)
	// A server's endpoints going down or coming back, and the tuner moving one
	// to the front, are activity entries: one per transition, never per article.
	endpointEvent = func(s servers.Server, ev nntp.EndpointEvent) { actv.endpointEvent(s, ev) }
	a.etuner = tuning.NewEndpointTuner(mgr.EndpointSource(), tuning.NewRepo(st), tuning.EndpointConfig{
		Logger: logger,
		OnDecision: func(sv tuning.EndpointServer, d tuning.EndpointDecision) {
			actv.endpointDecision(sv, d)
			bus.Publish("tuner", sv.ID, d)
		},
	})
	if err := a.etuner.Load(ctx); err != nil {
		return nil, fmt.Errorf("load endpoint tuning state: %w", err)
	}
	mgr.SetEndpointTuner(a.etuner)
	// END server endpoints
	ctl := &controller{Engine: eng, pipe: a.pipe, du: du, links: links}
	if err := applySettings(ctx, sets, ctl); err != nil {
		return nil, err
	}
	// BEGIN schedules (GONZBD-90)
	// The scheduler drives the raw controller; manual changes from the API,
	// the UI and the SABnzbd API go through the wrapper, which tells the
	// scheduler to hold off until the next boundary.
	// Whatever changes the pause switch records the queue's pause or resume
	// with its reason (GONZBD-212); a change is recorded once.
	queueChanged := func(ctx context.Context) {
		publishStatus(ctx, sets, bus)
		actv.svc.ObserveQueue(ctx)
	}
	sched = schedule.New(schedule.Options{
		Repo: schedule.NewRepo(st), Apply: ctl, Settings: sets, Logger: logger,
		Floor:     storageSvc,            // GONZBD-153: the low-disk threshold is the Storage pane's "Pause intake below"
		LineSpeed: lineSpeed.BytesPerSec, // GONZBD-157: a percent limit is a share of it
		Servers:   servers.Toggle{Repo: servers.NewRepo(st), Manager: mgr},
		OnServer: func(id, ruleID string, enabled bool) {
			bus.Publish("servers", id, map[string]any{"event": "server_toggled", "server_id": id, "rule_id": ruleID, "enabled": enabled})
		},
		Scopes:    scopeAdapter{eng: eng, pipe: a.pipe}, // GONZBD-144
		Protocols: jobs,                                 // GONZBD-321: a pause or resume rule with a protocol as target
		OnProtocols: func(ctx context.Context) {
			queueChanged(ctx)
			publishStatus(ctx, sets, bus)
		},
		OnSeeding: func(ctx context.Context) { publishStatus(ctx, sets, bus) }, // GONZBD-322
		OnScopes: func(schedule.Scopes) {
			// What holds a queued job changed: clients look at the queue again.
			bus.Publish("schedule", "scopes", map[string]string{"event": "scopes_changed"})
		},
		OnVacationEnded: func(ctx context.Context, until string) { // GONZBD-145
			actv.svc.Note(ctx, activity.Event{
				Type: "schedule.vacation_ended", Source: activity.SourceScheduler, Level: activity.LevelInfo,
				Title: "Vacation mode ended", Detail: "it ran through " + until + "; the schedule is back in charge",
			})
			queueChanged(ctx)
			bus.Publish("schedule", "vacation", map[string]string{"event": "vacation_ended"})
		},
		OnApplied: queueChanged,
		RefreshPasswords: func(ctx context.Context) { // GONZBD-235
			if svc := pwSvc.Load(); svc != nil {
				_, _ = svc.RefreshAll(ctx)
			}
		},
		OnEvent: func(e schedule.Event) {
			bus.Publish("schedule", e.Rule.ID, map[string]any{
				"event": e.Kind, "rule_id": e.Rule.ID, "name": e.Rule.Name,
				"action": e.Rule.Action, "dimension": e.Dimension, "at": e.At.UTC(),
			})
		},
	})
	lineSpeedMoved = func(f linespeed.Figure) {
		publishLineSpeed(ctx, sets, lineSpeed, ctl, bus, f)
		sched.LineSpeedChanged()
	}
	if err := sched.LoadOverrides(ctx); err != nil {
		return nil, fmt.Errorf("load scheduler overrides: %w", err)
	}
	actv.svc.SetQueueState(queueStateOf(sets, sched))
	mctl := &manualController{controller: ctl, sched: sched, changed: actv.svc.ObserveQueue}
	// A timed pause or limit (GONZBD-126) ends through the raw controller: it
	// is not a manual change the schedule has to hold off for.
	timer := timedstatus.New(timedstatus.Options{
		Settings: sets, Apply: ctl, Logger: logger,
		ResumeProtocols: func(ctx context.Context, kinds []job.Kind) error {
			_, err := jobs.ResumeProtocolRuns(ctx, kinds)
			return err
		},
		OnExpired: func(ctx context.Context, kind string) {
			if kind == "protocol_pause" {
				queueChanged(ctx)
				publishStatus(ctx, sets, bus)
				return
			}
			// Precedence is manual > timed > rule: with the timed change over,
			// the rule in force for that switch takes over again.
			if kind == "pause" {
				sched.Reapply(schedule.DimDownloads)
			} else {
				sched.Reapply(schedule.DimBandwidth)
			}
			queueChanged(ctx)
			bus.Publish("schedule", "timed", map[string]string{"event": kind + "_expired"})
		},
	})
	// END schedules

	// ---- intake: categories, URL fetching, watched folder, duplicates ----
	debridRules := debrid.NewRules(sets)                  // GONZBD-294: the rules live in the settings, so every backup holds them
	var checkOnIntake func(job.Job)                       // set once the native API exists (GONZBD-137)
	var recordCache func(context.Context, string, string) // set once the statistics exist (GONZBD-325)
	a.intake = intake.New(intake.Options{
		Jobs: jobs, Categories: catRepo, CompleteDir: cfg.CompleteDir, Folders: folders, Logger: logger, Context: ctx,
		Owners:         owner.NewCategories(st), // GONZBD-241: the categories each user may use
		DebridAccounts: debridMgr.Accounts(),    // GONZBD-227
		DebridCache:    debridMgr,               // GONZBD-293: ask the service whether a torrent is cached
		OnRoute:        routeActivity(actv.svc), // GONZBD-293
		OnCacheCheck: func(ctx context.Context, account, state string) { // GONZBD-325: the cache hit rate
			if recordCache != nil {
				recordCache(ctx, account, state)
			}
		},
		DebridPicker:    debridMgr,          // GONZBD-295
		DebridRules:     debridRules,        // GONZBD-294: routing rules
		TorrentPathDown: torrentDL.PathDown, // GONZBD-294: a torrent step is skipped while the kill switch holds
		Remote:          remoteSources,      // GONZBD-226: pasted remote addresses map onto saved sources
		TLSPolicy:       tlsPolicy,          // GONZBD-345: certificate checks off for chosen classes, per target
		IndexerHost:     indexerHostOf(st),  // GONZBD-345
		Torrents:        true,               // GONZBD-228
		// GONZBD-250: a torrent that comes without a choice of files leaves out what the unwanted-extension
		// rules refuse, and a magnet link whose list was fetched in the add dialog is not fetched again.
		UnwantedRules: func(ctx context.Context) unwanted.Rules { r, _ := sets.Unwanted(ctx); return r },
		TorrentMeta:   torrentDL.CachedMetadata,
		OnStored: func(j job.Job) {
			if checkOnIntake != nil {
				checkOnIntake(j)
			}
		},
		Proxy:  outProxy.Func(nil), // GONZBD-154
		Marker: marker,             // GONZBD-258
		// GONZBD-186: an archive of NZBs is read by an extract worker, never in this process.
		ArchiveExtract: a.extractNZBArchive,
		TempDir:        cfg.TempDir,
		DuplicateAction: func(ctx context.Context) string { // GONZBD-181
			v, _ := sets.DuplicateAction(ctx)
			return v
		},
		AllowPrivate: func(ctx context.Context) bool {
			if v, ok, err := sets.URLFetchAllowPrivate(ctx); err == nil && ok {
				return v
			}
			return cfg.URLFetchAllowPrivate
		},
	})
	// ---- end intake ----
	// BEGIN rss (GONZBD-190)
	rssSvc := rss.New(rss.Options{
		Repo: rss.NewRepo(st), Source: a.intake, Logger: logger,
		OnEvent: func(e rss.Event) {
			actv.svc.Emit(activity.Event{Type: e.Type, Source: activity.SourceRSS, Level: e.Level, Title: e.Title, Detail: e.Detail,
				TargetType: "rss_feed", TargetID: e.FeedID})
		},
	})
	// END rss
	// BEGIN password lists (GONZBD-235): they read through the intake service, so the outbound proxy and the address policy apply
	pwSources := passwordsrc.New(passwordsrc.Options{
		Repo: passwordsrc.NewRepo(st), Fetcher: a.intake, Settings: sets, ConfigDir: cfg.StateDir, Jobs: jobs, Logger: logger,
		Reprocess: func(ctx context.Context, id string) error {
			err := a.reprocess(ctx, id)
			if errors.Is(err, api.ErrNoRetainedData) {
				return passwordsrc.ErrNoFiles
			}
			return err
		},
		OnEvent: func(e passwordsrc.Event) {
			actv.svc.Emit(activity.Event{Type: e.Type, Source: activity.SourceSettings, Level: e.Level, Title: e.Title, Detail: e.Detail,
				TargetType: "password_source", TargetID: e.SourceID})
		},
	})
	pwSvc.Store(pwSources)
	// END password lists
	// BEGIN indexers (GONZBD-201, GONZBD-202): they read through the intake service, so the outbound proxy and the address policy apply
	indexerSvc := indexers.New(indexers.Options{Repo: indexers.NewRepo(st), Fetcher: a.intake, Logger: logger,
		Debrid:         indexerDebrid{mgr: debridMgr, intake: a.intake}, // GONZBD-317: cached marks in search
		Prowlarrs:      api.ProwlarrConfigs(integrations.NewRepo(st)),   // GONZBD-245
		OnProwlarrSync: api.RecordProwlarrSync(integrations.NewRepo(st), bus.Publish)})
	// END indexers

	// BEGIN cross-protocol retry (GONZBD-319): a job that failed for good is looked for in another protocol
	crossAttempts := crossretry.NewAttempts(st)
	crossFinder := &crossretry.Finder{
		Eligible: &crossretry.Service{KV: sets, Jobs: jobs, Categories: catRepo},
		Attempts: crossAttempts, Search: indexerSvc, Intake: a.intake, Log: logger,
		OnAttempt:   crossRetryActivity(actv.svc), // GONZBD-320
		StartPaused: func(ctx context.Context) bool { v, err := sets.StartPausedDefault(ctx); return err == nil && v },
	}
	jobs.OnChange(crossFinder.Observe)
	// END cross-protocol retry

	// BEGIN plugins (GONZBD-197)
	pluginMgr := plugins.NewManager(plugins.Options{
		Store: st, Dir: filepath.Join(cfg.StateDir, "plugins"), Jobs: pluginJobs{jobs: jobs, intake: a.intake},
		Activity: actv.svc.Emit, Proxy: outProxy, Logger: logger, Version: buildinfo.Version,
		AllowUnsigned: func(ctx context.Context) bool { ok, _ := sets.AllowUnsignedPlugins(ctx); return ok }, // GONZBD-342
	})
	plug.m.Store(pluginMgr)
	actv.svc.OnRecord(pluginMgr.Notify)
	if err := pluginMgr.Scan(ctx); err != nil {
		logger.Warn("plugins: reading the plugins folder", "err", err)
	}
	a.plugins = pluginMgr
	// END plugins
	keys := apikeys.NewRepo(st)
	authSvc := auth.New(st, auth.Options{
		PluginKeys: pluginMgr,
		BasePath:   cfg.BaseURL, Logger: logger, SecureCookie: cfg.SecureCookie, TrustedOrigins: cfg.TrustedOrigins,
		PublicURL:     cfg.PublicURL, // GONZBD-138
		OnSignIn:      actv.onSignIn, // GONZBD-135
		OnPasskey:     actv.onPasskey,
		OnIdleTimeout: actv.onIdleTimeout, // GONZBD-147
		// GONZBD-214: personal tokens and per-app keys on /api/v1, limited per credential and audited.
		Keys: keys, RatePerSecond: float64(cfg.APIRate), RateBurst: cfg.APIBurst,
		OnAPICall: actv.onAPICall, OnToken: actv.onToken,
	})
	authSvc.Routes(srv)
	actv.disp.SetActionIssuer(authSvc)    // GONZBD-239: the buttons on push notifications
	bus.SetGuard(authSvc.SessionValid, 0) // GONZBD-138: a revoked session ends its event stream
	a.diag.Routes(srv)                    // GONZBD-83
	mgr.Routes(srv)
	// BEGIN settings panes (GONZBD-137)
	watchCtl := intake.NewWatchController(ctx, a.intake, logger)
	watchCtl.OnRefused = func(file string, taken int, refused []intake.Refusal) { // GONZBD-186
		names := make([]string, len(refused))
		for i, r := range refused {
			names[i] = r.Filename
		}
		actv.svc.Emit(activity.Event{Type: "watch.archive_refused", Source: activity.SourceJob, Level: activity.LevelWarn,
			Title:  fmt.Sprintf("%s: %d of its NZBs were refused as duplicates", file, len(refused)),
			Detail: fmt.Sprintf("%d added; refused: %s", taken, strings.Join(names, ", "))})
	}
	watchCtl.OnRejected = func(file, reason string) { // GONZBD-291
		actv.svc.Emit(activity.Event{Type: "watch.file_rejected", Source: activity.SourceJob, Level: activity.LevelWarn,
			Title: file + ": not taken from the watched folder", Detail: reason})
	}
	a.watchStop = watchCtl.Stop
	defaultBackupDir := filepath.Join(cfg.StateDir, "backups")
	backupKey, err := backup.LoadOrCreateKey(cfg.StateDir) // GONZBD-161
	if err != nil {
		return nil, err
	}
	backups, err := backup.NewService(backup.ServiceOptions{
		Store: st, Dir: defaultBackupDir, DefaultDir: defaultBackupDir, AppVersion: buildinfo.Version, TempDir: cfg.TempDir, Logger: logger, Key: backupKey,
		PluginsDir: filepath.Join(cfg.StateDir, backup.PluginsDir), // GONZBD-199: backups carry the plugin files
		// The nightly backup's clock follows the zone set in Settings (the
		// chosen one, or the host's); until one is set it is the process's.
		Now: func() time.Time {
			now := time.Now()
			if loc, ok := schedule.NewRepo(st).Explicit(context.Background()); ok {
				return now.In(loc)
			}
			return now
		},
		BeforeRestore: a.restoreHook(ctl, sets, watchCtl, cfg.WatchDir, logger),
		// A backup folder inside these would be taken for downloaded data.
		Protected: func() []string { return []string{folders.Incomplete(), folders.Complete()} },
	})
	if err != nil {
		return nil, err
	}
	// The folder chosen in Settings (GONZBD-156). One that no longer works,
	// an unmounted volume say, must not stop Gonzo: the default is used and
	// the setting is left for the admin to fix.
	if sched, err := sets.BackupSchedule(ctx); err == nil && sched.Folder != "" {
		if err := backups.SetDir(sched.Folder); err != nil {
			logger.Warn("the backup folder in Settings is not usable, using the default", "folder", sched.Folder, "err", err)
		}
	}
	// GONZBD-213: backups copied to remote destinations, in the background.
	destRepo := backup.NewDestinations(st)
	uploader := backup.NewUploader(backup.UploaderOptions{
		Service: backups, Dests: destRepo, Logger: logger,
		// HTTP destinations (S3, WebDAV) honour the outbound proxy; SFTP, FTP and SMB connect directly.
		Env:    func() remote.Env { return remote.Env{Proxy: outProxy.Func(http.ProxyFromEnvironment)} },
		Report: func(ctx context.Context, r backup.Report) { noteBackupUpload(ctx, actv.svc, r) },
	})
	backups.SetOnCreated(func(backup.Item) { uploader.Kick() })
	clientSeen := clients.New(st)
	// END settings panes
	// BEGIN sabimport (GONZBD-66, -67, -68; GONZBD-336)
	// One hub serves /api/v1/import/{client}/...; each client registers its
	// engine (SABnzbd here, the others one parser each).
	importHub := clientimport.NewHub(logger)
	sabImporter := sabimport.New(sabimport.Options{
		Store: st, CompleteDir: cfg.CompleteDir, IncompleteDir: cfg.IncompleteDir, Folders: folders, Logger: logger,
		OnChange: mgr.Reload,
		BackupFirst: func(ctx context.Context) (string, error) {
			it, err := backups.Create(ctx, backup.KindBeforeImport)
			return it.Name, err
		},
	})
	importHub.Register(sabimport.Client, sabImporter.Engine())
	// qBittorrent (GONZBD-337): one parser on the shared flow.
	_, portFixed := sets.TorrentListenPortFixed()
	importHub.Register(qbitimport.Client, clientimport.NewFlow(qbitimport.New(), clientimport.Options{
		Store: st, Folders: folders, Logger: logger, OnChange: mgr.Reload, TorrentPortFixed: portFixed,
		BackupFirst: func(ctx context.Context) (string, error) {
			it, err := backups.Create(ctx, backup.KindBeforeImport)
			return it.Name, err
		},
	}))
	// NZBGet (GONZBD-338): nzbget.conf, one parser on the shared flow.
	importHub.Register(nzbgetimport.Client, clientimport.NewFlow(nzbgetimport.New(), clientimport.Options{
		Store: st, Folders: folders, Logger: logger, OnChange: mgr.Reload,
		BackupFirst: func(ctx context.Context) (string, error) {
			it, err := backups.Create(ctx, backup.KindBeforeImport)
			return it.Name, err
		},
	}))
	// JDownloader (GONZBD-340): the cfg files, one parser on the shared flow.
	importHub.Register(jdimport.Client, clientimport.NewFlow(jdimport.New(), clientimport.Options{
		Store: st, Folders: folders, Logger: logger, OnChange: mgr.Reload,
		BackupFirst: func(ctx context.Context) (string, error) {
			it, err := backups.Create(ctx, backup.KindBeforeImport)
			return it.Name, err
		},
	}))
	// Transmission (GONZBD-339): one parser on the shared flow; its alternative
	// speed schedule is added to the scheduler's rules.
	importHub.Register(transmissionimport.Client, clientimport.NewFlow(transmissionimport.New(), clientimport.Options{
		Store: st, Folders: folders, Logger: logger, OnChange: mgr.Reload, TorrentPortFixed: portFixed,
		OnSchedule: sched.Reload,
		BackupFirst: func(ctx context.Context) (string, error) {
			it, err := backups.Create(ctx, backup.KindBeforeImport)
			return it.Name, err
		},
	}))
	sabImporter.Routes(srv) // /api/v1/import/sabnzbd/*, documented on its own
	importHub.Routes(srv)   // /api/v1/import/{client}/*
	// END sabimport
	backupHandler := &backup.Handler{Store: st, AppVersion: buildinfo.Version, TempDir: cfg.TempDir, Logger: logger, Key: backupKey}
	backupHandler.Routes(srv)
	// BEGIN statistics (GONZBD-133)
	statsSvc, err := newStats(ctx, st, jobs, mgr, tele, a.protocolBytes, a.protocolUploads, logger)
	if err != nil {
		return nil, err
	}
	recordCache = func(ctx context.Context, account, state string) {
		if err := statsSvc.RecordDebridCache(ctx, account, state); err != nil {
			logger.Warn("stats: debrid cache check not recorded", "err", err)
		}
	}
	// END statistics
	// BEGIN provider hours (GONZBD-243)
	// A server's bad hours are learned from the hourly statistics, in the
	// scheduler's zone, and acted on through the servers' routing. Each start
	// and end is an activity entry with the numbers behind it.
	a.htuner = tuning.NewHourTuner(hourSource{mgr: mgr, stats: statsSvc}, tuning.NewRepo(st), tuning.HourConfig{
		Logger: logger, Zone: sched.Location,
		OnDecision: func(sv tuning.HourServer, d tuning.HourDecision) { actv.hourDecision(sv, d) },
	})
	if err := a.htuner.Load(ctx); err != nil {
		return nil, fmt.Errorf("load provider hours: %w", err)
	}
	// END provider hours
	health, speedTests := newSysHealth(ctx, cfg, folders, mgr, sets, catRepo, destRepo, lineSpeed, jobs, eng, outProxy, limiters, httpDL, remoteDL) // GONZBD-195, GONZBD-349
	a.health = health
	streamSvc := stream.New(stream.Options{
		Live: eng, Jobs: jobs, Store: st, Logger: logger, // GONZBD-205
		JobDir:   folders.JobDir,
		Unpacked: du.Finished,
	})
	// GONZBD-261: finished output no app picked up. The apps that import jobs poll their own
	// category, so a category a key named lately has a consumer.
	unimp := unimported.New(unimported.Options{
		Store: st,
		After: func() time.Duration { return time.Duration(folders.Get().UnimportedAfterMinutes) * time.Minute },
		Notes: actv.svc,
		Resolve: func(ctx context.Context, name string) (string, bool) {
			list, err := catRepo.List(ctx)
			if err != nil {
				return "", false
			}
			c, ok := categories.Resolve(list, name)
			if !ok || c.Name == categories.Default {
				return "", false
			}
			return c.Name, true
		},
	})
	remoteWatch := remotedl.NewWatcher(remotedl.WatcherOptions{
		Store: st, Sources: remoteSources, Env: remoteEnv, Logger: logger, Open: remotedl.OpenVia(tlsPolicy),
		Submit: func(ctx context.Context, it remotedl.WatchItem) error {
			_, err := a.intake.Submit(ctx, intake.Submission{
				Kind: intake.SubmitRemote, Category: it.Category, Client: "remote watch",
				Remote: &intake.RemoteRef{SourceID: it.Source.ID, Path: it.Path, DeleteRemote: it.DeleteRemote, Item: it.Item},
			})
			var dup *intake.ErrDuplicate
			if errors.As(err, &dup) {
				return remotedl.ErrAlreadyAdded
			}
			return err
		},
	})
	nativeAPI := api.New(api.Options{
		HTTPSites: httpDL.Sites(), HTTP: httpDL, Debrid: debridMgr, DebridRules: debridRules, RemoteSources: remoteSources, RemoteEnv: remoteEnv, Torrent: torrentDL, Seeding: seedMgr,
		Profiling: cfg.ProfilingEnabled,
		Stream:    streamSvc, StreamSigner: authSvc.StreamSigner(), PushActions: authSvc,
		Health: health, SpeedTests: speedTests, Plugins: pluginMgr,
		// Preferences are per signed-in user (GONZBD-140, GONZBD-138); a request
		// without a session (an API key) reads and writes the global row.
		PrefsUser: func(r *http.Request) string {
			if u, ok := auth.FromContext(r.Context()); ok {
				return "user:" + strconv.FormatInt(u.ID, 10)
			}
			return ""
		},
		Activity: actv.svc, Logs: currentLogRing(), Notify: actv.disp, Integrations: actv.ints, // GONZBD-135, GONZBD-211
		Backups: backups, BackupDestinations: destRepo, BackupUploader: uploader, RevealGuard: authSvc.RequireSession, Clients: clientSeen, Watch: watchCtl, ConfigWatchDir: cfg.WatchDir, DirectUnpackDefault: cfg.DirectUnpack,
		Stats: statsSvc, Providers: providers, Forecasts: forecasts,
		// GONZBD-155: "Forget server statistics" also clears the servers' counters and what the tuner learned.
		StatsResetters: []api.StatsResetter{api.ResetFunc(mgr.ResetCounters), api.ResetFunc(a.tuner.ResetLearning), api.ResetFunc(a.etuner.ResetLearning), api.ResetFunc(a.htuner.ResetLearning), api.ResetFunc(providers.Reset)},
		// GONZBD-154: the General, Network and About panes.
		Runtime: api.Runtime{Listen: cfg.Listen, BaseURL: cfg.BaseURL, PublicURL: cfg.PublicURL,
			TrustedProxies: cfg.TrustedProxies, Provisioned: cfg.Provisioned},
		OutboundProxy: outProxy, Updates: updates, Geo: geoDB,
		TLSPolicy: tlsPolicy,                          // GONZBD-345
		NewsProxy: newsProxy, OnNewsProxy: mgr.Reload, // GONZBD-183
		DNS:         netdns.Default,                // GONZBD-343
		DSCP:        marker,                        // GONZBD-258
		ACME:        acmeSvc,                       // GONZBD-350
		QueuePolicy: qPolicy, LineSpeed: lineSpeed, // GONZBD-157
		Quota:      quotas.tracker, // GONZBD-242
		RSS:        rssSvc,         // GONZBD-190
		Indexers:   indexerSvc,     // GONZBD-201
		CrossRetry: crossAttempts,  // GONZBD-319
		Jobs:       jobs, Control: mctl, Bus: bus, Settings: sets, Logger: logger, Reprocess: a.reprocess, RetryPlan: eng.RetryPlan, StageLogs: a.pipe.AttemptLogs, Intake: a.intake,
		Passwords:   pwSources, // GONZBD-235
		CompleteDir: cfg.CompleteDir, IncompleteDir: cfg.IncompleteDir, Folders: folders, Storage: storageSvc, Unimported: unimp,
		Schedule: sched, Hours: a.htuner, StorageDirs: storageDirs(cfg), Queue: qstate, Timer: timer,
		Store: st, Live: eng, ServerSource: mgr, EngineStats: eng.Stats, // GONZBD-129
		StorageProgress: func(id string) (int64, int64, bool) {
			p, ok := sabProgress.Progress(id)
			return p.BytesDone, p.Speed, ok
		},
	})
	nativeAPI.Routes(srv)
	checkOnIntake = nativeAPI.CheckOnIntake
	if err := mountMCP(ctx, srv, nativeAPI, authSvc, sets, st, cfg.BaseURL, logger); err != nil { // GONZBD-209
		return nil, err
	}
	// SABnzbd-compatible API (GONZBD-60..63). It authenticates by API key and
	// is outside the session middleware; submissions go through intake, so
	// categories, duplicate detection and the URL fetch policy apply.
	for scope, k := range map[apikeys.Scope]string{apikeys.ScopeMain: cfg.APIKey, apikeys.ScopeNZB: cfg.NZBKey} {
		if k == "" {
			continue
		}
		if err := keys.Set(ctx, scope, k); err != nil {
			return nil, fmt.Errorf("%s API key from config: %w", scope, err)
		}
	}
	// GONZBD-208: the MQTT integration publishes what GET /api/v1/widget shows and runs the
	// commands it receives through PUT /api/v1/status.
	mqttMgr := mqtt.NewManager(mqtt.Options{
		Repo: integrations.NewRepo(st), Source: nativeAPI, Control: nativeAPI, Version: buildinfo.Version, Logger: logger, Publish: bus.Publish,
	})
	actv.ints.SetProbe(integrations.KindMQTT, mqttMgr.Probe)
	actv.ints.SetProbe(integrations.KindProwlarr, func(ctx context.Context, i integrations.Integration) (string, error) { // GONZBD-245
		return indexerSvc.ProbeProwlarr(ctx, i.Fields["url"], i.Fields["api_key"])
	})
	actv.svc.OnRecord(mqttMgr.Notify)
	(&apikeys.Handlers{
		Repo:         keys,
		Guard:        func(w http.ResponseWriter, r *http.Request) bool { return authSvc.RequireSession(w, r) },
		Logger:       logger,
		OnRegenerate: actv.onKeyRegenerated, // GONZBD-135
		OnClient:     actv.onClientKey,      // GONZBD-138
	}).Routes(srv)
	sabapi.New(sabapi.Options{
		Keys: keys, Categories: catRepo, Jobs: jobs, Control: mctl, Settings: sets,
		History:    sabapi.StoreHistory{St: st},
		Submitter:  sabSubmitter{a.intake},
		OnCall:     func(client, version string, scope apikeys.Scope) { clientSeen.Seen(client, version, string(scope)) },
		OnCategory: unimp.NoteCategory, // GONZBD-261
		Actor:      authSvc.ActorFor,   // GONZBD-241: a key a user owns acts for that user
		CategoryAllowed: func(ctx context.Context, category string) bool {
			return a.intake.CheckCategory(ctx, category) == nil
		},
		Store:       st, // GONZBD-185: server_stats and warnings
		WatchDir:    func(context.Context) string { return watchCtl.Settings().Path },
		CategoryDir: a.intake.CategoryDir,
		RSSNow:      rssSvc.FetchAll,       // GONZBD-190
		RetryPlan:   eng.RetryPlan,         // GONZBD-212
		LineSpeed:   lineSpeed.BytesPerSec, // GONZBD-251: a percent given to mode=speedlimit
		Progress:    sabProgress, CompleteDir: cfg.CompleteDir, IncompleteDir: cfg.IncompleteDir, Folders: folders,
		Logger: logger,
	}).Routes(srv)
	// GONZBD-231: the qBittorrent-compatible Web API, for Sonarr and Radarr as a torrent client. It
	// sits at /api/v2 next to the native API, authenticates by its own login or a key, and submits
	// through intake like the SABnzbd API.
	if err := actv.removeOldQbitSignIn(ctx, sets); err != nil { // GONZBD-290
		return nil, err
	}
	qbitAccess, err := qbitapi.NewAccess(ctx, sets, cfg.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("load the qBittorrent API settings: %w", err)
	}
	qbitAccess.Routes(srv)
	qbitapi.New(qbitapi.Options{
		Keys: keys, Categories: catRepo, Jobs: jobs, Control: mctl, Seeding: seedMgr, Torrents: torrentDL, Store: qbitapi.Store{St: st},
		Submitter: qbitSubmitter{a.intake}, Access: qbitAccess, Progress: sabProgress,
		CompleteDir: cfg.CompleteDir, IncompleteDir: cfg.IncompleteDir, Folders: folders,
		CategoryDir:   a.intake.CategoryDir,
		GlobalSeeding: sets.Seeding,
		Mappings: func(ctx context.Context) []settings.PathMapping {
			in, err := sets.Integration(ctx)
			if err != nil {
				return nil
			}
			return in.Mappings
		},
		DHT: func(ctx context.Context) bool {
			n, err := sets.TorrentNet(ctx)
			return err != nil || n.Mode != "socks5"
		},
		KeepDeleted: func(ctx context.Context) bool {
			v, err := sets.HistoryKeepDeleted(ctx)
			return err != nil || v
		},
		Actor: authSvc.ActorFor,
		CategoryAllowed: func(ctx context.Context, category string) bool {
			return a.intake.CheckCategory(ctx, category) == nil
		},
		OriginAllowed: authSvc.OriginAllowed,
		OnCall:        func(client, version string, scope apikeys.Scope) { clientSeen.Seen(client, version, string(scope)) },
		OnCategory:    unimp.NoteCategory,
		Audit:         actv.onQbitCall,
		Rate:          cfg.APIRate, Burst: cfg.APIBurst,
		Logger: logger,
	}).Routes(srv)
	// BEGIN metrics (GONZBD-81, -82, -84)
	tele.mount(srv, cfg.BaseURL, eng, mgr, so.Supervisor, bus, keys)
	tele.reg.Register(collect.Protocol(string(job.KindHTTP), httpDL.Bytes))                // GONZBD-224
	tele.reg.Register(collect.Protocol(string(job.KindDebrid), eng.DebridBytes))           // GONZBD-227
	tele.reg.Register(collect.Protocol(string(job.KindRemote), remoteDL.Bytes))            // GONZBD-226
	tele.reg.Register(collect.Protocol(string(job.KindTorrent), torrentDL.Bytes))          // GONZBD-228
	tele.reg.Register(collect.ProtocolUpload(string(job.KindTorrent), torrentDL.Uploaded)) // GONZBD-229
	// END metrics
	mountDiagnostics(srv, cfg, st, tele, eng, keys, a.diag, stageCounts) // GONZBD-134
	// GONZBD-198: the pages and panels of plugins, outside /api so no session is read, under a strict CSP.
	srv.Handle("GET "+plugins.UIPath, pluginMgr.UIHandler(cfg.BaseURL))
	// GONZBD-214: operations the document marks deprecated answer with a Deprecation header.
	deprecation, err := apispec.Middleware(openapi.Spec, cfg.BaseURL)
	if err != nil {
		return nil, err
	}
	srv.SetMiddleware(func(h http.Handler) http.Handler { return deprecation(authSvc.Middleware(h)) })

	// GONZBD-228: the state of a torrent job that is over (or gone) is dropped; the state of one that is not
	// stays, and the job resumes from it when it runs again.
	torrentDL.Sweep(func(id string) bool {
		j, err := jobs.Get(ctx, id)
		// A finished torrent that still seeds keeps the state of its verified pieces (GONZBD-229).
		return err == nil && (j.State != job.Completed && j.State != job.Cancelled || jobs.IsSeeding(ctx, id))
	})
	rep, err := eng.Reconcile(ctx)
	if err != nil {
		return nil, fmt.Errorf("reconcile: %w", err)
	}
	if err := seedMgr.Start(ctx); err != nil { // GONZBD-229: the torrents that seeded before the restart seed again
		return nil, fmt.Errorf("resume seeding: %w", err)
	}
	logger.Info("startup reconciliation",
		"requeued", len(rep.Requeued), "failed", len(rep.Failed), "recovered", len(rep.Recovered),
		"missing_output", rep.MissingOutput, "orphans", rep.Orphans, "cleaned", len(rep.Cleaned))
	// Jobs the restart interrupted in verify, repair, extract or finalize run
	// their stage again; their data is in IncompleteDir.
	resumed, err := a.pipe.Reconcile(ctx)
	if err != nil {
		return nil, err
	}
	if len(resumed) > 0 {
		logger.Info("post-processing resumed", "jobs", len(resumed))
	}
	// A stop between a job's failure and the removal of its early links.
	if err := links.Reconcile(ctx); err != nil {
		logger.Warn("reconciling early output links", "err", err)
	}
	if reconcileHook != nil {
		reconcileHook(ctx)
	}

	a.goRun(logger, "servers", func() error { return mgr.Start(ctx) })
	a.goRun(logger, "direct-unpack-stop", func() error {
		<-ctx.Done()
		du.Stop() // its workers are killed with the app, never left behind
		return nil
	})
	a.goRun(logger, "worker-reaper", func() error {
		reapWorkers(ctx, so.Supervisor, jobs, ctl.stopPostProcessing, workerReapInterval)
		return nil
	})
	// BEGIN activity log and notifications (GONZBD-135)
	a.goRun(logger, "activity", func() error { return actv.svc.Run(ctx) })
	a.goRun(logger, "activity-watch", func() error { return actv.watcher.Run(ctx) })
	a.goRun(logger, "notifications", func() error { return actv.disp.Run(ctx) })
	a.goRun(logger, "integrations", func() error { return actv.ints.Run(ctx) })
	a.goRun(logger, "mqtt", func() error { return mqttMgr.Run(ctx) })
	// GONZBD-245: keeps the indexers in step with a saved Prowlarr
	a.goRun(logger, "cross-retry", func() error { crossFinder.Run(ctx); return nil }) // GONZBD-319
	a.goRun(logger, "prowlarr-sync", func() error { indexerSvc.RunProwlarrSync(ctx); return nil })
	a.goRun(logger, "update-check", func() error { return updates.Run(ctx) }) // GONZBD-154
	if ring := currentLogRing(); ring != nil {
		a.goRun(logger, "log-stream", func() error { ring.Stream(ctx, bus); return nil })
	}
	// END activity log
	a.goRun(logger, "recovery-socket", func() error { return authSvc.ServeLocal(ctx, cfg.StateDir) }) // GONZBD-138
	a.goRun(logger, "events", func() error { bus.Run(ctx); return nil })
	a.goRun(logger, "metrics", func() error { tele.sampler.Run(ctx); return nil }) // GONZBD-81
	a.goRun(logger, "metrics-history", func() error { tele.series.Run(ctx, tele.sampler.Series); return nil })
	a.goRun(logger, "statistics", func() error { return statsSvc.Run(ctx) })                    // GONZBD-133
	a.goRun(logger, "stage-counts", func() error { return stageCounts.Run(ctx) })               // GONZBD-159
	a.goRun(logger, "providers", func() error { return providers.Run(ctx) })                    // GONZBD-204
	a.goRun(logger, "forecasts", func() error { return forecasts.Run(ctx) })                    // GONZBD-203
	a.goRun(logger, "storage", func() error { nativeAPI.RunStorageMonitor(ctx); return nil })   // GONZBD-127
	a.goRun(logger, "source-watch", func() error { nativeAPI.RunSourceWatch(ctx); return nil }) // GONZBD-329
	a.goRun(logger, "unimported", func() error { unimp.Run(ctx); return nil })                  // GONZBD-261
	a.goRun(logger, "debrid-cleanup", func() error { debridCleaner.Run(ctx); return nil })      // GONZBD-227
	a.goRun(logger, "usenet-cleanup", func() error { usenetCleaner.Run(ctx); return nil })      // GONZBD-296
	a.goRun(logger, "debrid-monitor", func() error { debridMonitor.Run(ctx); return nil })      // GONZBD-295
	engCtx, engStop := context.WithCancel(ctx)
	a.engStop = engStop
	a.goRun(logger, "engine", func() error { defer close(a.engDone); return eng.Run(engCtx) })
	a.goRun(logger, "schedule", func() error { return sched.Run(ctx) })
	a.goRun(logger, "quota", func() error { quotas.tracker.Run(ctx); return nil }) // GONZBD-242
	a.goRun(logger, "password-lists", func() error { return pwSources.Run(ctx) })
	a.goRun(logger, "rss", func() error { return rssSvc.Run(ctx) })                        // GONZBD-190
	a.goRun(logger, "remote-watch", func() error { remoteWatch.Run(ctx); return nil })     // GONZBD-226
	a.goRun(logger, "remote-cleanup", func() error { remoteCleaner.Run(ctx); return nil }) // GONZBD-226
	a.goRun(logger, "line-speed", func() error {                                           // GONZBD-157
		lineSpeed.Run(ctx, func() int64 { return eng.Stats().DecodedBytes }, func() int64 {
			l, _ := sets.EffectiveSpeedLimits(ctx) // the alternative speeds change what holds the line back
			return l.Global
		})
		return nil
	})
	a.goRun(logger, "job-timers", func() error { return nativeAPI.RunJobTimers(ctx) }) // GONZBD-129
	a.goRun(logger, "timed-status", func() error { return timer.Run(ctx) })            // GONZBD-126
	a.goRun(logger, "queue-summary", func() error { return qstate.Run(ctx) })          // GONZBD-126
	a.goRun(logger, "tuning", func() error { return a.tuner.Run(ctx) })                // GONZBD-77
	if budgetCtl != nil {
		a.goRun(logger, "memory-budget", func() error { budgetCtl.Run(ctx); return nil }) // GONZBD-259
	}
	// The peers by country, counted only while an event stream is open (GONZBD-334).
	a.goRun(logger, "peer-countries", func() error { return nativeAPI.RunPeerCountries(ctx) })
	a.goRun(logger, "endpoint-tuning", func() error { return a.etuner.Run(ctx) }) // GONZBD-247
	a.goRun(logger, "provider-hours", func() error { return a.htuner.Run(ctx) })  // GONZBD-243
	// BEGIN history retention (GONZBD-75)
	pruner := &retention.Pruner{Jobs: jobs, Settings: sets, Logger: logger}
	a.goRun(logger, "retention", func() error { return pruner.Run(ctx) })
	// END history retention
	// BEGIN settings panes (GONZBD-137)
	ws, _, err := api.EffectiveWatch(ctx, sets, cfg.WatchDir)
	if err != nil {
		return nil, fmt.Errorf("watched folder settings: %w", err)
	}
	watchCtl.Apply(ws)
	a.goRun(logger, "clients", func() error {
		clientSeen.Run(ctx, func(err error) { logger.Warn("recording clients of the SABnzbd API", "err", err) })
		return nil
	})
	a.goRun(logger, "backup-upload", func() error {
		// The first round waits so that start-up and the backup made before an upgrade finish first.
		uploader.Run(ctx, 30*time.Second)
		return nil
	})
	a.goRun(logger, "nightly-backup", func() error {
		backups.RunNightly(ctx, func(ctx context.Context) (string, int, error) {
			b, err := sets.BackupSchedule(ctx)
			return b.NightlyAt, b.KeepDays, err
		})
		return nil
	})
	// END settings panes
	if startedHook != nil {
		startedHook(a)
	}
	return a, nil
}

func applySettings(ctx context.Context, sets *settings.Store, ctl *controller) error {
	paused, err := sets.DownloadsPaused(ctx)
	if err != nil {
		return err
	}
	ctl.PauseDownloads(paused)
	pp, err := sets.PostProcessingPaused(ctx)
	if err != nil {
		return err
	}
	ctl.PausePostProcessing(pp)
	limit, err := sets.BandwidthLimit(ctx)
	if err != nil {
		return err
	}
	ctl.SetBandwidthLimit(limit)
	return nil
}

func (a *app) goRun(logger *slog.Logger, name string, f func() error) {
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		if err := f(); err != nil && ctxErr(err) != nil {
			logger.Error("component stopped", "component", name, "err", err)
		}
	}()
}

// wait blocks until every background loop has returned (they stop when the
// context passed to start is cancelled, checkpointing first).
func (a *app) wait() {
	a.wg.Wait()
	a.diag.Wait() // GONZBD-83
	if a.health != nil {
		a.health.Wait() // a disk probe in progress removes its file before the process exits
	}
	a.intake.Wait()
	a.pipe.Wait()
	if a.plugins != nil {
		a.plugins.Close() // GONZBD-197
	}
	if a.links != nil {
		a.links.Close() // GONZBD-188
	}
}

func ctxErr(err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return nil
	}
	return err
}

// sabSubmitter adapts intake to the SABnzbd API. Refusals the client should
// show (duplicates, invalid NZBs, bad URLs) are passed on verbatim.
type sabSubmitter struct{ s *intake.Service }

func (x sabSubmitter) Submit(ctx context.Context, sub sabapi.Submission) ([]string, error) {
	ids, err := x.s.Submit(ctx, intake.Submission{
		NZB: sub.NZB, Filename: sub.Filename, URL: sub.URL, Name: sub.Name, Category: sub.Category,
		Password: sub.Password, Priority: sub.Priority, PostProcess: sub.PostProcess, AllowDuplicate: sub.AllowDuplicate,
		ViaAPI: true, // GONZBD-191: another tool added it
		Client: sub.Client, Origin: job.OriginSABnzbd,
	})
	var dup *intake.ErrDuplicate
	if errors.As(err, &dup) || errors.Is(err, intake.ErrInvalid) || errors.Is(err, intake.ErrShuttingDown) {
		return nil, &sabapi.RejectedError{Msg: err.Error()}
	}
	return ids, err
}

// qbitSubmitter adapts intake to the qBittorrent API. A torrent is submitted as kind torrent, which
// is what makes the job a torrent job; a duplicate is reported as such, since qBittorrent answers a
// torrent it has already as added.
type qbitSubmitter struct{ s *intake.Service }

func (x qbitSubmitter) Submit(ctx context.Context, sub qbitapi.Submission) ([]string, error) {
	ids, err := x.s.Submit(ctx, intake.Submission{
		NZB: sub.Torrent, Filename: sub.Filename, URL: sub.URL, Category: sub.Category,
		StartPaused: sub.Paused, Sequential: sub.Sequential, Kind: intake.SubmitTorrent,
		ViaAPI: true, Client: sub.Client, Origin: job.OriginQBittorrent,
	})
	var dup *intake.ErrDuplicate
	switch {
	case errors.As(err, &dup):
		return nil, &qbitapi.RejectedError{Msg: err.Error(), Duplicate: true}
	case errors.Is(err, intake.ErrInvalid), errors.Is(err, intake.ErrShuttingDown):
		return nil, &qbitapi.RejectedError{Msg: err.Error()}
	}
	return ids, err
}

// BEGIN schedules (GONZBD-90)

// manualController reports every manual pause, resume and bandwidth change to
// the scheduler, which then leaves that switch alone until its next boundary.
type manualController struct {
	*controller
	sched *schedule.Scheduler
	// changed runs after a manual pause or resume, to record it.
	changed func(context.Context)
}

func (c *manualController) PauseDownloads(paused bool) {
	c.sched.Manual(schedule.DimDownloads)
	c.controller.PauseDownloads(paused)
	if c.changed != nil {
		c.changed(context.Background())
	}
}

func (c *manualController) PausePostProcessing(paused bool) {
	c.sched.Manual(schedule.DimPostProcessing)
	c.controller.PausePostProcessing(paused)
}

// ManualDim records that a switch of the schedule was changed by hand (a protocol's limit, the
// alternative speeds): the rule that holds it takes over again at its next boundary.
func (c *manualController) ManualDim(dim string) { c.sched.Manual(dim) }

func (c *manualController) SetBandwidthLimit(n int64) {
	c.sched.Manual(schedule.DimBandwidth)
	c.controller.SetBandwidthLimit(n)
}

// publishStatus tells live clients about a status change the scheduler made.
func publishStatus(ctx context.Context, sets *settings.Store, bus *events.Bus) {
	s, err := api.ReadStatus(ctx, sets)
	if err != nil {
		return
	}
	bus.Publish("status", "global", s)
}

// storageDirs lists the directories Settings shows with their free space.
func storageDirs(cfg config.Config) []api.StorageDir {
	return []api.StorageDir{
		{Role: "state", Path: cfg.StateDir},
		{Role: "temp", Path: cfg.TempDir},
		{Role: "incomplete", Path: cfg.IncompleteDir, MinFree: cfg.MinFreeIncomplete},
		{Role: "complete", Path: cfg.CompleteDir, MinFree: cfg.MinFreeComplete},
	}
}

// END schedules

// fsyncLag maps the configured lag to the engine option, where zero means the
// engine default and a negative value turns the lag off.
func fsyncLag(d time.Duration) time.Duration {
	if d <= 0 {
		return -1
	}
	return d
}
