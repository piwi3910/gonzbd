package torrentdl

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	g "github.com/anacrolix/generics"
	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/storage"
	"golang.org/x/time/rate"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/torrentmeta"
	"github.com/piwi3910/gonzo/internal/torrentnet"
)

// Network is where the torrent client reaches the network from. The zero value is a plain client:
// every address, the system dialer and no proxy. Which route the client uses is decided by
// Options.Path (GONZBD-230); this holds the address policy that applies on every route.
type Network struct {
	// ListenHost returns the address the listening sockets bind to for "tcp" or "udp"; nil or "" is
	// every address. It applies to the direct route only: the other routes bind to the address of
	// their interface, or listen nowhere.
	ListenHost func(network string) string
	// Control is the address policy of the connections to trackers (HTTP and UDP): Gonzo gives it the
	// check that refuses private addresses unless allowed. Nil allows every address. It is not applied
	// to the connection to a SOCKS5 proxy, which the user named.
	Control func(ctx context.Context, network, address string, c syscall.RawConn) error
	// HTTPProxy is the outbound proxy of the requests to HTTP trackers; nil connects directly. Peer
	// connections, DHT and UDP trackers cannot go through an HTTP proxy and never do. It is not used
	// on the SOCKS5 route, where the SOCKS5 proxy carries the tracker requests.
	HTTPProxy func(*http.Request) (*url.URL, error)
}

// Options configure a Downloader.
type Options struct {
	Jobs *job.Repo
	// StateDir is the directory the engine's state lives in (one file of verified pieces per job). It
	// is created when it does not exist.
	StateDir string
	// ListenPort returns the port the client listens on; nil or a value of 0 picks a free port. A
	// change takes effect by restarting the client.
	ListenPort func() int
	// PortMapping reports whether UPnP and NAT-PMP may map the port on the router; nil is off. It
	// applies to the direct route only.
	PortMapping func() bool
	Network     Network
	// Peering returns the peer settings: peers per torrent, encryption, DHT and PEX (GONZBD-346); nil is
	// the defaults of the client. The maximum of peers applies to running torrents at once; the other
	// settings apply to the client when it starts next (RestartRequired says when they differ).
	Peering func() Peering
	// Path says where the traffic may go and whether that path is up (GONZBD-230); nil is the direct
	// route. A path that is down stops the client (the kill switch) and keeps it from starting.
	Path torrentnet.Path
	// PollInterval is how often the path is looked at while any torrent job exists; default 2 seconds.
	PollInterval time.Duration
	// OnPath is told when the path goes down and when it is up again, once for each change and not for
	// each look: Down, with the reason in words and as a code with params (GONZBD-327).
	OnPath func(PathChange)
	Logger *slog.Logger
	// NoDHT turns the distributed hash table off (tests; otherwise it is on).
	NoDHT bool
	// MetadataTimeout is how long a magnet link may wait for its metadata; default 3 minutes.
	MetadataTimeout time.Duration
	// UploadPaused reports that uploading is paused (GONZBD-312): every torrent in the client, the
	// ones that download and the ones that seed, stops sending data to peers while it returns true.
	// Receiving is not touched. It is read at every tick, so it should be cheap; nil is never paused.
	UploadPaused func() bool
	// Limits bound the files and the size of a torrent.
	Limits torrentmeta.Limits
	// Unwanted, when set, returns the test of the unwanted-extension rules: a job that names no files
	// takes every file the test does not refuse (GONZBD-250). Nil takes every file.
	Unwanted func(ctx context.Context) func(path string) bool
	// Client, when set, adjusts the library's configuration before the client is made (a seam for
	// tests, and for GONZBD-229 and GONZBD-230).
	Client func(*torrent.ClientConfig)
	// SyncFile, when set, replaces the fsync of a data file at checkpoints (a seam for tests of the
	// order "files durable, then the state written").
	SyncFile func(path string) error
}

// Limits are the bandwidth limits in bytes per second (0 = none) that apply right now. They are read
// every few hundred milliseconds, so a change takes effect at once.
type Limits struct {
	// Down caps this job's download: its own limit, its category's and the schedule's.
	Down int64
	// ClientDown and ClientUp cap all torrents together: bandwidth_limit.torrent, which applies to
	// both directions.
	ClientDown, ClientUp int64
}

// Request is one run of a torrent job.
type Request struct {
	JobID string
	Name  string
	// Dir is the job's folder; it is created when it does not exist.
	Dir string
	// Limits returns the limits that apply; nil is none.
	Limits func() Limits
	// Paused reports that downloads are paused (the transfer stops, the job stays running).
	Paused func() bool
	// Progress receives the aggregate state at most every ProgressInterval (default 500ms), never per
	// piece.
	Progress         func(Progress)
	ProgressInterval time.Duration
	// CheckpointInterval bounds how long verified pieces wait for their fsync and the write of the
	// state (default 5s).
	CheckpointInterval time.Duration
	// Usage receives the bytes downloaded since the last call, at the progress interval and when the
	// run ends.
	Usage func(n int64)
	// KeepState leaves the state of the verified pieces in the state directory when the download
	// is over: the torrent seeds from the same files next (GONZBD-229) and trusts it instead of
	// hashing them again.
	KeepState bool
}

// Progress is the state of a running download. BytesDone counts verified pieces only.
type Progress struct {
	BytesDone  int64
	BytesTotal int64
	Run        int64 // bytes received by this run
	Peers      int   // peers connected
	Seeds      int
	FilesDone  int
	FilesTotal int
	// Metadata is false while a magnet link waits for its metadata.
	Metadata bool
	// Held is why the job does not transfer: the configured network path (VPN or proxy) is down. The
	// job continues by itself when the path is back. Empty otherwise.
	Held     string
	Verified int // pieces verified
	Pieces   int
}

// Result is a finished download.
type Result struct {
	Size     int64
	Files    int
	InfoHash string
}

// FailError ends a job: the reason is what the job's history shows.
type FailError struct {
	Reason job.ReasonCode
	Msg    string
}

func (e *FailError) Error() string { return e.Msg }

func fail(msg string, args ...any) *FailError {
	return &FailError{Reason: job.ReasonDownloadFailed, Msg: fmt.Sprintf(msg, args...)}
}

// Downloader downloads the torrents of torrent jobs. It is safe for concurrent use by the jobs the
// engine runs.
type Downloader struct {
	o   Options
	log *slog.Logger

	bytes atomic.Int64 // cumulative bytes received, for the statistics of the protocol
	sent  atomic.Int64 // cumulative payload bytes uploaded, for the same statistics

	inbound atomic.Int64 // peers that connected to us, since start

	mu        sync.Mutex
	sess      *session
	down, up  *rate.Limiter // the limits of every torrent together
	live      map[string]*run
	tors      map[string]*liveTorrent // the torrents in the client, downloading or seeding (GONZBD-249)
	defPeers  int                     // the library's maximum of peers per torrent, as configured
	trackMu   sync.Mutex              // serialises the edits of a tracker list
	ann       *announceLog            // what the library says of its announces (announcelog.go)
	meta      metaCache               // file lists fetched before a job exists (GONZBD-250)
	pathDown  string                  // why the path is down, "" while it is up or not known to be down
	pathAt    time.Time
	tc        trackerChecker       // the check of all trackers (trackercheck.go)
	dnsInputs torrentnet.DNSInputs // seams of the DNS leak check (dnsleak.go); the zero value reads the machine
	watching  bool
	watchCtx  context.Context
	stop      context.CancelFunc
}

// New returns a Downloader. It does no I/O and opens no socket.
func New(o Options) *Downloader {
	if o.Logger == nil {
		o.Logger = slog.New(slog.DiscardHandler)
	}
	if o.MetadataTimeout <= 0 {
		o.MetadataTimeout = 3 * time.Minute
	}
	if o.PollInterval <= 0 {
		o.PollInterval = 2 * time.Second
	}
	d := &Downloader{o: o, log: o.Logger, live: map[string]*run{}, ann: newAnnounceLog()}
	d.meta.init()
	return d
}

// Bytes is the number of bytes this downloader has received since it started: the counter the
// statistics and the speed graph read for the protocol torrent. Never per piece.
func (d *Downloader) Bytes() int64 { return d.bytes.Load() }

// Uploaded is the number of payload bytes this downloader has uploaded since it started, while
// downloading and while seeding: the counter of the upload side of the statistics of the protocol.
func (d *Downloader) Uploaded() int64 { return d.sent.Load() }

// Running reports whether the torrent client exists: it does only while a torrent job runs.
func (d *Downloader) Running() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.sess != nil
}

// LocalPort is the port the torrent client listens on right now; 0 while no client runs.
func (d *Downloader) LocalPort() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.sess == nil {
		return 0
	}
	return d.sess.cl.LocalPort()
}

// SetSequential changes, while the job runs, whether it downloads in order.
func (d *Downloader) SetSequential(id string, on bool) {
	d.mu.Lock()
	r := d.live[id]
	d.mu.Unlock()
	if r != nil {
		r.sequential.Store(on)
	}
}

// FileProgress returns, for a running job, the verified bytes of every file by its index in the
// torrent; nil when the job is not running.
func (d *Downloader) FileProgress(id string) map[int]int64 {
	d.mu.Lock()
	r := d.live[id]
	d.mu.Unlock()
	if r == nil {
		return nil
	}
	return r.fileDone()
}

func (d *Downloader) statePath(id string) string {
	return filepath.Join(d.o.StateDir, id+".pieces")
}

// Forget removes the state of a job that is over (cancelled, failed for good or published).
func (d *Downloader) Forget(id string) error { return removeRecord(d.statePath(id)) }

// Sweep removes the state files of jobs that keep returns false for: a job that is gone or was
// finished while Gonzo was not running. It is the start-up half of the reconciliation: a job that
// is still active keeps its file and resumes from it.
func (d *Downloader) Sweep(keep func(id string) bool) {
	ents, err := os.ReadDir(d.o.StateDir)
	if err != nil {
		return
	}
	for _, e := range ents {
		name := e.Name()
		switch {
		case strings.HasSuffix(name, ".pieces"):
			if !keep(strings.TrimSuffix(name, ".pieces")) {
				_ = os.Remove(filepath.Join(d.o.StateDir, name))
			}
		case strings.HasPrefix(name, ".pieces-"): // a write that did not finish
			_ = os.Remove(filepath.Join(d.o.StateDir, name))
		}
	}
}

// config is the library's configuration: what this process lets a torrent client do.
func (d *Downloader) config(rt torrentnet.Route) *torrent.ClientConfig {
	cfg := torrent.NewDefaultClientConfig()
	scratch := filepath.Join(d.o.StateDir, "unused")
	cfg.DataDir = scratch
	// Every torrent brings its own storage (below its job's folder); this one only keeps the library
	// from opening a completion database of its own, which would be a writer outside Gonzo's hands.
	cfg.DefaultStorage = storage.NewFileOpts(storage.NewFileClientOpts{ClientBaseDir: scratch, PieceCompletion: storage.NewMapPieceCompletion()})
	pg := d.peering()
	cfg.NoDHT = d.o.NoDHT || !pg.DHT // a private torrent never uses the DHT: the library skips it (BEP 27)
	cfg.DisablePEX = !pg.PEX         // nor PEX
	cfg.EstablishedConnsPerTorrent = pg.MaxPeers
	cfg.NoDefaultPortForwarding = true // no UPnP, no NAT-PMP (unless switched on, for the direct route: below)
	cfg.DisableWebseeds = true         // an HTTP address a torrent names would bypass the outbound policy
	cfg.DisableWebtorrent = true
	cfg.LocalServiceDiscovery = nil
	cfg.Seed = true // a finished torrent keeps uploading until Gonzo drops it (GONZBD-229)
	// The library logs tracker addresses, which can carry a passkey: its log is not kept. What it says of its
	// announces is read from memory (announcelog.go) and nothing else is built.
	cfg.Slogger = slog.New(d.ann.handler())
	cfg.ExtendedHandshakeClientVersion = "gonzo"
	cfg.HeaderObfuscationPolicy = pg.obfuscation()
	cfg.ListenPort = 0
	if d.o.ListenPort != nil {
		cfg.ListenPort = d.o.ListenPort()
	}
	cfg.TrackerDialContext, cfg.HTTPDialContext, cfg.HTTPProxy = nil, nil, d.o.Network.HTTPProxy
	d.route(cfg, rt)
	cfg.Callbacks.PeerConnAdded = append(cfg.Callbacks.PeerConnAdded, func(pc *torrent.PeerConn) {
		if pc.Discovery == torrent.PeerSourceIncoming {
			d.inbound.Add(1)
		}
	})
	// An unlimited limiter still needs a burst: the library does not open a connection while the
	// download limiter has no tokens, and a limiter without a burst never has any (a magnet link then
	// finds no peer to ask for its metadata).
	cfg.DownloadRateLimiter = rate.NewLimiter(rate.Inf, 1<<20)
	cfg.UploadRateLimiter = rate.NewLimiter(rate.Inf, 1<<20)
	if d.o.Client != nil {
		d.o.Client(cfg)
	}
	d.defPeers = cfg.EstablishedConnsPerTorrent
	return cfg
}

// applyClientLimits sets the limit of all torrents together.
func (d *Downloader) applyClientLimits(down, up int64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	setLimit(d.down, down)
	setLimit(d.up, up)
}

// setLimit sets a limiter to bps bytes per second (0 = unlimited). The burst holds a second of data
// and at least a few chunks, because the library charges a read or a write in one piece.
func setLimit(l *rate.Limiter, bps int64) {
	if l == nil {
		return
	}
	if bps <= 0 {
		l.SetLimit(rate.Inf)
		l.SetBurst(1 << 20)
		return
	}
	l.SetBurst(int(max(bps, 64<<10)))
	l.SetLimit(rate.Limit(bps))
}

// jobStorage is the storage of one job: files below the job's folder, the piece completion owned by
// Gonzo, and the checks of the metadata when it is known.
type jobStorage struct {
	inner storage.ClientImplCloser
	comp  *completion
	dir   string
	lim   torrentmeta.Limits
	// trusted is how many pieces of the state file were taken into use.
	trusted atomic.Int64
	// failed receives the reason the metadata is not acceptable.
	failed chan error
}

func newJobStorage(dir string, comp *completion, lim torrentmeta.Limits) *jobStorage {
	inner := storage.NewFileOpts(storage.NewFileClientOpts{
		ClientBaseDir: dir,
		FilePathMaker: func(o storage.FilePathMakerOpts) string {
			rel, err := torrentmeta.RelPath(o.Info, o.File)
			if err != nil {
				return "\x00" // never written: the metadata check refuses it first
			}
			return filepath.FromSlash(rel)
		},
		PieceCompletion: comp,
		UsePartFiles:    g.Some(false),
		DisableMmap:     true, // plain file I/O: nothing else may be mapped while Gonzo moves the files
		Logger:          slog.New(slog.DiscardHandler),
	})
	return &jobStorage{inner: inner, comp: comp, dir: dir, lim: lim, failed: make(chan error, 1)}
}

// OpenTorrent checks the metadata (whatever its source) before any file is made, then takes the saved
// state into use if it fits.
func (s *jobStorage) OpenTorrent(ctx context.Context, info *metainfo.Info, ih metainfo.Hash) (storage.TorrentImpl, error) {
	if _, err := torrentmeta.Check(info, ih, s.lim); err != nil {
		select {
		case s.failed <- err:
		default:
		}
		return storage.TorrentImpl{}, err
	}
	n := s.comp.apply(ih, info, func(f metainfo.FileInfo, _ int) (int64, bool) {
		rel, err := torrentmeta.RelPath(info, &f)
		if err != nil {
			return 0, false
		}
		fi, err := os.Lstat(filepath.Join(s.dir, filepath.FromSlash(rel)))
		if err != nil || !fi.Mode().IsRegular() {
			return 0, false
		}
		return fi.Size(), true
	})
	s.trusted.Store(int64(n))
	return s.inner.OpenTorrent(ctx, info, ih)
}

// Run downloads what the job names into req.Dir and checks every file. It returns a *FailError for a
// failure that ends the job, and the context's error when ctx ended first (the state is checkpointed,
// and the next run continues it).
//
// While the configured network path is down Run does not return and the client does not run: it
// reports Progress.Held until the path is back and then continues from the checkpoint by itself
// (GONZBD-230). A VPN that drops and returns is not a failure of the job, and the files are intact;
// asking a person to press resume would only leave the queue idle.
func (d *Downloader) Run(ctx context.Context, req Request) (Result, error) {
	last := Progress{}
	forward := req.Progress
	req.Progress = func(p Progress) {
		last = p
		if forward != nil {
			forward(p)
		}
	}
	for {
		res, err := d.runOnce(ctx, req)
		var pe *pathError
		if !errors.As(err, &pe) {
			return res, err
		}
		if pe.down {
			if err := d.hold(ctx, forward, &last, pe.reason, req.ProgressInterval); err != nil {
				return Result{}, err
			}
		}
	}
}

// hold waits until the path is up again, telling the caller why the job waits.
func (d *Downloader) hold(ctx context.Context, progress func(Progress), last *Progress, reason string, every time.Duration) error {
	if every <= 0 {
		every = 500 * time.Millisecond
	}
	tk := time.NewTicker(d.o.PollInterval)
	defer tk.Stop()
	var lastReport time.Time
	for {
		if time.Since(lastReport) >= every {
			lastReport = time.Now()
			if progress != nil {
				p := *last
				p.Held, p.Peers, p.Seeds = reason, 0, 0
				progress(p)
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tk.C:
		}
		if _, err := d.resolve(ctx); err == nil {
			return nil
		} else {
			reason = reasonOf(err)
		}
	}
}

func (d *Downloader) runOnce(ctx context.Context, req Request) (Result, error) {
	src, err := d.o.Jobs.TorrentSource(ctx, req.JobID)
	if err != nil {
		return Result{}, err
	}
	spec, mi, sum, err := d.spec(src)
	if err != nil {
		return Result{}, err
	}
	if src.Trackers != nil { // the list the user made of the torrent's trackers
		spec.Trackers = src.Trackers
	}
	if sum != nil {
		if err := checkSelection(src.Selected, sum); err != nil {
			return Result{}, err
		}
	}
	if err := os.MkdirAll(req.Dir, 0o755); err != nil { //nolint:gosec // downloads are meant to be readable
		return Result{}, fail("cannot create the job folder: %s", err)
	}
	if err := os.MkdirAll(d.o.StateDir, 0o700); err != nil {
		return Result{}, fail("cannot create the torrent state folder: %s", err)
	}
	comp := newCompletion()
	statePath := d.statePath(req.JobID)
	comp.load(statePath)
	js := newJobStorage(req.Dir, comp, d.o.Limits)
	spec.Storage = js

	sess, err := d.acquire(ctx)
	if err != nil {
		return Result{}, err
	}
	defer d.release(sess)
	t, added, err := sess.cl.AddTorrentSpec(spec)
	if err != nil {
		return Result{}, fail("cannot add the torrent: %s", err)
	}
	if !added {
		return Result{}, fail("this torrent is already downloading in another job")
	}
	lt := d.register(req.JobID, t, sess, src.UpLimit, src.MaxPeers)
	r := &run{d: d, req: req, t: t, js: js, comp: comp, statePath: statePath, src: src, sess: sess, lt: lt}
	r.sequential.Store(src.Sequential)
	// The limits hold from the first byte: the loop of the download applies them at its first tick,
	// which comes after the files were selected and the library began to fetch.
	r.applyLimits()
	d.mu.Lock()
	d.live[req.JobID] = r
	d.mu.Unlock()
	defer func() {
		d.mu.Lock()
		delete(d.live, req.JobID)
		d.mu.Unlock()
		d.unregister(lt)
		d.ann.forget(t.InfoHash().HexString())
		t.Drop()
	}()
	return r.do(ctx, mi != nil)
}

// spec builds what the client is told to add, from the job's source. Web seeds and the "xs"/"as"
// sources are dropped: they make Gonzo fetch an address the torrent names.
func (d *Downloader) spec(src job.TorrentSource) (*torrent.TorrentSpec, *metainfo.MetaInfo, *torrentmeta.Summary, error) {
	var spec *torrent.TorrentSpec
	var mi *metainfo.MetaInfo
	var sum *torrentmeta.Summary
	if len(src.Torrent) > 0 {
		m, s, err := torrentmeta.ParseTorrent(src.Torrent, d.o.Limits)
		if err != nil {
			return nil, nil, nil, fail("the torrent cannot be used: %s", err)
		}
		mi, sum = m, &s
		if spec, err = torrent.TorrentSpecFromMetaInfoErr(m); err != nil {
			return nil, nil, nil, fail("the torrent cannot be used: %s", err)
		}
	} else {
		var err error
		if spec, err = torrent.TorrentSpecFromMagnetUri(src.Magnet); err != nil {
			return nil, nil, nil, fail("the magnet link cannot be used: %s", err)
		}
	}
	spec.Webseeds, spec.Sources = nil, nil
	return spec, mi, sum, nil
}

func checkSelection(sel []int, sum *torrentmeta.Summary) error {
	if sel == nil {
		return nil
	}
	have := map[int]bool{}
	for _, f := range sum.Files {
		have[f.Index] = true
	}
	for _, i := range sel {
		if !have[i] {
			return fail("the file selection names file %d, which the torrent does not have", i)
		}
	}
	if len(sel) == 0 {
		return fail("no file is selected")
	}
	return nil
}

// PathChange is the kill switch changing state: the path went down (Down) or is up again.
type PathChange struct {
	Down bool
	// Reason is the English wording of why the path is down; Code and Params say it for a client to
	// word (see torrentnet.DownError). Empty when the path is up.
	Reason string
	Code   string
	Params map[string]any
}
