// Package engine downloads queued jobs: it schedules article fetches across
// the eligible Usenet servers with fallback, decodes them, writes them into
// preallocated files under a memory budget, checkpoints progress so a crash
// loses little, enforces a bandwidth limit and publishes finished jobs.
//
// Pipeline per job:
//
//	workers (Slots per eligible server) --fetch+decode--> write queue --> writers --> files
//	      ^ memory budget acquired before the fetch, released after the write
//
// Segments sit in one FIFO queue per server rank (fallback flag, priority).
// A segment is in a queue, in flight on exactly one server, done, or dead.
// That single-owner rule is what keeps one article from being requested from
// two servers at once.
package engine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/dl"
	"github.com/piwi3910/gonzo/internal/httpdl"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/par2"
	"github.com/piwi3910/gonzo/internal/remotedl"
	"github.com/piwi3910/gonzo/internal/storage"
	"github.com/piwi3910/gonzo/internal/store"
	"github.com/piwi3910/gonzo/internal/torrentdl"
)

// Options configures an Engine. Zero values select the documented defaults.
type Options struct {
	Jobs    *job.Repo
	Store   *store.Store
	Servers dl.ServerSource
	Usage   dl.UsageSink // optional
	// Articles receives every article outcome with the article's age
	// (GONZBD-204); optional.
	Articles dl.ArticleSink
	// Ranking orders servers of one priority tier and role by measured
	// success (GONZBD-204); optional, and a ranker that is not Enabled changes
	// nothing.
	Ranking dl.Ranker
	Events  dl.Publisher // optional
	Logger  *slog.Logger // optional

	IncompleteDir, CompleteDir string
	// Folders, when set, is the live storage settings (GONZBD-153) and wins
	// over IncompleteDir, CompleteDir and the MinFree options: new jobs use
	// the folders as they are when the job starts, running jobs keep the
	// folder their files are in. Nil builds a fixed one from the options.
	Folders *storage.Folders

	// PostProcessReconciles says a post-processing pipeline re-runs jobs found
	// in verifying, repairing or extracting at startup, so Reconcile leaves
	// those jobs alone instead of requeueing them for download.
	PostProcessReconciles bool

	MemoryBudget  int64 // bytes of decoded data in flight or buffered; default 256 MiB
	MaxActiveJobs int   // jobs downloaded at once, in queue order; default 1
	// MaxJobs, when set, returns MaxActiveJobs as the user has it now; it is
	// read once per scheduling tick and wins over MaxActiveJobs.
	MaxJobs func() int
	// MaxJobsByKind, when set, returns the most jobs of each protocol that download at once; a
	// protocol that is absent or 0 has no cap of its own. It holds queued jobs of a full protocol
	// on top of MaxActiveJobs and never stops a running job (GONZBD-307). Read once per tick.
	MaxJobsByKind func() map[job.Kind]int
	// Admitters hold queued jobs back beyond the engine's own holds, in order
	// (see admit.go): the download quota and the jobs-at-once limit of a user.
	Admitters []Admitter
	// FairOrder, when set and true, starts the jobs of different owners in
	// turns instead of in queue order; OwnerWeight is an owner's priority
	// weight in those turns, 1 when nil (see fair.go). Both are read once per
	// scheduling tick.
	FairOrder   func() bool
	OwnerWeight func(ownerID int64) int
	// OwnerUsage receives the decoded bytes a job downloaded for its owner
	// (job.OwnerID), at the checkpoint interval and when the run ends: never
	// per article. It counts toward the owner's download quota.
	OwnerUsage func(ownerID, bytes int64)
	// IdleSpillAfter is how long a server's connections must sit idle, with
	// every running job unable to use them, before the next queued job starts
	// even though MaxActiveJobs is reached (see spill.go). Default 3s; a
	// negative value turns it off.
	IdleSpillAfter     time.Duration
	CheckpointInterval time.Duration // default 5s
	CheckpointBatch    int           // flush after this many completed segments; default 2000
	// CheckpointBytes bounds the data a job has written but not yet fsynced:
	// a flush starts when this many bytes completed since the last one, and
	// writers wait for a flush once twice as many are pending. Without the
	// byte bound a fast job keeps up to CheckpointBatch segments (about a GiB)
	// dirty, and every other job's fsync on the same disk waits for that
	// backlog (GONZBD-112). Default 64 MiB.
	CheckpointBytes int64
	// FsyncLag holds a finished segment back from the checkpoint bitmaps for
	// this long, so the file system has written its bytes by itself before the
	// fsync that makes the record safe (on a copy-on-write file system the
	// fsync then has little left to force out). A job's uncommitted data is
	// bounded by FsyncLagBytes: beyond it the oldest segments are committed
	// early. The final checkpoint commits everything. Default 5s; negative
	// turns the lag off. A crash costs the segments of the last lag and
	// checkpoint interval, which are downloaded again.
	FsyncLag      time.Duration
	FsyncLagBytes int64 // default 512 MiB
	// DirtyBytes is how much completed data a job may hold that is not yet
	// committed to a checkpoint before its writers wait for a flush. 0 derives
	// it from the memory the file system may hold dirty (see deriveDirtyBound),
	// never less than FsyncLagBytes plus twice CheckpointBytes, the fixed bound
	// of earlier versions, which a negative value keeps. A larger bound lets
	// the writers run on while the disk catches up with the fsyncs, and a
	// crash can cost the segments up to the bound, which are downloaded again.
	DirtyBytes int64
	// WrapWriter, when set, wraps every download file's writer (a test seam
	// that models disk behaviour).
	WrapWriter       func(io.WriterAt) io.WriterAt
	MaxAttempts      int           // per article per server for transient errors; default 3
	Backoff          time.Duration // base of the exponential retry backoff; default 500ms
	ProgressInterval time.Duration // default 500ms

	// A server with DownAfter consecutive connection-level failures (default
	// 3) is marked down while another server is up; it gets one probe article
	// after a cool-off that starts at DownBase (default 2s) and doubles up to
	// DownMax (default 60s). See health.go.
	DownAfter         int
	DownGiveUp        time.Duration // down this long: articles only it could supply fail (default 10m)
	DownBase, DownMax time.Duration
	// An optional server that is down is skipped, and nothing waits for it, for
	// a back-off that starts at OptionalBase (default 1m) and doubles up to
	// OptionalMax (default 15m) with every failed probe (GONZBD-179).
	OptionalBase, OptionalMax time.Duration

	// MinFreeIncomplete is the free-space floor of IncompleteDir in bytes:
	// below it running jobs move to waiting_for_space, delete nothing and
	// resume when space returns. MinFreeComplete is kept free on CompleteDir
	// when output is copied there. 0 disables a check.
	MinFreeIncomplete, MinFreeComplete int64
	FreeSpace                          func(dir string) (uint64, error) // default storage.FreeSpace
	SpaceCheckInterval                 time.Duration                    // free-space cache lifetime and poll interval; default 1s
	Publish                            storage.PublishOptions           // test seams of the publish step

	// OnDownloaded, when set, receives a job whose download phase finished
	// with every article written, instead of the engine publishing it: the
	// post-processing pipeline takes over from the downloading state. It is
	// called synchronously from the job's run goroutine and should hand off
	// quickly.
	OnDownloaded func(ctx context.Context, jobID string)
	// ReleaseMemory, when set, is called when the last running download phase
	// has just ended, before OnDownloaded hands the job to post-processing: the
	// moment the buffers of the download are garbage and a worker process is
	// about to start next to this one. At most once every releaseMemoryEvery.
	// Default: collect twice and give the freed pages back (releaseMemory).
	ReleaseMemory func()
	// OnFileComplete, when set, is called once per file as soon as all of its
	// segments are written (direct unpack starts on finished RAR volumes).
	// path is the file inside the job's incomplete directory. It must not
	// block.
	// name is the name the set gives the file when it knows it (the file on
	// disk may be named differently, as an obfuscated NZB does), else the
	// name of the file on disk.
	OnFileComplete func(jobID, name, path string)
	// OnFileVerified, when set, is called once per data file that is complete
	// and verified: every slice matched its PAR2 checksum while downloading,
	// or, for a job without usable PAR2 data, every article matched its yEnc
	// size and CRC and the decoded bytes add up to the file's size. path is
	// the file inside the job's incomplete directory and name the name it
	// should have in the output (the PAR2 name when the set knows the file).
	// PAR2 files are never reported. It must not block (GONZBD-188).
	OnFileVerified func(j job.Job, path, name string)
	// Par2Names, when set, learns what the job's PAR2 set says about the names
	// of its files, which an obfuscated NZB does not (direct unpack extracts
	// archives whose volumes carry random names).
	Par2Names Par2Names
	// OnJobStart, when set, is called when a job's download run starts, before
	// any OnFileComplete for it, with the names of every file the NZB will
	// write into the job's incomplete directory. It must not block.
	OnJobStart func(j job.Job, files []string)
	// ArchiveLastFirst, when set and true for a job, downloads the last volume
	// of each multi-volume 7z and ZIP set first, so direct unpack can read the
	// archive's index while the other volumes arrive (lastfirst.go). It
	// answers per job because direct unpack is a per-job setting.
	ArchiveLastFirst func(j job.Job) bool
	// BeforeStart, when set, is called on the job's own goroutine after it moved to
	// downloading and before its download run is prepared (GONZBD-197: the job.added
	// plugin hook). It returns the job as it is now, and false when the job must not
	// start (it was paused, failed or cancelled meanwhile). It must bound its own time.
	BeforeStart func(ctx context.Context, j job.Job) (job.Job, bool)
	// OnMissing, when set, is called once when a job's download phase ends
	// (not when it was interrupted) with how many of its total articles each
	// server reported missing, keyed by server id. It is not called when no
	// server did. It runs on the job's run goroutine and must not block long.
	OnMissing func(ctx context.Context, jobID string, total int, byServer map[string]int)
	// Par2State, when set together with OnDownloaded, receives what inline
	// PAR2 verification learned about a job (see par2.go) before OnDownloaded
	// is called, or when the job is stopped early.
	Par2State Par2Recorder

	// CategoryPolicies, when set, returns the engine-relevant settings of the
	// categories keyed by PolicyKey (lower-case name, "" for the default
	// category). The engine reads it about once a second while it works.
	CategoryPolicies func(ctx context.Context) map[string]CategoryPolicy

	// StartFloor, when set, returns the free space in bytes below which no new
	// job starts: both IncompleteDir and CompleteDir are checked before each
	// start, and running jobs are left alone (GONZBD-145). 0 disables it.
	StartFloor func() int64
	// SmallFirst, when set, returns the size in bytes up to which a queued job
	// starts ahead of the larger jobs of its priority: the measured line speed
	// times the "finishes in under N seconds" setting (GONZBD-157). 0 is off.
	SmallFirst func() int64
	// PropagationDelay, when set, returns how long a job whose newest article
	// is younger than that waits before it starts (GONZBD-178). 0 holds nothing.
	// It is read at most once a second.
	PropagationDelay func() time.Duration
	// FailHopeless, when set, says whether a job whose missing articles exceed
	// what it can lose is failed early with download.cannot_complete (SABnzbd's
	// fail_hopeless_jobs). Nil means on. It is read once per scheduler tick.
	FailHopeless func() bool
	// OnStartHold, when set, is called when starting jobs is held for lack of
	// free space (held) and when it is released again, with the reason. It
	// runs on the scheduling goroutine and must not block.
	OnStartHold func(held bool, reason string)

	// SyncFile, when set, replaces fsync of a download file at checkpoints
	// (test seam: a slow disk).
	SyncFile func(f *os.File) error

	// HTTP downloads the jobs of source kind http (GONZBD-224); nil fails them.
	HTTP *httpdl.Downloader
	// Remote downloads the jobs of source kind remote (GONZBD-226); nil fails them.
	Remote *remotedl.Downloader
	// Torrent downloads the jobs of source kind torrent (GONZBD-228); nil fails them.
	Torrent *torrentdl.Downloader
	// SeedKeeps, when set, says whether a finished torrent job seeds after its publish (GONZBD-229): its
	// downloader then leaves the state of the verified pieces in place for the seeding to trust. It
	// matters only with OnDownloaded, whose post-processing publishes the output and keeps the job's folder.
	SeedKeeps func(ctx context.Context, j job.Job) bool
	// Limits returns the speed limits in force (GONZBD-251): the global limit over all protocols,
	// the limit of the Usenet and of the direct downloads (web files, remote files, debrid), and the
	// limits of the torrent client for download and upload. The alternative values and the cap of
	// the global limit on the groups are already applied. The engine reads it a few times a second
	// and when SetBandwidthLimit is called; nil leaves SetBandwidthLimit as the only limit.
	Limits func() SpeedLimits
	// Debrid supplies the clients of the debrid accounts (GONZBD-227); the jobs of source kind debrid
	// add their item to the account's service, poll it, and download its files through HTTP. Nil
	// fails them.
	Debrid *debrid.Manager
	// DebridPoll is the first pause between two polls of an item at the service (default 5s); it
	// doubles while nothing changes, up to twelve times that and at most a minute.
	DebridPoll time.Duration
	// TorboxUsenet says how a job's category uses TorBox's Usenet downloader (GONZBD-296): off, as a
	// fallback when the own servers lack articles or none is available, or always. Nil is off. It
	// needs Debrid and HTTP.
	TorboxUsenet func(ctx context.Context, j job.Job) TorboxPolicy
	// OnTorboxFallback is called after a job whose own servers lacked articles was handed to TorBox
	// Usenet and put back in the queue, so work tied to the failed attempt (direct unpack) can stop.
	OnTorboxFallback func(id string)
	// OnDebridFailover runs when a debrid job whose account failed before its transfer started moves
	// to the next account of its group (GONZBD-295): the activity log records it with the reason.
	OnDebridFailover func(j job.Job, from, to, reason string)

	// DisableStats turns the telemetry counters (Engine.Stats) into no-ops.
	// It exists to measure the cost of collection; production leaves it off.
	DisableStats bool
}

// Progress is the aggregate published on topic "job" for a running job. It
// is published at most once per Options.ProgressInterval, never per article.
type Progress struct {
	JobID           string        `json:"job_id"`
	BytesDone       int64         `json:"bytes_done"` // NZB-declared bytes of the segments that are done
	BytesTotal      int64         `json:"bytes_total"`
	DecodedBytes    int64         `json:"decoded_bytes"` // decoded bytes written by this run
	Speed           int64         `json:"speed"`         // decoded bytes per second, smoothed
	ArticlesTotal   int           `json:"articles_total"`
	ArticlesOK      int           `json:"articles_ok"`
	ArticlesMissing int           `json:"articles_missing"` // missing responses seen, including ones a fallback then served
	ArticlesFailed  int           `json:"articles_failed"`  // failed fetch attempts (transient errors, corrupt articles)
	ETA             time.Duration `json:"-"`
	ETASeconds      int64         `json:"eta_seconds"` // ETA rounded to seconds, for clients
	Waiting         bool          `json:"waiting"`     // no server is eligible
	Paused          bool          `json:"paused"`
	// PauseReason says why downloads are held by the engine itself: a required
	// server is unreachable (GONZBD-179). Empty otherwise.
	PauseReason string `json:"pause_reason,omitempty"`

	// Stage is the pipeline stage the numbers belong to ("download"), and
	// StageProgress how far it is, 0..1 (bytes done of bytes total).
	Stage         string  `json:"stage"`
	StageProgress float64 `json:"stage_progress"`
	// FilesTotal and FilesDone count the NZB's files and those fully written.
	FilesTotal int `json:"files_total"`
	FilesDone  int `json:"files_done"`
	// ServerBytes is the decoded bytes this run fetched, by server id.
	ServerBytes map[string]int64 `json:"server_bytes,omitempty"`
	// Health counts the articles written (OK), the ones no server has
	// (Missing) and how many of those the NZB's PAR2 recovery blocks can
	// cover (Recoverable, one block per article, an estimate).
	Health ProgressHealth `json:"health"`
	// NeedsSpaceBytes is how many bytes must be freed on the incomplete
	// directory before a job waiting for space resumes; 0 otherwise.
	NeedsSpaceBytes int64 `json:"needs_space_bytes"`
	// Forced is set once the job was forced to start (Engine.Force).
	Forced bool `json:"forced,omitempty"`
	// Remote is where a debrid job's item is at the service while the service works on it
	// (GONZBD-227): "queued", "downloading" or "ready"; empty for every other job and once the
	// files are downloaded. RemotePercent is how far the service is, 0 to 100.
	Remote        string  `json:"remote,omitempty"`
	RemotePercent float64 `json:"remote_percent,omitempty"`
	// Upload is what a torrent job uploads (GONZBD-309); nil for every other kind of job. The engine
	// does not set it: the queue tracker adds it to the events it forwards and to the queue rows.
	*Upload
}

// Upload is the upload side of a torrent job on the queue row and in the "job" events: the same
// numbers whether the torrent still downloads or seeds. Its fields are flattened into the row.
type Upload struct {
	// UploadSpeed is bytes per second uploaded now.
	UploadSpeed int64 `json:"upload_speed"`
	// UploadedBytes is what the job uploaded in total (while it seeds, over restarts).
	UploadedBytes int64 `json:"uploaded_bytes"`
	// Ratio is uploaded over the size of the job (while it still downloads, over what it has downloaded).
	Ratio float64 `json:"ratio"`
	// RatioLimit and MinutesLimit are the seed goal that applies: the category's rule, else the global
	// one; 0 is none.
	RatioLimit   float64 `json:"ratio_limit"`
	MinutesLimit int     `json:"minutes_limit"`

	// Peers and Seeds are the connections of the torrent in the client and the ones of them that have
	// every piece; Swarm says they are known (the torrent is in the client). They feed the row's facts
	// (GONZBD-310) and are not part of the row.
	Peers, Seeds int  `json:"-"`
	Swarm        bool `json:"-"`
}

// ProgressHealth is the article health of a running job.
type ProgressHealth struct {
	OK          int `json:"ok"`
	Missing     int `json:"missing"`
	Recoverable int `json:"recoverable"`
}

// ReconcileReport describes what Reconcile found and did.
type ReconcileReport struct {
	Requeued      []string // interrupted jobs put back in the queue
	Failed        []string // interrupted jobs whose data is gone
	Recovered     []string // finalizing jobs whose publish had already happened
	MissingOutput []string // completed jobs whose output path is missing (left completed)
	Orphans       []string // entries of IncompleteDir that belong to no job (never deleted)
	Cleaned       []string // published jobs whose leftover incomplete data was removed
}

var errCancelled = errors.New("engine: job cancelled")

// errLeftDownloading is the cause when something else (the API pausing or
// reordering the job) moved a running job out of downloading: its workers
// stop after a final checkpoint and the engine leaves its state alone.
var errLeftDownloading = errors.New("engine: job left the downloading state")

// errAdmissionHold is the cause when an admitter refuses a running job (the
// owner's download allowance is used up): the run stops after its final
// checkpoint and the job returns to the queue, where the admitter holds it.
var errAdmissionHold = errors.New("engine: job held by an admitter")

// stateWatchInterval is how often a running job's stored state is re-read,
// so queue operations take effect well within a second.
const stateWatchInterval = 250 * time.Millisecond

// pollInterval is the scheduler's safety-net tick. Starts do not wait for it:
// Wake runs a pass as soon as a job is queued or a slot is released.
var pollInterval = 250 * time.Millisecond

// Engine downloads jobs. Create it with New.
type Engine struct {
	o   Options
	log *slog.Logger

	// beforeFlush, when set by a test, runs at the start of every flush, to
	// make a slow checkpoint loop deterministic.
	beforeFlush func()

	stallNs   atomic.Int64 // writer time held in throttleDirty (Pressure.StallNanos)
	runEvents atomic.Int64 // job runs started plus ended (Pressure.RunEvents)

	lim         *limiter
	usenetLim   *limiter     // the limit of the Usenet group (GONZBD-251)
	directLim   *limiter     // the limit of web files, remote files and debrid together: a ceiling over the next three
	httpLim     *limiter     // the limit of the web files alone (GONZBD-306)
	remoteLim   *limiter     // the limit of the remote files alone
	debridLim   *limiter     // the limit of the debrid downloads alone
	torrentDown atomic.Int64 // the limit of all torrents together, download
	torrentUp   atomic.Int64 // and upload; the global limit does not cap the upload
	share       shareState   // how fast the non-torrent downloads take from lim
	debridBytes atomic.Int64 // bytes the debrid downloads received, for the statistics of the protocol
	caps        categoryCaps // per-category speed caps (GONZBD-137)
	scopes      scopeState   // schedule rules scoped to categories (GONZBD-144)
	mem         *sem
	budget      atomic.Pointer[BudgetInfo] // how the memory budget was sized (GONZBD-259)
	health      *health                    // per-server connection health (GONZBD-107)
	prio        flushPrio                  // final flushes in progress (GONZBD-112)

	mu      sync.Mutex
	running map[string]*runHandle
	forced  map[string]bool      // jobs forced to start (see Force)
	runs    map[*jobRun]struct{} // prepared runs, for Pressure
	slots   map[string]*sem
	idle    idleTracker // servers whose connections no running job uses (spill.go)
	fair    fairState   // the turns of the owners (fair.go)
	seq     atomic.Int64

	quiesced atomic.Bool // no job starts (see Quiesce)
	propMu   sync.Mutex  // guards the cached propagation delay
	propVal  time.Duration
	propAt   time.Time
	propRead bool
	startMu  sync.Mutex
	startWhy string      // why starting is held for lack of space; "" when it is not
	waived   atomic.Bool // "resume anyway": only the hard floor holds intake until space returns

	pauseMu sync.Mutex
	paused  bool
	resume  chan struct{}

	// wake asks Run for a scheduling pass now instead of at the next tick.
	wake chan struct{}

	st         *stats
	bufs       sync.Pool    // article buffers, see getBuf
	bufsOut    atomic.Int64 // buffers taken from the pool and not yet returned
	releasedAt atomic.Int64 // unix nanos of the last releaseIdleMemory
	gates      gates        // final checkpoints in flight (gate.go)
	space      *spaceGuard

	// Observability for tests.
	buffered, peakBuffered atomic.Int64 // decoded bytes held between decode and write
	ckptWrites             atomic.Int64 // checkpoint transactions committed
	syncfsCalls            atomic.Int64 // checkpoints made durable by one syncfs instead of an fsync per file

	// Test hooks; set before Run.
	wrapWriter func(io.WriterAt) io.WriterAt            // wraps every file writer
	crash      bool                                     // shutdown skips the final checkpoint and leaves jobs downloading
	par2Parse  func(paths ...string) (*par2.Set, error) // reads PAR2 index files; default par2.ParseFiles
	noInline   bool                                     // disables inline PAR2 handling (benchmark baseline)
	noSpill    bool                                     // disables idle-server spill (tests of the stalled-job count)
}

type runHandle struct {
	catKey string // PolicyKey of the job's category
	owner  int64  // the user that owns the job (job.OwnerID)
	kind   job.Kind
	cancel context.CancelCauseFunc
	done   chan struct{}
	// run is the job's run once it is prepared; nil before.
	run atomic.Pointer[jobRun]
	// stopped is set once an admitter asked the run to stop (admit.go), so
	// it is asked once.
	stopped atomic.Int32
	// released is set once the job's fetching is over: the job no longer
	// counts against MaxActiveJobs while it flushes, closes and hands off.
	released atomic.Bool
}

// Wake asks the scheduler for a pass right away: a job was queued or a slot
// came free. Calls made while a pass is pending collapse into one. The poll
// tick stays as the safety net for changes nobody announces.
func (e *Engine) Wake() {
	select {
	case e.wake <- struct{}{}:
	default:
	}
}

// releaseSlot lets the next queued job start downloading. The job keeps its
// run handle, so Cancel and shutdown still reach it.
// DebridBytes is the number of bytes the debrid downloads have received since the engine started:
// the counter the statistics and the speed graph read for the protocol debrid.
func (e *Engine) DebridBytes() int64 { return e.debridBytes.Load() }

func (e *Engine) releaseSlot(id string) {
	e.mu.Lock()
	h := e.running[id]
	e.mu.Unlock()
	if h != nil {
		h.released.Store(true)
		e.Wake()
	}
}

// New returns an Engine. It does no I/O.
func New(o Options) *Engine {
	if o.MemoryBudget <= 0 {
		o.MemoryBudget = 256 << 20
	}
	if o.MaxActiveJobs <= 0 {
		o.MaxActiveJobs = 1
	}
	if o.IdleSpillAfter == 0 {
		o.IdleSpillAfter = 3 * time.Second
	}
	if o.CheckpointInterval <= 0 {
		o.CheckpointInterval = 5 * time.Second
	}
	if o.CheckpointBatch <= 0 {
		o.CheckpointBatch = 2000
	}
	if o.CheckpointBytes <= 0 {
		o.CheckpointBytes = 64 << 20
	}
	if o.FsyncLag == 0 {
		o.FsyncLag = 5 * time.Second
	}
	if o.FsyncLagBytes <= 0 {
		o.FsyncLagBytes = 512 << 20
	}
	if o.MaxAttempts <= 0 {
		o.MaxAttempts = 3
	}
	if o.Backoff <= 0 {
		o.Backoff = 500 * time.Millisecond
	}
	if o.ProgressInterval <= 0 {
		o.ProgressInterval = 500 * time.Millisecond
	}
	if o.SpaceCheckInterval <= 0 {
		o.SpaceCheckInterval = time.Second
	}
	if o.FreeSpace == nil {
		o.FreeSpace = storage.FreeSpace
	}
	if o.Folders == nil {
		o.Folders = storage.NewFolders(storage.Settings{
			IncompleteDir: o.IncompleteDir, CompleteDir: o.CompleteDir,
			MinFreeBytes: o.MinFreeIncomplete, MinFreeCompleteBytes: o.MinFreeComplete,
		})
	}
	log := o.Logger
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	e := &Engine{
		o: o, log: log,
		lim:       &limiter{},
		usenetLim: &limiter{},
		directLim: &limiter{},
		httpLim:   &limiter{},
		remoteLim: &limiter{},
		debridLim: &limiter{},
		mem:       newSem(o.MemoryBudget),
		running:   map[string]*runHandle{},
		forced:    map[string]bool{},
		runs:      map[*jobRun]struct{}{},
		slots:     map[string]*sem{},
		resume:    make(chan struct{}),
		wake:      make(chan struct{}, 1),
		space:     newSpaceGuard(o.FreeSpace, o.SpaceCheckInterval),
		st:        newStats(o.DisableStats),
		health:    newHealth(log, o.DownAfter, o.DownBase, o.DownMax, o.DownGiveUp),
	}
	if o.OptionalBase > 0 {
		e.health.optBase = o.OptionalBase
	}
	if o.OptionalMax > 0 {
		e.health.optMax = o.OptionalMax
	}
	e.bufs.New = func() any { return new([]byte) }
	e.wrapWriter = o.WrapWriter
	return e
}

// SetBandwidthLimit caps decoded throughput across all jobs; 0 is unlimited.
// Running downloads pick the new value up within one limiter step (100ms).
// With Options.Limits the limits are read from there (the caller stored the
// change before it called), and bytesPerSec is not used.
func (e *Engine) SetBandwidthLimit(bytesPerSec int64) {
	if e.o.Limits != nil {
		e.refreshLimits()
		return
	}
	e.lim.setRate(bytesPerSec)
}

// RefreshLimits reads the limits from Options.Limits at once, after a change of the settings.
func (e *Engine) RefreshLimits() { e.refreshLimits() }

// SpeedLimits are the limits in force in bytes per second, 0 for none (GONZBD-251).
type SpeedLimits struct {
	// Global caps every download of every protocol together. Torrents share it with the others
	// (torrentLimits); the other limits are for the group alone.
	Global int64
	// Usenet caps the NZB jobs, Direct the web file, remote file and debrid jobs together (a ceiling
	// over HTTP, Remote and Debrid, which cap their own protocol), Torrent the torrent client's
	// download, TorrentUp its upload.
	Usenet, Direct, HTTP, Remote, Debrid, Torrent, TorrentUp int64
}

// refreshLimits reads Options.Limits into the limiters.
func (e *Engine) refreshLimits() {
	if e.o.Limits == nil {
		return
	}
	l := e.o.Limits()
	e.lim.setRate(l.Global)
	e.usenetLim.setRate(l.Usenet)
	e.directLim.setRate(l.Direct)
	e.httpLim.setRate(l.HTTP)
	e.remoteLim.setRate(l.Remote)
	e.debridLim.setRate(l.Debrid)
	e.torrentDown.Store(max(l.Torrent, 0))
	e.torrentUp.Store(max(l.TorrentUp, 0))
}

// DownloadsPaused reports whether issuing new fetches is paused.
func (e *Engine) DownloadsPaused() bool {
	e.pauseMu.Lock()
	defer e.pauseMu.Unlock()
	return e.paused
}

// PauseDownloads stops (true) or resumes (false) issuing new fetches.
// Fetches already in flight finish and are written. Jobs stay in the
// downloading state while paused: a global pause is not a per-job state, and
// keeping them there means resuming needs no state change or queue
// re-selection. Progress events report Paused.
func (e *Engine) PauseDownloads(paused bool) {
	e.pauseMu.Lock()
	defer e.pauseMu.Unlock()
	if e.paused == paused {
		return
	}
	e.paused = paused
	if !paused {
		close(e.resume)
		e.resume = make(chan struct{})
	}
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (e *Engine) isPaused() bool {
	e.pauseMu.Lock()
	defer e.pauseMu.Unlock()
	return e.paused
}

// eligible returns the currently eligible servers ordered by rank, then ID.
func (e *Engine) eligible() []dl.Server {
	if e.o.Servers == nil {
		return nil
	}
	s := slices.Clone(e.o.Servers.Eligible())
	slices.SortStableFunc(s, func(a, b dl.Server) int {
		if ra, rb := rankOf(a), rankOf(b); ra != rb {
			if ra < rb {
				return -1
			}
			return 1
		}
		switch {
		case a.ID < b.ID:
			return -1
		case a.ID > b.ID:
			return 1
		}
		return 0
	})
	return s
}

// rankOf orders servers: every primary before any fallback, then by priority.
func rankOf(s dl.Server) int64 {
	r := int64(s.Priority)
	if s.Fallback {
		r += 1 << 40
	}
	return r
}

// slotSem returns the engine-wide request limiter of a server, so several
// active jobs together never exceed its Slots.
func (e *Engine) slotSem(s dl.Server) *sem {
	e.mu.Lock()
	defer e.mu.Unlock()
	m := e.slots[s.ID]
	if m == nil {
		m = newSem(int64(max(s.Slots, 1)))
		e.slots[s.ID] = m
	} else {
		m.setCap(int64(max(s.Slots, 1)))
	}
	return m
}

func (e *Engine) addBuffered(n int64) {
	cur := e.buffered.Add(n)
	for {
		p := e.peakBuffered.Load()
		if cur <= p || e.peakBuffered.CompareAndSwap(p, cur) {
			return
		}
	}
}

// Run downloads queued jobs until ctx ends. Every poll interval it starts as
// many queued jobs as MaxActiveJobs allows, in queue order (higher Priority
// first, then List order). On cancellation it checkpoints, returns running
// jobs to the queue and returns once they have stopped.
func (e *Engine) Run(ctx context.Context) error {
	var wg sync.WaitGroup
	defer wg.Wait()
	// Nothing runs yet, so jobs still waiting for space were interrupted by
	// a restart: queue them again, their checkpoints resume the download.
	e.requeueWaiting(ctx)
	if err := storage.CleanStaging(e.o.Folders.Complete()); err != nil {
		e.log.Warn("engine: removing stale staging directories", "err", err)
	}
	t := time.NewTicker(pollInterval)
	defer t.Stop()
	for {
		e.refreshLimits() // a limit changed in the settings or by a schedule reaches running jobs within a tick
		if err := e.startJobs(ctx, &wg); err != nil && ctx.Err() == nil {
			e.log.Error("engine: scheduling jobs", "err", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		case <-e.wake:
		}
	}
}

func (e *Engine) requeueWaiting(ctx context.Context) {
	waiting, err := e.o.Jobs.List(ctx, job.ListFilter{States: []job.State{job.WaitingForSpace}})
	if err != nil {
		e.log.Warn("engine: listing jobs waiting for space", "err", err)
		return
	}
	for _, j := range waiting {
		if err := e.o.Jobs.Transition(ctx, j.ID, job.Queued, ""); err != nil {
			e.log.Warn("engine: requeueing job that was waiting for space", "job", j.ID, "err", err)
		}
	}
}

func (e *Engine) startJobs(ctx context.Context, wg *sync.WaitGroup) error {
	// Read the category settings on every tick (cached for a second), so a
	// changed speed cap reaches jobs that are already running.
	pol := e.refreshCategories(ctx, false)
	if e.quiesced.Load() {
		return nil
	}
	// A hold for lack of space keeps back new jobs. Forced jobs pass it (they
	// run down to the hard floor, see Force), and so do jobs that already
	// have data: they are in progress, not new, and wait for space in
	// waiting_for_space with their files kept.
	held := e.checkStartHold()
	maxJobs := e.o.MaxActiveJobs
	if e.o.MaxJobs != nil {
		maxJobs = min(max(e.o.MaxJobs(), 1), hardMaxJobs)
	}
	e.mu.Lock()
	free := maxJobs
	active := 0
	now := time.Now().UnixNano()
	paused := e.isPaused() // a global pause stalls every job: none leaves the count
	var refused []*runHandle
	for id, h := range e.running {
		// A run a category rule holds back does not occupy a slot: it would
		// keep the other categories from downloading.
		if !h.released.Load() && !e.heldByCategory(h.catKey, e.forced[id]) {
			active++
			if len(e.o.Admitters) > 0 && h.stopped.Load() == 0 {
				refused = append(refused, h)
			}
			// A job that has used no connection for IdleSpillAfter is stalled
			// and does not count against the setting (see spill.go).
			if r := h.run.Load(); r != nil && e.o.IdleSpillAfter > 0 && !paused &&
				(now-r.lastClaim.Load() > int64(e.o.IdleSpillAfter) || r.throttledByLimit(now)) {
				continue
			}
			free--
		}
	}
	if active >= hardMaxJobs {
		free = 0
	}
	forced := len(e.forced) > 0
	e.mu.Unlock()
	// A running job an admitter refuses (a user's allowance used up) stops
	// after its final checkpoint and returns to the queue, where it is held.
	for _, h := range refused {
		if e.refusedRunning(h.owner) && h.stopped.CompareAndSwap(0, 1) {
			h.cancel(errAdmissionHold)
		}
	}
	if free <= 0 && !held && e.spill(active) {
		free = 1 // the running jobs leave connections idle: use them for the next job
	}
	if free <= 0 && !forced && !held {
		return nil
	}
	queued, err := e.o.Jobs.List(ctx, job.ListFilter{States: []job.State{job.Queued}})
	if err != nil {
		return err
	}
	pick := e.pickNext(queued, pol, free, held)
	for {
		j, ok := pick.next()
		if !ok {
			break
		}
		if err := e.o.Jobs.Transition(ctx, j.ID, job.Downloading, ""); err != nil {
			e.log.Warn("engine: cannot start job", "job", j.ID, "err", err)
			continue
		}
		pick.started(j)
		jc, cancel := context.WithCancelCause(ctx)
		h := &runHandle{catKey: policyKey(j.Category), owner: j.OwnerID, kind: j.Kind, cancel: cancel, done: make(chan struct{})}
		e.mu.Lock()
		e.running[j.ID] = h
		e.mu.Unlock()
		e.st.activeJobs.Add(1)
		wg.Go(func() {
			defer func() {
				e.st.activeJobs.Add(-1)
				e.mu.Lock()
				delete(e.running, j.ID)
				e.mu.Unlock()
				cancel(nil)
				close(h.done)
			}()
			e.runJob(jc, j)
		})
		wg.Go(func() { e.watchState(jc, j.ID, h) })
	}
	return nil
}

// watchState stops a running job once its stored state is no longer
// downloading, for example after the API paused it.
func (e *Engine) watchState(ctx context.Context, id string, h *runHandle) {
	t := time.NewTicker(stateWatchInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-h.done:
			return
		case <-t.C:
		}
		cur, err := e.o.Jobs.Get(ctx, id)
		if err != nil {
			continue
		}
		if cur.State != job.Downloading && cur.State != job.WaitingForSpace {
			h.cancel(errLeftDownloading)
			return
		}
		// A changed speed limit reaches the running job within this interval.
		if r := h.run.Load(); r != nil {
			r.setSpeedLimit(cur.SpeedLimit)
		}
	}
}

// Cancel stops the job's work, moves it to cancelled and removes its
// checkpoints. Its incomplete directory is deleted only when deleteData is
// set; the engine never touches anything outside IncompleteDir/<jobID>.
func (e *Engine) Cancel(ctx context.Context, jobID string, deleteData bool) error {
	if jobID == "" || filepath.Base(jobID) != jobID || jobID == "." || jobID == ".." {
		return fmt.Errorf("engine: cancel: invalid job id %q", jobID)
	}
	e.mu.Lock()
	h := e.running[jobID]
	delete(e.forced, jobID)
	e.mu.Unlock()
	if h != nil {
		h.cancel(errCancelled)
		select {
		case <-h.done:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if err := e.o.Jobs.Transition(ctx, jobID, job.Cancelled, "cancelled"); err != nil {
		return err
	}
	if err := e.deleteCheckpoints(ctx, jobID); err != nil {
		return err
	}
	if deleteData {
		if err := e.removeJobDir(jobID); err != nil {
			return fmt.Errorf("engine: delete data of %s: %w", jobID, err)
		}
	}
	return nil
}

// ServerHealth reports the servers that recently failed to connect: down
// ones are skipped while another server can serve (GONZBD-107).
func (e *Engine) ServerHealth() []ServerHealth { return e.health.snapshot() }

const (
	// bufHeadroom covers what a segment's declared size can leave out: the
	// yEnc header, part and trailer lines and a few stray lines. Dot-stuffing
	// only ever adds bytes on the wire, which the reader removes.
	bufHeadroom = 2 << 10
	// bufPresizeMax bounds the up-front allocation for a size taken from an
	// NZB: a larger article still works, the reader grows the buffer.
	bufPresizeMax = 4 << 20
	// bufKeepMax is the largest buffer worth pooling.
	bufKeepMax = 8 << 20
	bufRound   = 4 << 10
)

// getBuf returns an empty article buffer with room for an article the NZB
// declares as declared bytes, so the reader fills it without growing it. A
// pooled buffer that is too small is dropped for a right-sized one; with the
// near-uniform article sizes of real posts the pool settles on one size.
func (e *Engine) getBuf(declared int64) *[]byte {
	e.bufsOut.Add(1)
	want := int(min(max(declared, 0), bufPresizeMax)) + bufHeadroom
	bp := e.bufs.Get().(*[]byte)
	if cap(*bp) < want {
		*bp = make([]byte, 0, (want+bufRound-1)/bufRound*bufRound)
	}
	*bp = (*bp)[:0]
	return bp
}

// putBuf returns a buffer from getBuf, wherever its article ended.
func (e *Engine) putBuf(bp *[]byte) {
	e.bufsOut.Add(-1)
	if cap(*bp) <= bufKeepMax {
		*bp = (*bp)[:0]
		e.bufs.Put(bp)
	}
}
