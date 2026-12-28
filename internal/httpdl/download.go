package httpdl

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/store"
)

// Options configure a Downloader.
type Options struct {
	Store *store.Store
	Jobs  *job.Repo
	// Client is the outbound proxy, the address policy and the site credentials.
	Client ClientOptions
	// PerHost returns how many connections may be open to one host at once, across all jobs (read
	// whenever a connection is wanted, so a changed setting applies to running jobs). Nil means 4.
	PerHost func() int
	Logger  *slog.Logger
	// ChunkSize is the size of the byte ranges a file is cut into; default 8 MiB. A file that
	// would need more than maxChunks of them gets larger ones.
	ChunkSize int64
	// StallTimeout ends a connection that delivers nothing for this long; default 30s.
	StallTimeout time.Duration
	// MaxAttempts is how often a request is tried again after a transient error; default 3.
	MaxAttempts int
	// SyncFile, when set, replaces the fsync of the file at checkpoints (a seam for tests of the order
	// "file durable, then bitmap committed").
	SyncFile func(*os.File) error
	// Backoff is the base of the exponential delay between those attempts; default 500ms.
	Backoff time.Duration
}

const (
	defaultChunk   = 8 << 20
	maxChunks      = 4096
	copyBuf        = 128 << 10
	defaultPerHost = 4
)

// Downloader downloads the files of http jobs. Create it with New; it is safe for concurrent use
// by the jobs the engine runs.
type Downloader struct {
	o      Options
	log    *slog.Logger
	client *http.Client
	sites  *Sites

	bytes atomic.Int64 // cumulative bytes received, for the statistics of the protocol

	mu      sync.Mutex
	hosts   map[string]*hostSem
	bufs    sync.Pool
	running map[string]*run // the runs in progress, for Detail
}

// New returns a Downloader. It does no I/O.
func New(o Options) *Downloader {
	if o.Logger == nil {
		o.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if o.ChunkSize <= 0 {
		o.ChunkSize = defaultChunk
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
	if o.Client.Sites == nil && o.Store != nil {
		o.Client.Sites = NewSites(o.Store)
	}
	d := &Downloader{o: o, log: o.Logger, hosts: map[string]*hostSem{}, sites: o.Client.Sites}
	d.client = newClient(o.Client)
	d.bufs.New = func() any { b := make([]byte, copyBuf); return &b }
	return d
}

// Bytes is the number of bytes this downloader has received since it started: the counter the
// statistics and the speed graph read for the protocol http. Never per request.
func (d *Downloader) Bytes() int64 { return d.bytes.Load() }

// Sites returns the credentials store the downloader reads.
func (d *Downloader) Sites() *Sites { return d.sites }

func (d *Downloader) hostSem(host string) *hostSem {
	n := defaultPerHost
	if d.o.PerHost != nil {
		n = d.o.PerHost()
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	s := d.hosts[host]
	if s == nil {
		s = newHostSem(n)
		d.hosts[host] = s
	} else {
		s.setCap(n)
	}
	return s
}

// Request is one run of an http job.
type Request struct {
	JobID  string
	Name   string // the job's name, the file name of last resort
	Source job.HTTPSource
	// Dir is the job's folder; it is created when it does not exist.
	Dir string
	// Throttle is called with the bytes just received and returns when the caller's bandwidth limits
	// allow more; the engine applies the global, protocol, category and job limits there, and a
	// pause. A non-nil error (the context ended) stops the download.
	Throttle func(ctx context.Context, n int64) error
	// Progress receives the aggregate state at most every ProgressInterval (default 500ms), never per
	// buffer.
	Progress         func(Progress)
	ProgressInterval time.Duration
	// CheckpointInterval bounds how long finished chunks wait for their fsync and commit (default 5s).
	CheckpointInterval time.Duration
	// Usage receives the bytes downloaded since the last call, at checkpoints and when the run ends.
	Usage func(n int64)
	// Counter, when set, counts the bytes of this request instead of the downloader's own counter:
	// the statistics of another protocol that fetches through httpdl (debrid) read it.
	Counter *atomic.Int64
	// KeepJobSize leaves the job's recorded size alone: the job has several files and records the
	// total itself.
	KeepJobSize bool
}

// Progress is the state of a running download.
type Progress struct {
	BytesDone  int64 // bytes of the file that are in place
	BytesTotal int64 // 0 while the size is unknown
	Run        int64 // bytes received by this run
	Streams    int   // connections in use now
}

// Result is a verified download.
type Result struct {
	Path string // the file, inside the job's folder
	Name string
	Size int64
	// Verified is the checksum the file was verified against, "algorithm:hex"; "" when the source
	// gave none.
	Verified string
}

// FailError ends a job: the reason is what the job's history shows.
type FailError struct {
	Reason job.ReasonCode
	Msg    string
	// local says the failure is about this host (its disk), not about the source: a Metalink download
	// does not blame a mirror for it.
	local bool
}

func (e *FailError) Error() string { return e.Msg }

func fail(msg string, args ...any) *FailError {
	return &FailError{Reason: job.ReasonDownloadFailed, Msg: fmt.Sprintf(msg, args...)}
}

// errSourceChanged means the remote file is not the one the chunks on disk were cut from.
var errSourceChanged = errors.New("the file changed on the server")

// transient wraps an error worth another attempt.
type transient struct {
	err   error
	after time.Duration // the server's Retry-After, 0 when it gave none
}

func (t *transient) Error() string { return t.err.Error() }
func (t *transient) Unwrap() error { return t.err }

// Run downloads the file of the job into req.Dir and verifies it. It returns a *FailError for a
// failure that ends the job, and the context's error when ctx ended first (the progress is
// checkpointed, and the next run resumes it).
func (d *Downloader) Run(ctx context.Context, req Request) (Result, error) {
	u, err := url.Parse(strings.TrimSpace(req.Source.URL))
	if err != nil {
		return Result{}, fail("the address cannot be parsed")
	}
	if err := checkScheme(u); err != nil {
		return Result{}, fail("%s", err)
	}
	var want Sum
	if req.Source.Checksum != "" {
		if want, err = ParseChecksum(req.Source.Checksum); err != nil {
			return Result{}, fail("the checksum of the job is not valid: %s", err)
		}
	}
	if err := os.MkdirAll(req.Dir, 0o755); err != nil { //nolint:gosec // downloads are meant to be readable
		return Result{}, fail("cannot create the job folder: %s", err)
	}
	st, err := loadState(ctx, d.o.Store, req.JobID)
	if err != nil {
		return Result{}, err
	}
	r := &run{d: d, req: req, want: want, st: st, prior: st}
	if err := r.setupMirrors(ctx, u); err != nil {
		return Result{}, err
	}
	d.mu.Lock()
	if d.running == nil {
		d.running = map[string]*run{}
	}
	d.running[req.JobID] = r
	d.mu.Unlock()
	defer func() {
		d.mu.Lock()
		if d.running[req.JobID] == r {
			delete(d.running, req.JobID)
		}
		d.mu.Unlock()
	}()
	if r.req.ProgressInterval <= 0 {
		r.req.ProgressInterval = 500 * time.Millisecond
	}
	if r.req.CheckpointInterval <= 0 {
		r.req.CheckpointInterval = 5 * time.Second
	}
	res, err := r.do(ctx)
	r.reportUsage()
	return res, err
}

// run is the state of one Run.
type run struct {
	d    *Downloader
	req  Request
	want Sum // the checksum the job gave
	st   state

	// mirrors are the places the file comes from: one for an address, several for a Metalink
	// (meta, see mirrors.go); primary is the one the first request of the attempt went to.
	mirrors []*mirror
	meta    *MetalinkFile
	primary *mirror
	mmu     sync.Mutex // guards the state of the mirrors
	// streamed is the mirror a file without ranges was read from (a Metalink file only).
	streamed *mirror

	f    *os.File
	path string

	size    int64 // -1 while unknown
	chunk   int64
	nChunks int

	mu        sync.Mutex
	done      []byte
	committed []byte // the part of done a checkpoint recorded
	dirty     bool
	doneBytes int64 // bytes of finished chunks

	run     atomic.Int64 // bytes received by this run
	partial atomic.Int64 // bytes of unfinished chunks that are on disk
	streams atomic.Int32
	usage   atomic.Int64 // bytes of run not yet reported to Usage
	ranged  bool

	prior     state        // what the runs before this one recorded: the hosts that served and the retries
	retries   atomic.Int32 // requests tried again after a transient error, in this run (Detail)
	verifying atomic.Bool  // the finished file is being checked against its checksum (Detail)
}

// validator is what says the remote file is still the same one: its ETag, or its Last-Modified.
type validator struct{ etag, lastModified string }

// ifRange is the If-Range value: a strong ETag, else the Last-Modified date.
func (v validator) ifRange() string {
	if v.etag != "" && !strings.HasPrefix(v.etag, "W/") {
		return v.etag
	}
	return v.lastModified
}

func (r *run) do(ctx context.Context) (Result, error) {
	var lastErr error
	tries := 2
	if r.meta != nil {
		tries = len(r.mirrors) + 1
	}
	for restart := 0; restart < tries; restart++ {
		res, err := r.attempt(ctx)
		if r.streamed != nil && r.liveMirrors() > 1 && isMismatch(err) {
			// The one mirror a stream was read from gave a file that does not match: drop it and read
			// the file again from the next one.
			r.drop(r.streamed, "served a file that does not match its hashes", true)
			r.streamed = nil
			continue
		}
		if errors.Is(err, errSourceChanged) && restart == 0 && r.meta == nil {
			r.d.log.Info("httpdl: the file changed on the server, starting over", "job", r.req.JobID)
			r.resetProgress(ctx)
			lastErr = err
			continue
		}
		if errors.Is(err, errSourceChanged) {
			return Result{}, fail("the file keeps changing on the server while it is downloaded")
		}
		return res, err
	}
	return Result{}, lastErr
}

// resetProgress forgets the chunks on disk: the next attempt starts from zero.
func (r *run) resetProgress(ctx context.Context) {
	r.st = r.withFacts(state{Filename: r.st.Filename})
	r.mu.Lock()
	r.done, r.committed, r.doneBytes, r.dirty = nil, nil, 0, false
	r.mu.Unlock()
	if err := ClearProgress(context.WithoutCancel(ctx), r.d.o.Store, r.req.JobID); err != nil {
		r.d.log.Warn("httpdl: clearing progress", "job", r.req.JobID, "err", err)
	}
}

// probeResult is the first response of an attempt.
type probeResult struct {
	resp   *http.Response
	cancel context.CancelFunc
	timer  *time.Timer
	slot   func() // gives back the connection slot the response holds
	// partial: a 206 for the range asked, whose Content-Range gave total.
	partial bool
	total   int64 // size of the file, -1 when unknown
	valid   validator
	digest  Sum
	hasDig  bool
	name    string
	empty   bool // the file has no bytes (416 with a total of 0)
}

func (p *probeResult) close() {
	if p == nil {
		return
	}
	if p.timer != nil {
		p.timer.Stop()
	}
	if p.resp != nil {
		_ = p.resp.Body.Close()
	}
	if p.cancel != nil {
		p.cancel()
	}
	if p.slot != nil {
		p.slot()
		p.slot = nil
	}
}

func (r *run) newRequest(ctx context.Context, m *mirror, u *url.URL) (*http.Request, error) {
	names := make([]string, 0, len(m.site.Headers))
	for k := range m.site.Headers {
		names = append(names, k)
	}
	ctx = context.WithValue(ctx, siteKey{}, &siteHeaders{host: m.u.Host, names: names})
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gonzo")
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Encoding", "identity")
	if u.Host == m.u.Host {
		applySite(req, m.site)
	}
	return req, nil
}

// statusError classifies an unwelcome status.
func statusError(resp *http.Response) error {
	text := fmt.Sprintf("the server answered %s", resp.Status)
	switch resp.StatusCode {
	case http.StatusRequestTimeout, http.StatusTooManyRequests, http.StatusInternalServerError,
		http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		t := &transient{err: errors.New(text)}
		if s, err := strconv.Atoi(strings.TrimSpace(resp.Header.Get("Retry-After"))); err == nil && s > 0 {
			t.after = min(time.Duration(s)*time.Second, 30*time.Second)
		}
		return t
	case http.StatusUnauthorized, http.StatusForbidden:
		return fail("%s: the site wants a login, or refuses this download (set its credentials under Sites)", text)
	}
	return fail("%s", text)
}

// retry runs fn until it succeeds, fails for good or has been tried MaxAttempts times.
func (r *run) retry(ctx context.Context, fn func() error) error {
	var err error
	for attempt := 1; ; attempt++ {
		if err = fn(); err == nil {
			return nil
		}
		var t *transient
		if !errors.As(err, &t) || ctx.Err() != nil {
			return err
		}
		if attempt >= r.d.o.MaxAttempts {
			return fail("%s", t.err)
		}
		r.retries.Add(1)
		wait := r.d.o.Backoff << (attempt - 1)
		if t.after > wait {
			wait = t.after
		}
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// netError turns an error of a request into a transient one, or ends the job for an address the
// policy refuses.
func netError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	err = unwrapURLError(err)
	if strings.Contains(err.Error(), "are blocked") {
		return fail("%s", err)
	}
	var ne interface{ Timeout() bool }
	if errors.As(err, &ne) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) || errors.Is(err, syscall.ECONNRESET) {
		return &transient{err: err}
	}
	if strings.Contains(err.Error(), "redirects") || strings.Contains(err.Error(), "unsupported address scheme") {
		return fail("%s", err)
	}
	return &transient{err: err}
}

// probe sends the first request of an attempt. A fresh download asks for the first chunk, whose
// body the first connection goes on to read; a resume asks for one byte to learn the size and the
// validators.
func (r *run) probe(ctx context.Context, m *mirror, resume bool) (*probeResult, error) {
	var out *probeResult
	sem := r.d.hostSem(m.host)
	err := r.retry(ctx, func() error {
		if err := sem.acquire(ctx); err != nil {
			return err
		}
		rctx, cancel := context.WithCancel(ctx)
		req, err := r.newRequest(rctx, m, m.u)
		if err != nil {
			cancel()
			sem.release()
			return fail("the address is not valid: %s", unwrapURLError(err))
		}
		last := r.d.o.ChunkSize - 1
		if resume {
			last = 0
		}
		if !m.noRange {
			req.Header.Set("Range", "bytes=0-"+strconv.FormatInt(last, 10))
		}
		resp, err := r.d.client.Do(req)
		if err != nil {
			cancel()
			sem.release()
			return netError(ctx, err)
		}
		p := &probeResult{resp: resp, cancel: cancel, total: -1, slot: sem.release}
		p.timer = time.AfterFunc(time.Hour, cancel)
		p.timer.Stop() // armed by every read of the body
		p.valid = validator{etag: resp.Header.Get("ETag"), lastModified: resp.Header.Get("Last-Modified")}
		p.name = FileName(resp.Header.Get("Content-Disposition"), resp.Request.URL)
		switch resp.StatusCode {
		case http.StatusPartialContent:
			start, _, total, ok := parseContentRange(resp.Header.Get("Content-Range"))
			if !ok || start != 0 {
				// A range we cannot use: read the response as a plain stream (it is only a part).
				p.close()
				return fail("the server answered a byte range that does not start at the beginning of the file")
			}
			if total < 0 {
				// A range of a file whose size is not stated cannot be cut into chunks: ask for the
				// whole file.
				m.noRange = true
				p.close()
				return &transient{err: errors.New("the server does not state the size of the file")}
			}
			p.partial, p.total = true, total
			p.digest, p.hasDig = fromHeaders(resp.Header, true)
		case http.StatusOK:
			p.total = resp.ContentLength
			p.digest, p.hasDig = fromHeaders(resp.Header, false)
		case http.StatusRequestedRangeNotSatisfiable:
			// An empty file has no first byte; a server that cannot do ranges at all answers a plain
			// 200 below on the next try.
			if _, _, total, ok := parseContentRange(resp.Header.Get("Content-Range")); ok && total == 0 {
				p.empty, p.total = true, 0
			} else {
				m.noRange = true
				p.close()
				return &transient{err: errors.New("the server refused the byte range")}
			}
		default:
			err := statusError(resp)
			p.close()
			return err
		}
		out = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// parseContentRange reads "bytes a-b/total" or "bytes */total"; total is -1 for "*".
func parseContentRange(v string) (start, end, total int64, ok bool) {
	v = strings.TrimSpace(v)
	rest, found := strings.CutPrefix(v, "bytes ")
	if !found {
		return 0, 0, 0, false
	}
	rng, tot, found := strings.Cut(rest, "/")
	if !found {
		return 0, 0, 0, false
	}
	total = -1
	if tot != "*" {
		n, err := strconv.ParseInt(tot, 10, 64)
		if err != nil || n < 0 {
			return 0, 0, 0, false
		}
		total = n
	}
	if rng == "*" {
		return 0, 0, total, true
	}
	a, b, found := strings.Cut(rng, "-")
	if !found {
		return 0, 0, 0, false
	}
	var err1, err2 error
	start, err1 = strconv.ParseInt(a, 10, 64)
	end, err2 = strconv.ParseInt(b, 10, 64)
	if err1 != nil || err2 != nil || start < 0 || end < start {
		return 0, 0, 0, false
	}
	return start, end, total, true
}

// chunkFor picks the chunk size for a file of size bytes.
func (d *Downloader) chunkFor(size int64) int64 {
	c := d.o.ChunkSize
	if size/c >= maxChunks {
		// Round up to whole MiB so the bitmap stays small for a very large file.
		c = (size/maxChunks + 1<<20) &^ (1<<20 - 1)
	}
	return c
}

func (r *run) attempt(ctx context.Context) (Result, error) {
	resumable := r.st.Ranges && r.st.Size > 0 && r.st.ChunkSize > 0 && r.st.Filename != "" && r.fileIntact()
	p, err := r.probeAny(ctx, resumable)
	if err != nil {
		return Result{}, err
	}
	defer func() { p.close() }()

	name := r.st.Filename
	if name == "" {
		name = p.name
		if r.meta != nil {
			name = r.meta.Name // the Metalink names the file, not the mirror
		} else if name == fallbackName {
			if n := SafeFileName(r.req.Name); n != "" {
				name = n
			}
		}
	}
	r.path = filepath.Join(r.req.Dir, name)
	if fi, err := os.Lstat(r.path); err == nil && !fi.Mode().IsRegular() {
		return Result{}, fail("%q in the job folder is not a regular file", name)
	}
	r.primary.setValid(&r.mmu, p.valid)
	r.ranged = p.partial && p.total > 0

	// Whether what is on disk belongs to this remote file.
	resume := false
	if resumable && r.ranged && p.total == r.st.Size {
		switch {
		case r.meta != nil:
			// The mirrors differ in their validators: the size and the hashes of the Metalink say it is
			// the same file, and its pieces were verified before they were recorded.
			resume = true
		case r.st.ETag != "":
			resume = r.st.ETag == p.valid.etag
		case r.st.LastModified != "":
			resume = r.st.LastModified == p.valid.lastModified
		}
	}
	if !resume && resumable {
		r.d.log.Info("httpdl: the remote file is not the one that was partly downloaded, starting over", "job", r.req.JobID)
	}

	if resumable {
		p.close() // the probe only asked for one byte; the chunks come on their own connections
	}
	flags := os.O_RDWR | os.O_CREATE
	if !resume {
		flags |= os.O_TRUNC
	}
	r.f, err = os.OpenFile(r.path, flags, 0o644) //nolint:gosec // downloads are meant to be readable
	if err != nil {
		return Result{}, diskError("cannot create the file", err)
	}
	defer func() { _ = r.f.Close() }()

	switch {
	case p.empty:
		p.total = 0
		if err := r.finishEmpty(ctx, name); err != nil {
			return Result{}, err
		}
	case r.ranged:
		if err := r.parallel(ctx, p, name, resume, !resumable); err != nil {
			return Result{}, err
		}
	default:
		if err := r.stream(ctx, p, name); err != nil {
			return Result{}, err
		}
	}
	if r.meta != nil && !r.ranged {
		// A file read as one stream is checked piece by piece now; the mirror it came from is the only
		// one that can be blamed.
		if bad, err := r.verifyPieces(ctx, 0, r.size); err != nil {
			return Result{}, diskError("cannot read the file to check its pieces", err)
		} else if bad >= 0 {
			_ = r.f.Close()
			_ = os.Remove(r.path)
			r.resetProgress(ctx)
			return Result{}, &FailError{Reason: job.ReasonChecksumMismatch, Msg: fmt.Sprintf("piece %d of the downloaded file does not match its hash", bad)}
		}
	}
	return r.verify(ctx, name, p)
}

// fileIntact reports whether the file of a resumable state still has its size.
func (r *run) fileIntact() bool {
	fi, err := os.Stat(filepath.Join(r.req.Dir, r.st.Filename))
	return err == nil && fi.Mode().IsRegular() && fi.Size() == r.st.Size
}

func diskError(what string, err error) error {
	if errors.Is(err, syscall.ENOSPC) || errors.Is(err, syscall.EDQUOT) {
		return &FailError{Reason: job.ReasonDownloadDiskFull, Msg: what + ": the disk is full", local: true}
	}
	return &FailError{Reason: job.ReasonDownloadFailed, Msg: what + ": " + err.Error(), local: true}
}

func (r *run) finishEmpty(ctx context.Context, name string) error {
	r.size = 0
	if err := r.f.Sync(); err != nil {
		return diskError("cannot write the file", err)
	}
	return saveState(ctx, r.d.o.Store, r.req.JobID, r.withFacts(state{Filename: name}), true)
}

// copyBody copies body to the file at off, at most max bytes (max < 0: to the end), throttled and
// counted. It returns the bytes written. The timer, when set, cancels the request once nothing was
// received for StallTimeout.
func (r *run) copyBody(ctx context.Context, body io.Reader, off, max int64, timer *time.Timer) (int64, error) {
	bp := r.d.bufs.Get().(*[]byte)
	defer r.d.bufs.Put(bp)
	buf := *bp
	var total int64
	for max < 0 || total < max {
		if timer != nil {
			timer.Reset(r.d.o.StallTimeout)
		}
		want := int64(len(buf))
		if max >= 0 {
			want = min(want, max-total)
		}
		n, rerr := body.Read(buf[:want])
		if n > 0 {
			if timer != nil {
				timer.Stop()
			}
			if r.req.Throttle != nil {
				if err := r.req.Throttle(ctx, int64(n)); err != nil {
					return total, err
				}
			}
			if _, werr := r.f.WriteAt(buf[:n], off+total); werr != nil {
				return total, diskError("cannot write the file", werr)
			}
			total += int64(n)
			r.partial.Add(int64(n))
			r.run.Add(int64(n))
			r.usage.Add(int64(n))
			if r.req.Counter != nil {
				r.req.Counter.Add(int64(n))
			} else {
				r.d.bytes.Add(int64(n))
			}
		}
		if rerr != nil {
			if timer != nil {
				timer.Stop()
			}
			if errors.Is(rerr, io.EOF) {
				return total, nil
			}
			return total, rerr
		}
	}
	if timer != nil {
		timer.Stop()
	}
	return total, nil
}

// readErr classifies an error of reading a body.
func readErr(ctx context.Context, err error) error {
	var fe *FailError
	if errors.As(err, &fe) || ctx.Err() != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return err
	}
	return &transient{err: unwrapURLError(err)}
}

// parallel downloads a file the server serves in ranges: chunks by several connections, the
// finished ones checkpointed.
func (r *run) parallel(ctx context.Context, p *probeResult, name string, resume, primed bool) error {
	r.size = p.total
	r.chunk = r.d.chunkFor(r.size)
	if r.meta != nil && r.meta.PieceLength > 0 {
		// A chunk is a whole number of pieces: it is marked finished only after its pieces matched.
		r.chunk = (r.chunk + r.meta.PieceLength - 1) / r.meta.PieceLength * r.meta.PieceLength
	}
	if resume {
		r.chunk = r.st.ChunkSize
	}
	r.nChunks = int((r.size + r.chunk - 1) / r.chunk)
	r.mu.Lock()
	r.done = make([]byte, (r.nChunks+7)/8)
	if resume && len(r.st.Done) == len(r.done) {
		copy(r.done, r.st.Done)
	}
	r.committed = append([]byte(nil), r.done...)
	r.doneBytes = 0
	for i := 0; i < r.nChunks; i++ {
		if bitSet(r.done, i) {
			r.doneBytes += r.chunkLen(i)
		}
	}
	r.mu.Unlock()
	if !resume {
		if err := r.f.Truncate(r.size); err != nil {
			return diskError("cannot size the file", err)
		}
	}
	r.st = r.withFacts(state{
		Filename: name, Size: r.size, ETag: p.valid.etag, LastModified: p.valid.lastModified,
		Ranges: true, ChunkSize: r.chunk, Done: append([]byte(nil), r.done...),
	})
	if err := saveState(ctx, r.d.o.Store, r.req.JobID, r.st, false); err != nil {
		return err
	}
	r.setBytes(ctx)

	var todo []int
	r.mu.Lock()
	for i := 0; i < r.nChunks; i++ {
		if !bitSet(r.done, i) {
			todo = append(todo, i)
		}
	}
	r.mu.Unlock()

	gctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	var bg sync.WaitGroup
	bg.Add(2)
	go func() { defer bg.Done(); r.tick(gctx, r.req.CheckpointInterval, func() { _ = r.checkpoint(gctx) }) }()
	go func() { defer bg.Done(); r.tick(gctx, r.req.ProgressInterval, r.report) }()

	var next atomic.Int64
	var wg sync.WaitGroup
	var errOnce sync.Once
	var firstErr error
	var prime *probeResult
	if primed {
		prime = p
	}
	workers := min(len(todo), r.d.hostLimit())
	if r.meta != nil {
		workers = min(len(todo), r.d.hostLimit()*r.hostCount(), maxWorkers)
	}
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				k := int(next.Add(1) - 1)
				if k >= len(todo) || gctx.Err() != nil {
					return
				}
				i := todo[k]
				var pr *probeResult
				if i == 0 && prime != nil {
					pr, prime = prime, nil
				}
				if err := r.chunkFetch(gctx, i, pr); err != nil {
					errOnce.Do(func() { firstErr = err; stop(err) })
					return
				}
			}
		}()
	}
	wg.Wait()
	stop(nil)
	bg.Wait()
	// The final checkpoint, with the context of the job (it may have been cancelled: the progress
	// until now is still worth keeping).
	cerr := r.checkpoint(context.WithoutCancel(ctx))
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case firstErr != nil:
		return firstErr
	case cerr != nil:
		return cerr
	}
	r.mu.Lock()
	complete := r.doneBytes == r.size
	r.mu.Unlock()
	if !complete {
		return fail("the download ended with chunks missing")
	}
	return r.sync()
}

// sync makes the file durable.
func (r *run) sync() error {
	if r.d.o.SyncFile != nil {
		return r.d.o.SyncFile(r.f)
	}
	return r.f.Sync()
}

// hostLimit is how many connections one job opens at most: the per-host limit.
func (d *Downloader) hostLimit() int {
	if d.o.PerHost != nil {
		return max(d.o.PerHost(), 1)
	}
	return defaultPerHost
}

func (r *run) chunkLen(i int) int64 {
	start := int64(i) * r.chunk
	return min(r.chunk, r.size-start)
}

// fetchChunkBytes downloads chunk i from mirror m. A connection that breaks is picked up again where
// it stopped. It returns how many bytes of the chunk it wrote (counted in r.partial), and a nil
// error only when every byte of the chunk is on disk.
func (r *run) fetchChunkBytes(ctx context.Context, i int, m *mirror, primed *probeResult) (written int64, err error) {
	start := int64(i) * r.chunk
	end := start + r.chunkLen(i)
	off := start
	defer func() { written = off - start }()
	sem := r.d.hostSem(m.host)
	attempt := 0
	for off < end {
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		var n int64
		if primed != nil {
			// The first chunk of a fresh download arrives with the probe, on the slot it holds.
			pr := primed
			primed = nil
			n, err = r.readPart(ctx, pr.resp.Body, off, end-off, pr.timer)
			pr.close()
		} else {
			if err = sem.acquire(ctx); err != nil {
				return 0, err
			}
			n, err = r.fetchRange(ctx, m, off, end)
			sem.release()
		}
		off += n
		if err == nil && off >= end {
			return 0, nil
		}
		if err == nil {
			err = &transient{err: io.ErrUnexpectedEOF}
		}
		if errors.Is(err, errSourceChanged) {
			return 0, err
		}
		var t *transient
		if !errors.As(err, &t) {
			return 0, err
		}
		if n > 0 {
			attempt = 0 // progress: the attempts count only the ones that deliver nothing
		}
		attempt++
		if attempt >= r.d.o.MaxAttempts {
			return 0, fail("%s", t.err)
		}
		wait := r.d.o.Backoff << (attempt - 1)
		if t.after > wait {
			wait = t.after
		}
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
	return 0, nil
}

// readPart reads a body into the file and gives back what arrived.
func (r *run) readPart(ctx context.Context, body io.Reader, off, n int64, timer *time.Timer) (int64, error) {
	r.streams.Add(1)
	defer r.streams.Add(-1)
	got, err := r.copyBody(ctx, body, off, n, timer)
	if err != nil {
		return got, readErr(ctx, err)
	}
	return got, nil
}

// fetchRange requests bytes [from, to) from mirror m and writes what arrives.
func (r *run) fetchRange(ctx context.Context, m *mirror, from, to int64) (int64, error) {
	rctx, cancel := context.WithCancel(ctx)
	defer cancel()
	req, err := r.newRequest(rctx, m, m.u)
	if err != nil {
		return 0, fail("the address is not valid: %s", unwrapURLError(err))
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", from, to-1))
	valid := m.getValid(&r.mmu)
	if v := valid.ifRange(); v != "" {
		req.Header.Set("If-Range", v)
	}
	resp, err := r.d.client.Do(req)
	if err != nil {
		return 0, netError(ctx, err)
	}
	defer func() { _ = resp.Body.Close() }()
	switch resp.StatusCode {
	case http.StatusPartialContent:
		start, _, total, ok := parseContentRange(resp.Header.Get("Content-Range"))
		if !ok || start != from || (total >= 0 && total != r.size) {
			return 0, errSourceChanged
		}
		if v := resp.Header.Get("ETag"); v != "" {
			if valid.etag == "" && r.meta != nil {
				m.learnETag(&r.mmu, v) // a mirror of a Metalink: the first answer sets what the next must match
			} else if valid.etag != "" && v != valid.etag {
				return 0, errSourceChanged
			}
		}
	case http.StatusOK:
		// A server that answers a whole file to a conditional range says the file is not the one
		// that was asked for.
		return 0, errSourceChanged
	default:
		return 0, statusError(resp)
	}
	timer := time.AfterFunc(r.d.o.StallTimeout, cancel)
	defer timer.Stop()
	return r.readPart(ctx, resp.Body, from, to-from, timer)
}

// stream downloads a file whose server does not do ranges: one connection, from the start. A
// broken connection starts the whole file again (nothing can be resumed from the middle).
func (r *run) stream(ctx context.Context, p *probeResult, name string) error {
	r.size = p.total
	r.streamed = r.primary
	r.st = r.withFacts(state{Filename: name, Size: max(p.total, 0), ETag: p.valid.etag, LastModified: p.valid.lastModified})
	if err := saveState(ctx, r.d.o.Store, r.req.JobID, r.st, false); err != nil {
		return err
	}
	r.setBytes(ctx)
	gctx, stop := context.WithCancel(ctx)
	defer stop()
	var bg sync.WaitGroup
	bg.Add(1)
	go func() { defer bg.Done(); r.tick(gctx, r.req.ProgressInterval, r.report) }()
	defer func() { stop(); bg.Wait() }()

	pr := p
	var n int64
	err := r.retry(ctx, func() error {
		off := int64(0)
		if err := r.f.Truncate(0); err != nil {
			return diskError("cannot write the file", err)
		}
		r.partial.Store(0)
		cur := pr
		pr = nil
		if cur == nil {
			// A second attempt: ask for the whole file again.
			sem := r.d.hostSem(r.primary.host)
			if err := sem.acquire(ctx); err != nil {
				return err
			}
			defer sem.release()
			rctx, cancel := context.WithCancel(ctx)
			defer cancel()
			req, err := r.newRequest(rctx, r.primary, r.primary.u)
			if err != nil {
				return fail("the address is not valid: %s", unwrapURLError(err))
			}
			resp, err := r.d.client.Do(req)
			if err != nil {
				return netError(ctx, err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != http.StatusOK {
				return statusError(resp)
			}
			timer := time.AfterFunc(r.d.o.StallTimeout, cancel)
			defer timer.Stop()
			got, err := r.readPart(ctx, resp.Body, off, -1, timer)
			if err != nil {
				return err
			}
			n = got
			return r.checkLength(resp.ContentLength, got)
		}
		defer cur.close()
		got, err := r.readPart(ctx, cur.resp.Body, off, -1, cur.timer)
		if err != nil {
			return err
		}
		n = got
		return r.checkLength(cur.resp.ContentLength, got)
	})
	if err != nil {
		return err
	}
	r.size = n
	r.partial.Store(0)
	r.mu.Lock()
	r.doneBytes = n
	r.mu.Unlock()
	if p.total < 0 && !r.req.KeepJobSize {
		_ = r.d.o.Jobs.SetBytes(ctx, r.req.JobID, n)
	}
	r.st.Size = n
	if err := r.f.Sync(); err != nil {
		return diskError("cannot write the file", err)
	}
	r.markServed(r.primary)
	return saveState(ctx, r.d.o.Store, r.req.JobID, r.withFacts(r.st), true)
}

func (r *run) checkLength(want, got int64) error {
	if want >= 0 && want != got {
		return &transient{err: io.ErrUnexpectedEOF}
	}
	return nil
}

// setBytes tells the job its size once the server has told us.
func (r *run) setBytes(ctx context.Context) {
	if r.size > 0 && !r.req.KeepJobSize {
		if err := r.d.o.Jobs.SetBytes(ctx, r.req.JobID, r.size); err != nil {
			r.d.log.Warn("httpdl: recording the size", "job", r.req.JobID, "err", err)
		}
	}
}

// checkpoint makes the finished chunks durable and records them: the file is fsynced first, then the
// bitmap is committed, so a chunk the database names is on disk (the order of the NZB engine's
// checkpoints).
func (r *run) checkpoint(ctx context.Context) error {
	r.mu.Lock()
	if !r.dirty {
		r.mu.Unlock()
		r.reportUsage()
		return nil
	}
	r.dirty = false
	snap := append([]byte(nil), r.done...)
	r.mu.Unlock()
	fail := func(err error) error {
		r.mu.Lock()
		r.dirty = true
		r.mu.Unlock()
		return err
	}
	if err := r.sync(); err != nil {
		return fail(diskError("cannot write the file", err))
	}
	s := r.st
	s.Done = snap
	s = r.withFacts(s)
	if err := saveState(ctx, r.d.o.Store, r.req.JobID, s, true); err != nil {
		return fail(err)
	}
	r.reportUsage()
	return nil
}

func (r *run) reportUsage() {
	if r.req.Usage == nil {
		return
	}
	if n := r.usage.Swap(0); n > 0 {
		r.req.Usage(n)
	}
}

func (r *run) tick(ctx context.Context, every time.Duration, fn func()) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			fn()
		}
	}
}

func (r *run) report() {
	if r.req.Progress == nil {
		return
	}
	r.mu.Lock()
	done := r.doneBytes
	r.mu.Unlock()
	done += r.partial.Load()
	total := max(r.size, 0)
	if total > 0 {
		done = min(done, total)
	}
	r.req.Progress(Progress{BytesDone: done, BytesTotal: total, Run: r.run.Load(), Streams: int(r.streams.Load())})
}

// verify checks the finished file against the checksum the job gave, else the one the server
// stated, else a sidecar file, and ends the job when it does not match: the file is removed and the
// progress forgotten, so a retry starts over.
func (r *run) verify(ctx context.Context, name string, p *probeResult) (Result, error) {
	size := r.size
	if size < 0 {
		size = 0
	}
	res := Result{Path: r.path, Name: name, Size: size}
	want := r.want
	if want.Algo == "" && p.hasDig {
		want = p.digest
	}
	if want.Algo == "" {
		want = r.sidecar(ctx, name)
	}
	r.report()
	if want.Algo == "" {
		return res, nil
	}
	r.verifying.Store(true)
	defer r.verifying.Store(false)
	got, err := fileSum(ctx, r.path, want)
	if err != nil {
		if ctx.Err() != nil {
			return Result{}, ctx.Err()
		}
		return Result{}, diskError("cannot read the file to check its checksum", err)
	}
	if got != want.Hex {
		_ = r.f.Close()
		_ = os.Remove(r.path)
		r.resetProgress(ctx)
		return Result{}, &FailError{Reason: job.ReasonChecksumMismatch, Msg: fmt.Sprintf("the %s checksum of the downloaded file does not match: expected %s, got %s", want.Algo, want.Hex, got)}
	}
	res.Verified = want.String()
	return res, nil
}

// sidecar looks for the checksum file next to the download (<address>.sha256, then .sha512). Any
// answer but a 200 with a checksum in it means there is none.
func (r *run) sidecar(ctx context.Context, name string) Sum {
	for _, algo := range []string{"sha256", "sha512"} {
		su := *r.primary.u
		su.Path += "." + algo
		su.RawPath, su.RawQuery, su.Fragment = "", "", ""
		sum, ok := r.fetchSidecar(ctx, &su, algo, name)
		if ok {
			return sum
		}
		if ctx.Err() != nil {
			return Sum{}
		}
	}
	return Sum{}
}

func (r *run) fetchSidecar(ctx context.Context, su *url.URL, algo, name string) (Sum, bool) {
	sem := r.d.hostSem(r.primary.host)
	if sem.acquire(ctx) != nil {
		return Sum{}, false
	}
	defer sem.release()
	rctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := r.newRequest(rctx, r.primary, su)
	if err != nil {
		return Sum{}, false
	}
	resp, err := r.d.client.Do(req)
	if err != nil {
		return Sum{}, false
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return Sum{}, false
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return Sum{}, false
	}
	return fromSidecar(algo, body, name)
}
