package remotedl

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzbd/internal/backup/remote"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/store"
)

// Options configure a Downloader.
type Options struct {
	Store   *store.Store
	Jobs    *job.Repo
	Sources *Sources
	// Env is what the clients take from the running application: the outbound proxy of S3 and WebDAV.
	// Nil connects directly.
	Env func() remote.Env
	// Open connects to a source; nil uses remote.OpenTree (a seam for tests).
	Open   func(ctx context.Context, kind string, c remote.Config, s remote.Secrets, env remote.Env) (remote.Tree, error)
	Logger *slog.Logger
	// StallTimeout ends a transfer that delivers nothing for this long; default 30s.
	StallTimeout time.Duration
	// MaxAttempts is how often a transfer is tried again, on a new connection, after a transient
	// error; default 3.
	MaxAttempts int
	// Backoff is the base of the exponential delay between those attempts; default 500ms.
	Backoff time.Duration
	// SyncFile, when set, replaces the fsync of a file at checkpoints (a seam for tests of the order
	// "file durable, then progress committed").
	SyncFile func(*os.File) error
	// BeforeVerify, when set, is called with the job's folder after every file was fetched and before
	// their sizes are checked (a seam for tests of that check).
	BeforeVerify func(dir string)
}

const copyBuf = 128 << 10

// Downloader downloads the files of remote jobs. Create it with New; it is safe for concurrent use by
// the jobs the engine runs.
type Downloader struct {
	o   Options
	log *slog.Logger

	bytes atomic.Int64 // cumulative bytes received, for the statistics of the protocol

	mu      sync.Mutex
	sources map[string]*sem
	bufs    sync.Pool
}

// New returns a Downloader. It does no I/O.
func New(o Options) *Downloader {
	if o.Logger == nil {
		o.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if o.StallTimeout <= 0 {
		o.StallTimeout = 30 * time.Second
	}
	if o.MaxAttempts <= 0 {
		o.MaxAttempts = 3
	}
	if o.Backoff <= 0 {
		o.Backoff = 500 * time.Millisecond
	}
	if o.Open == nil {
		o.Open = remote.OpenTree
	}
	d := &Downloader{o: o, log: o.Logger, sources: map[string]*sem{}}
	d.bufs.New = func() any { b := make([]byte, copyBuf); return &b }
	return d
}

// Bytes is the number of bytes this downloader has received since it started: the counter the
// statistics and the speed graph read for the protocol remote. Never per read.
func (d *Downloader) Bytes() int64 { return d.bytes.Load() }

// Peak is the most transfers that were open to the source at once (read by the tests).
func (d *Downloader) Peak(sourceID string) int {
	d.mu.Lock()
	s := d.sources[sourceID]
	d.mu.Unlock()
	if s == nil {
		return 0
	}
	return s.peakUsed()
}

func (d *Downloader) sem(src Source) *sem {
	d.mu.Lock()
	defer d.mu.Unlock()
	s := d.sources[src.ID]
	if s == nil {
		s = newSem(src.MaxParallel)
		d.sources[src.ID] = s
	} else {
		s.setCap(src.MaxParallel)
	}
	return s
}

// Request is one run of a remote job.
type Request struct {
	JobID string
	Name  string
	// Dir is the job's folder; it is created when it does not exist.
	Dir string
	// Throttle is called with the bytes just received and returns when the caller's bandwidth limits
	// allow more; the engine applies the global, protocol, category and job limits there, and a
	// pause. A non-nil error (the context ended) stops the download.
	Throttle func(ctx context.Context, n int64) error
	// Progress receives the aggregate state at most every ProgressInterval (default 500ms), never per
	// read.
	Progress         func(Progress)
	ProgressInterval time.Duration
	// CheckpointInterval bounds how long received bytes wait for their fsync and commit (default 5s).
	CheckpointInterval time.Duration
	// Usage receives the bytes downloaded since the last call, at the progress interval and when the
	// run ends.
	Usage func(n int64)
}

// Progress is the state of a running download.
type Progress struct {
	BytesDone  int64 // bytes of the files that are in place
	BytesTotal int64
	Run        int64 // bytes received by this run
	Streams    int   // transfers open now
	FilesDone  int
	FilesTotal int
}

// Result is a verified download.
type Result struct {
	Size  int64
	Files int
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

// errChanged means the remote file is not the one that was being fetched.
var errChanged = errors.New("the file changed on the server")

// run is the state of one Run.
type run struct {
	d    *Downloader
	req  Request
	src  Source
	rs   job.RemoteSource
	plan jobPlan
	rows []*fileRow

	total    atomic.Int64
	inPlace  atomic.Int64 // bytes of the files that are on disk
	received atomic.Int64 // bytes received by this run
	usage    atomic.Int64 // bytes of received not yet reported to Usage
	streams  atomic.Int32
	files    atomic.Int32 // files complete
}

// Run downloads what the job names into req.Dir and checks the size of every file. It returns a
// *FailError for a failure that ends the job, and the context's error when ctx ended first (the
// progress is checkpointed, and the next run continues it).
func (d *Downloader) Run(ctx context.Context, req Request) (Result, error) {
	rs, err := d.o.Jobs.RemoteSource(ctx, req.JobID)
	if err != nil {
		return Result{}, err
	}
	src, err := d.o.Sources.Get(ctx, rs.SourceID)
	if errors.Is(err, ErrNoSource) {
		return Result{}, fail("the remote source of this job was removed: add it again in Settings and retry")
	}
	if err != nil {
		return Result{}, err
	}
	if err := os.MkdirAll(req.Dir, 0o755); err != nil { //nolint:gosec // downloads are meant to be readable
		return Result{}, fail("cannot create the job folder: %s", err)
	}
	if req.ProgressInterval <= 0 {
		req.ProgressInterval = 500 * time.Millisecond
	}
	if req.CheckpointInterval <= 0 {
		req.CheckpointInterval = 5 * time.Second
	}
	plan, err := loadPlan(ctx, d.o.Store, req.JobID)
	if err != nil {
		return Result{}, err
	}
	r := &run{d: d, req: req, src: src, rs: rs, plan: plan}
	if !plan.planned {
		if err := r.makePlan(ctx); err != nil {
			return Result{}, err
		}
	}
	if r.rows, err = loadFiles(ctx, d.o.Store, req.JobID); err != nil {
		return Result{}, err
	}
	r.reconcile()
	res, err := r.do(ctx)
	r.reportUsage()
	return res, err
}

// scrub removes the credentials of the source from an error before it is shown.
func (r *run) scrub(err error) string { return Scrub(err, r.src.Secrets).Error() }

// connect opens the source, trying again a few times: a server that is briefly unreachable does not
// fail a job at once.
func (r *run) connect(ctx context.Context) (remote.Tree, error) {
	var env remote.Env
	if r.d.o.Env != nil {
		env = r.d.o.Env()
	}
	var last error
	for attempt := 1; attempt <= r.d.o.MaxAttempts; attempt++ {
		tr, err := r.d.o.Open(ctx, r.src.Kind, r.src.Config, r.src.Secrets, env)
		if err == nil {
			return tr, nil
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		var fe *remote.FieldError
		if errors.As(err, &fe) {
			return nil, fail("the remote source %q is not usable: %s", r.src.Name, fe.Msg)
		}
		last = err
		if err := r.sleep(ctx, attempt); err != nil {
			return nil, err
		}
	}
	return nil, fail("cannot connect to the remote source %q: %s", r.src.Name, r.scrub(last))
}

func (r *run) sleep(ctx context.Context, attempt int) error {
	t := time.NewTimer(r.d.o.Backoff << (attempt - 1))
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// remotePath is where a file of the job is on the server, relative to the source's root.
func (r *run) remotePath(f *fileRow) string { return remoteFilePath(r.rs.Path, r.plan.isDir, f.rel) }

// remoteFilePath is where the file rel of a job on path is on the server.
func remoteFilePath(path string, isDir bool, rel string) string {
	if !isDir {
		return path
	}
	if path == "" {
		return rel
	}
	return path + "/" + rel
}

// makePlan lists what the job's path holds and records it, once.
func (r *run) makePlan(ctx context.Context) error {
	tr, err := r.connect(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tr.Close() }()
	p, err := Walk(ctx, tr, r.rs.Path)
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case errors.Is(err, remote.ErrNotFound):
		return fail("%q is not on the remote source %q", r.rs.Path, r.src.Name)
	case err != nil:
		return fail("cannot list %q on the remote source %q: %s", r.rs.Path, r.src.Name, r.scrub(err))
	case p.Dir && len(p.Files) == 0:
		return fail("the folder %q on the remote source %q holds no files", r.rs.Path, r.src.Name)
	}
	if err := savePlan(ctx, r.d.o.Store, r.req.JobID, p.Dir, p.Files); err != nil {
		return err
	}
	r.plan = jobPlan{planned: true, isDir: p.Dir}
	if err := r.d.o.Jobs.SetBytes(ctx, r.req.JobID, p.Total()); err != nil {
		r.d.log.Warn("remotedl: recording the size", "job", r.req.JobID, "err", err)
	}
	return nil
}

// localPath is where a file is written in the job's folder: always inside it.
func (r *run) localPath(f *fileRow) (string, error) {
	rel := filepath.FromSlash(f.rel)
	if f.rel == "" || !filepath.IsLocal(rel) {
		return "", fail("the name %q cannot be written inside the job folder", strings.Map(printableRune, f.rel))
	}
	return filepath.Join(r.req.Dir, rel), nil
}

// reconcile trusts a complete file only if it is still on disk at its listed size, and a partial one
// only as far as the bytes that were fsynced; whatever is not there is fetched again.
func (r *run) reconcile() {
	var total, in int64
	for _, f := range r.rows {
		total += f.size
		p, err := r.localPath(f)
		fi, serr := os.Lstat(p)
		switch {
		case err != nil || serr != nil || !fi.Mode().IsRegular():
			f.complete, f.done, f.pos = false, 0, 0
		case f.complete && fi.Size() != f.size:
			f.complete, f.done, f.pos = false, 0, 0
		case !f.complete && fi.Size() < f.done:
			f.done, f.pos = 0, 0
		}
		if f.complete {
			f.pos = f.size
			r.files.Add(1)
		}
		in += f.pos
	}
	r.total.Store(total)
	r.inPlace.Store(in)
}

func (r *run) do(ctx context.Context) (Result, error) {
	var todo []*fileRow
	for _, f := range r.rows {
		if !f.complete {
			todo = append(todo, f)
		}
	}
	r.progress()
	if len(todo) > 0 {
		if err := r.fetchAll(ctx, todo); err != nil {
			return Result{}, err
		}
	}
	if h := r.d.o.BeforeVerify; h != nil {
		h(r.req.Dir)
	}
	// The size of every file on disk is the size the server listed: nothing else is handed on.
	for _, f := range r.rows {
		p, err := r.localPath(f)
		if err != nil {
			return Result{}, err
		}
		fi, serr := os.Lstat(p)
		if serr != nil || !fi.Mode().IsRegular() || fi.Size() != f.size {
			got := "missing"
			if serr == nil {
				got = fmt.Sprintf("%d bytes", fi.Size())
			}
			r.forget(ctx, f)
			return Result{}, fail("%s is %s on disk but the server listed %d bytes: it was not published", f.rel, got, f.size)
		}
	}
	r.progress()
	return Result{Size: r.total.Load(), Files: len(r.rows)}, nil
}

// forget makes a file that failed its size check be fetched again by the next run.
func (r *run) forget(ctx context.Context, f *fileRow) {
	f.complete, f.done, f.pos = false, 0, 0
	if err := saveProgress(context.WithoutCancel(ctx), r.d.o.Store, r.req.JobID, f, 0, false); err != nil {
		r.d.log.Warn("remotedl: forgetting a file", "job", r.req.JobID, "err", err)
	}
}

func (r *run) snapshot() Progress {
	return Progress{
		BytesDone: r.inPlace.Load(), BytesTotal: r.total.Load(), Run: r.received.Load(), Streams: int(r.streams.Load()),
		FilesDone: int(r.files.Load()), FilesTotal: len(r.rows),
	}
}

func (r *run) progress() {
	if r.req.Progress != nil {
		r.req.Progress(r.snapshot())
	}
}

func (r *run) reportUsage() {
	if n := r.usage.Swap(0); n > 0 && r.req.Usage != nil {
		r.req.Usage(n)
	}
}

// fetchAll fetches todo with as many transfers at once as the source allows. The first error stops the
// others.
func (r *run) fetchAll(ctx context.Context, todo []*fileRow) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	n := min(r.src.MaxParallel, len(todo))
	queue := make(chan *fileRow, len(todo))
	for _, f := range todo {
		queue <- f
	}
	close(queue)
	tick := time.NewTicker(r.req.ProgressInterval)
	defer tick.Stop()
	stop := make(chan struct{})
	var ticker sync.WaitGroup
	ticker.Add(1)
	go func() {
		defer ticker.Done()
		for {
			select {
			case <-tick.C:
				r.progress()
				r.reportUsage()
			case <-stop:
				return
			}
		}
	}()
	var wg sync.WaitGroup
	var first error
	var once sync.Once
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := r.worker(ctx, queue); err != nil {
				once.Do(func() { first = err; cancel(err) })
			}
		}()
	}
	wg.Wait()
	close(stop)
	ticker.Wait()
	if first != nil {
		return first
	}
	return ctx.Err()
}

// worker owns one connection to the source and fetches files from queue until it is empty. It holds one
// of the source's transfer slots for as long as it runs.
func (r *run) worker(ctx context.Context, queue <-chan *fileRow) error {
	sm := r.d.sem(r.src)
	if err := sm.acquire(ctx); err != nil {
		return err
	}
	defer sm.release()
	var tr remote.Tree
	defer func() {
		if tr != nil {
			_ = tr.Close()
		}
	}()
	for f := range queue {
		if err := ctx.Err(); err != nil {
			return context.Cause(ctx)
		}
		if err := r.fetch(ctx, &tr, f); err != nil {
			return err
		}
	}
	return nil
}

// fetch brings one file in, again on a new connection after a transient error and from the bytes
// already on disk.
func (r *run) fetch(ctx context.Context, tr *remote.Tree, f *fileRow) error {
	changes := 0
	for attempt := 1; ; {
		if *tr == nil {
			t, err := r.connect(ctx)
			if err != nil {
				return err
			}
			*tr = t
		}
		err := r.transfer(ctx, *tr, f)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return context.Cause(ctx)
		}
		var fe *FailError
		switch {
		case errors.As(err, &fe):
			return fe
		case errors.Is(err, remote.ErrNotFound):
			return fail("%s is not on the remote source %q any more", f.rel, r.src.Name)
		case errors.Is(err, errChanged):
			if changes++; changes > 2 {
				return fail("%s keeps changing on the server while it is fetched", f.rel)
			}
			continue // the next try starts over with what the server says now
		}
		_ = (*tr).Close()
		*tr = nil
		if attempt >= r.d.o.MaxAttempts {
			return fail("fetching %s failed: %s", f.rel, r.scrub(err))
		}
		r.d.log.Warn("remotedl: transfer failed, trying again", "job", r.req.JobID, "file", f.rel, "attempt", attempt, "err", r.scrub(err))
		if err := r.sleep(ctx, attempt); err != nil {
			return err
		}
		attempt++
	}
}

func sameTime(a, b time.Time) bool {
	return a.IsZero() || b.IsZero() || a.Unix() == b.Unix()
}

func (r *run) syncFile(f *os.File) error {
	if r.d.o.SyncFile != nil {
		return r.d.o.SyncFile(f)
	}
	return f.Sync()
}

// transfer fetches the rest of f: from f.pos to its size.
func (r *run) transfer(ctx context.Context, tr remote.Tree, f *fileRow) (err error) {
	local, err := r.localPath(f)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(local), 0o755); err != nil { //nolint:gosec // downloads are meant to be readable
		return fail("cannot create the folder for %s: %s", f.rel, err)
	}
	if fi, err := os.Lstat(local); err == nil && !fi.Mode().IsRegular() {
		return fail("%s exists in the job folder and is not a file", f.rel)
	}
	fh, err := os.OpenFile(local, os.O_RDWR|os.O_CREATE, 0o644) //nolint:gosec // downloads are meant to be readable
	if err != nil {
		return fail("cannot write %s: %s", f.rel, err)
	}
	defer func() { _ = fh.Close() }()
	rpath := r.remotePath(f)

	cur, err := tr.Stat(ctx, rpath)
	if err != nil {
		return err
	}
	if cur.Dir {
		return fail("%s is a folder on the server now", rpath)
	}
	if cur.Size != f.size || (r.src.Kind != remote.KindFTP && !sameTime(cur.ModTime, f.mtime)) {
		// It is not the file that was listed (or that the checkpoints describe): start it over.
		r.d.log.Info("remotedl: the file changed on the server, starting it over", "job", r.req.JobID, "file", f.rel)
		r.inPlace.Add(-f.pos)
		r.total.Add(cur.Size - f.size)
		f.size, f.mtime, f.pos, f.done = cur.Size, cur.ModTime, 0, 0
		if err := saveProgress(context.WithoutCancel(ctx), r.d.o.Store, r.req.JobID, f, 0, false); err != nil {
			return err
		}
	}
	if fi, err := fh.Stat(); err != nil || fi.Size() != f.pos {
		if err := fh.Truncate(f.pos); err != nil {
			return fail("cannot write %s: %s", f.rel, err)
		}
	}

	lastSync := time.Now()
	checkpoint := func() error {
		if f.pos == f.done {
			return nil
		}
		if err := r.syncFile(fh); err != nil {
			return fail("cannot write %s: %s", f.rel, err)
		}
		if err := saveProgress(context.WithoutCancel(ctx), r.d.o.Store, r.req.JobID, f, f.pos, false); err != nil {
			return err
		}
		f.done = f.pos
		lastSync = time.Now()
		return nil
	}
	// Whatever happens, what is on disk is committed, so the next run does not fetch it again.
	defer func() {
		if cerr := checkpoint(); cerr != nil && err == nil {
			err = cerr
		}
	}()

	if f.pos < f.size {
		if err := r.copyIn(ctx, tr, rpath, fh, f, checkpoint, &lastSync); err != nil {
			return err
		}
	}
	if f.pos != f.size {
		return fmt.Errorf("the transfer of %s ended at %d of %d bytes", f.rel, f.pos, f.size)
	}
	// The file is whole: it must still be the file that was listed.
	after, err := tr.Stat(ctx, rpath)
	if err != nil {
		return err
	}
	if after.Size != f.size || (r.src.Kind != remote.KindFTP && !sameTime(after.ModTime, f.mtime)) {
		return errChanged
	}
	if err := r.syncFile(fh); err != nil {
		return fail("cannot write %s: %s", f.rel, err)
	}
	if err := saveProgress(context.WithoutCancel(ctx), r.d.o.Store, r.req.JobID, f, f.size, true); err != nil {
		return err
	}
	f.done, f.complete = f.size, true
	r.files.Add(1)
	return nil
}

// copyIn reads f from the server from f.pos and writes it at its place in the file.
func (r *run) copyIn(ctx context.Context, tr remote.Tree, rpath string, fh *os.File, f *fileRow, checkpoint func() error, lastSync *time.Time) error {
	rc, err := tr.OpenAt(ctx, rpath, f.pos)
	if err != nil {
		return err
	}
	// A transfer that delivers nothing for StallTimeout is closed under its reader.
	stall := time.AfterFunc(r.d.o.StallTimeout, func() { _ = rc.Close() })
	defer stall.Stop()
	defer func() { _ = rc.Close() }()
	r.streams.Add(1)
	defer r.streams.Add(-1)
	bp := r.d.bufs.Get().(*[]byte)
	defer r.d.bufs.Put(bp)
	buf := *bp
	for f.pos < f.size {
		want := buf
		if rest := f.size - f.pos; int64(len(want)) > rest {
			want = want[:rest]
		}
		n, rerr := rc.Read(want)
		if n > 0 {
			stall.Reset(r.d.o.StallTimeout)
			if r.req.Throttle != nil {
				if err := r.req.Throttle(ctx, int64(n)); err != nil {
					return err
				}
			}
			if _, err := fh.WriteAt(want[:n], f.pos); err != nil {
				return fail("cannot write %s: %s", f.rel, err)
			}
			f.pos += int64(n)
			r.inPlace.Add(int64(n))
			r.received.Add(int64(n))
			r.usage.Add(int64(n))
			r.d.bytes.Add(int64(n))
			if time.Since(*lastSync) >= r.req.CheckpointInterval {
				if err := checkpoint(); err != nil {
					return err
				}
			}
		}
		if rerr != nil {
			if errors.Is(rerr, io.EOF) {
				break
			}
			return rerr
		}
	}
	if f.pos == f.size {
		// The server must have nothing more: a file that grew while it was fetched is not the file.
		var one [1]byte
		if n, _ := rc.Read(one[:]); n > 0 {
			return errChanged
		}
	}
	return nil
}
