package syshealth

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzo/internal/nntp"
	"github.com/piwi3910/gonzo/internal/servers"
)

// Kinds of speed test.
const (
	KindServer  = "server"
	KindDisk    = "disk"
	KindNetwork = "network"
	// KindHTTP is a timed fetch from an address the user gives; KindRemote is a timed read from a
	// remote source (GONZBD-349).
	KindHTTP   = "http"
	KindRemote = "remote"
)

// States of a test run.
const (
	StateRunning   = "running"
	StateDone      = "done"
	StateFailed    = "failed"
	StateCancelled = "cancelled"
	// StateSkipped is a test that had nothing to measure with, for example
	// the network test without a test file address.
	StateSkipped = "skipped"
)

// Bounds of a run. Every test ends at the first of its time, byte and count
// limits; a request can lower the time and the count, never raise them past
// the maximum.
const (
	DefaultArticles = 40
	MaxArticles     = 400
	DefaultSeconds  = 10
	MaxSeconds      = 30
	// MaxServerBytes caps what the server test downloads.
	MaxServerBytes = 64 << 20
	// MaxNetworkBytes caps what the network test downloads.
	MaxNetworkBytes = 64 << 20
	// MaxProbeBytes caps what the http and the remote test read.
	MaxProbeBytes = 64 << 20
	// probeSeconds is the longest the http and the remote test run.
	probeSeconds = 15
	// serverWorkers is how many connections the server test opens at most.
	serverWorkers = 4
	// diskBytes is what the disk test writes to each folder at most.
	diskBytes  = 32 << 20
	diskBudget = 8 * time.Second
	// DefaultNetworkURL is a plain public file of known size on a content
	// network that serves files for speed tests; it carries no tracking.
	DefaultNetworkURL = "https://proof.ovh.net/files/100Mb.dat"
)

// ErrBusy is returned when a test is already running.
var ErrBusy = errors.New("syshealth: a speed test is already running")

// ErrNoSuchServer is returned for an unknown server id.
var ErrNoSuchServer = errors.New("syshealth: no such server")

// Request asks for one test.
type Request struct {
	Kind     string `json:"kind"`
	ServerID string `json:"server_id,omitempty"`
	// Protocol and Target ask for a test by protocol (GONZBD-349): usenet (Target is a server id), http
	// (an address) or remote (a remote source id). With a protocol, Kind is not read. debrid and torrent
	// have no honest test and are refused with speedtest_not_supported.
	Protocol string `json:"protocol,omitempty"`
	Target   string `json:"target,omitempty"`
	// Articles and Seconds lower the count and the time of a server test.
	Articles int `json:"articles,omitempty"`
	Seconds  int `json:"seconds,omitempty"`
	// PauseDownloads pauses the queue for the test and resumes it after,
	// if it was not paused already. Without it nothing is paused and the
	// figure includes whatever the downloads use.
	PauseDownloads bool `json:"pause_downloads"`

	// codesOnly is set by normalize for a test asked for by protocol: its result carries codes, no text.
	codesOnly bool
}

// ServerFigure is what a server test measured.
type ServerFigure struct {
	ServerID   string `json:"server_id"`
	ServerName string `json:"server_name"`
	// ConnectMs is how long connecting and signing in took (the server test
	// of the Servers screen).
	ConnectMs   int64   `json:"connect_ms"`
	Connections int     `json:"connections"`
	Articles    int     `json:"articles"`
	Missing     int     `json:"missing"`
	Errors      int     `json:"errors"`
	Bytes       int64   `json:"bytes"`
	Seconds     float64 `json:"seconds"`
	BytesPerSec float64 `json:"bytes_per_sec"`
	// PerConnBytesPerSec is BytesPerSec divided by the connections used.
	PerConnBytesPerSec float64 `json:"per_connection_bytes_per_sec"`
	// ArticleSource says where the articles came from.
	ArticleSource string `json:"article_source,omitempty"`
	LastError     string `json:"last_error,omitempty"`
}

// DiskTestFigure is what the disk test measured in one folder.
type DiskTestFigure struct {
	Role        string  `json:"role"`
	Path        string  `json:"path"`
	Bytes       int64   `json:"bytes"`
	Seconds     float64 `json:"seconds"`
	BytesPerSec float64 `json:"bytes_per_sec"`
	SyncMs      float64 `json:"sync_ms"`
	Error       string  `json:"error,omitempty"`
}

// NetworkFigure is what the network test measured.
type NetworkFigure struct {
	URL         string  `json:"url"`
	Proxy       string  `json:"proxy,omitempty"`
	Bytes       int64   `json:"bytes"`
	FirstByteMs int64   `json:"first_byte_ms"`
	Seconds     float64 `json:"seconds"`
	BytesPerSec float64 `json:"bytes_per_sec"`
	// Capped says the test ended on its byte or time limit before the file ended.
	Capped bool `json:"capped"`
}

// ProbeFigure is what the http and the remote test measured.
type ProbeFigure struct {
	// Target is what was read: the address without credentials or secret query values, or the name of the
	// remote source.
	Target      string  `json:"target"`
	Proxy       string  `json:"proxy,omitempty"`
	Bytes       int64   `json:"bytes"`
	FirstByteMs int64   `json:"first_byte_ms"`
	Seconds     float64 `json:"seconds"`
	BytesPerSec float64 `json:"bytes_per_sec"`
	// Capped says the test ended on its byte or time limit before the file ended.
	Capped bool `json:"capped"`
}

// Result is one run.
type Result struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	// Protocol is usenet, http or remote for a test of one protocol; empty for the disk and the network test.
	Protocol string `json:"protocol,omitempty"`
	// Target is the id of the server or remote source tested; an address is never echoed, it may carry a secret.
	Target string `json:"target,omitempty"`
	// Bytes, Seconds and BytesPerSec are what the run measured whatever its kind (the sum of the folders
	// for the disk test); zero until it ended or when it measured nothing.
	Bytes       int64      `json:"bytes"`
	Seconds     float64    `json:"seconds"`
	BytesPerSec float64    `json:"bytes_per_sec"`
	State       string     `json:"state"`
	StartedAt   time.Time  `json:"started_at"`
	FinishedAt  *time.Time `json:"finished_at,omitempty"`
	// Paused says downloads were paused for the run.
	Paused bool `json:"paused_downloads"`
	// Error is why a run failed; Note is a plain remark such as why it was skipped.
	// ErrorCode and NoteCode say the same as a code with parameters, which the web app renders in the
	// user's language. A test asked for by protocol answers with them only: Error and Note stay empty.
	Error       string           `json:"error,omitempty"`
	ErrorCode   string           `json:"error_code,omitempty"`
	ErrorParams map[string]any   `json:"error_params,omitempty"`
	Note        string           `json:"note,omitempty"`
	NoteCode    string           `json:"note_code,omitempty"`
	NoteParams  map[string]any   `json:"note_params,omitempty"`
	Probe       *ProbeFigure     `json:"probe,omitempty"`
	Server      *ServerFigure    `json:"server,omitempty"`
	Disks       []DiskTestFigure `json:"disks,omitempty"`
	Network     *NetworkFigure   `json:"network,omitempty"`
}

// Snapshot is what the API shows: the run in progress and the last result of
// each test.
type Snapshot struct {
	Current *Result  `json:"current"`
	Servers []Result `json:"servers"`
	Disk    *Result  `json:"disk"`
	Network *Result  `json:"network"`
	// HTTP is the last http test; Remotes the last test of each remote source (GONZBD-349).
	HTTP    *Result  `json:"http"`
	Remotes []Result `json:"remotes"`
}

// TestDeps are what the tests need from the rest of the app.
type TestDeps struct {
	// Server returns one server with its credentials; servers.ErrNotFound
	// when the id is unknown.
	Server func(ctx context.Context, id string) (servers.Server, error)
	// Articles returns message-ids to download and where they came from.
	Articles func(ctx context.Context) (ids []string, from string, err error)
	// Dirs lists the folders the disk test writes in.
	Dirs func() []Dir
	// NetworkURL is the test file address; "" skips the network test.
	NetworkURL func(ctx context.Context) string
	// Client is the HTTP client of the network test; it must send requests
	// through the outbound proxy.
	Client func() *http.Client
	// ProxyLabel names the outbound proxy without credentials, "" for none.
	ProxyLabel func() string
	// Slots takes up to want connection slots of the server's account for the test and never waits; got is
	// how many it took (0 when jobs hold them all), release gives them back. Nil takes none: the server's
	// own connections only.
	Slots func(s servers.Server, want int) (got int, release func())
	// HTTPProbe fetches an address for a speed test through the client of web downloads, with its address
	// policy and its per-host limit; ErrSlotsBusy, ErrBadAddress and *StatusError tell why it failed.
	HTTPProbe func(ctx context.Context, raw string, maxBytes int64, limit time.Duration) (ProbeFigure, error)
	// RemoteProbe reads a remote source for a speed test within its transfer limit; ErrNoSuchTarget,
	// ErrSlotsBusy and ErrNoFile tell why it failed.
	RemoteProbe func(ctx context.Context, sourceID string, maxBytes int64, limit time.Duration) (ProbeFigure, error)
	// Pause pauses downloads when they are running and returns the function
	// that resumes them; resume is nil when they were paused already.
	Pause func(ctx context.Context) (resume func(), err error)
	// Now and the dial hook are test seams.
	Now func() time.Time
	// Context is the lifetime of the runs (default Background).
	Context context.Context
}

// Tests runs one speed test at a time.
type Tests struct {
	d TestDeps

	mu      sync.Mutex
	cur     *Result
	cancel  context.CancelFunc
	servers map[string]Result
	disk    *Result
	network *Result
	http    *Result
	remotes map[string]Result
	seq     int
	wg      sync.WaitGroup
}

// NewTests returns an idle Tests.
func NewTests(d TestDeps) *Tests {
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.Context == nil {
		d.Context = context.Background()
	}
	return &Tests{d: d, servers: map[string]Result{}, remotes: map[string]Result{}}
}

// Wait blocks until the run in progress has ended.
func (t *Tests) Wait() { t.wg.Wait() }

// Snapshot returns the current and the last results.
func (t *Tests) Snapshot() Snapshot {
	t.mu.Lock()
	defer t.mu.Unlock()
	s := Snapshot{Servers: []Result{}, Remotes: []Result{}}
	if t.cur != nil {
		c := *t.cur
		s.Current = &c
	}
	for _, r := range t.servers {
		s.Servers = append(s.Servers, r)
	}
	for _, r := range t.remotes {
		s.Remotes = append(s.Remotes, r)
	}
	s.Disk, s.Network, s.HTTP = t.disk, t.network, t.http
	return s
}

// PerConn is the best per-connection rate of the last server tests, 0 when
// none ran.
func (t *Tests) PerConn() float64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	var best float64
	for _, r := range t.servers {
		if r.Server != nil {
			best = max(best, r.Server.PerConnBytesPerSec)
		}
	}
	return best
}

// Cancel stops the run in progress and reports whether there was one.
func (t *Tests) Cancel() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.cur == nil || t.cancel == nil {
		return false
	}
	t.cancel()
	return true
}

// Start begins a run in the background. It returns ErrBusy while another test
// runs, so two tests never overlap. A request that cannot be run returns a
// *Msg whose code the API passes on.
func (t *Tests) Start(req Request) (Result, error) {
	req, err := normalize(req)
	if err != nil {
		return Result{}, err
	}
	if req.Articles < 0 || req.Seconds < 0 {
		return Result{}, &Msg{Code: CodeInvalid, Text: "articles and seconds cannot be negative"}
	}
	t.mu.Lock()
	if t.cur != nil {
		t.mu.Unlock()
		return Result{}, ErrBusy
	}
	t.seq++
	res := &Result{ID: fmt.Sprintf("st-%d", t.seq), Kind: req.Kind, Protocol: req.Protocol, Target: targetID(req), State: StateRunning, StartedAt: t.d.Now().UTC()}
	ctx, cancel := context.WithCancel(t.d.Context)
	t.cur, t.cancel = res, cancel
	out := *res
	t.mu.Unlock()
	t.wg.Add(1)
	go func() {
		defer t.wg.Done()
		defer cancel()
		t.run(ctx, req, res)
	}()
	return out, nil
}

func (t *Tests) run(ctx context.Context, req Request, res *Result) {
	var pausedOK bool
	if req.PauseDownloads && t.d.Pause != nil {
		resume, err := t.d.Pause(ctx)
		if err == nil {
			pausedOK = true
			if resume != nil {
				// Resumed even when the run was cancelled.
				defer resume()
			}
		}
	}
	var (
		srv   *ServerFigure
		disk  []DiskTestFigure
		net   *NetworkFigure
		probe *ProbeFigure
		note  *Msg
		err   error
	)
	switch req.Kind {
	case KindServer:
		srv, note, err = t.serverTest(ctx, req)
	case KindDisk:
		disk, err = t.diskTest(ctx)
	case KindNetwork:
		net, note, err = t.networkTest(ctx)
	case KindHTTP:
		probe, err = t.probeTest(ctx, req, t.d.HTTPProbe)
	case KindRemote:
		probe, err = t.probeTest(ctx, req, t.d.RemoteProbe)
	}
	fin := t.d.Now().UTC()
	t.mu.Lock()
	defer t.mu.Unlock()
	res.FinishedAt, res.Paused = &fin, pausedOK
	res.Server, res.Disks, res.Network, res.Probe = srv, disk, net, probe
	if note != nil {
		res.NoteCode, res.NoteParams = note.Code, note.Params
		if !req.codesOnly {
			res.Note = note.Text
		}
	}
	switch {
	case ctx.Err() != nil && errors.Is(context.Cause(ctx), context.Canceled) && t.d.Context.Err() == nil:
		res.State = StateCancelled
	case err != nil:
		res.State = StateFailed
		m := asMsg(err)
		res.ErrorCode, res.ErrorParams = m.Code, m.Params
		if !req.codesOnly {
			res.Error = err.Error()
		}
	case req.Kind == KindNetwork && net == nil:
		res.State = StateSkipped
	default:
		res.State = StateDone
	}
	res.Bytes, res.Seconds, res.BytesPerSec = figures(srv, disk, net, probe)
	final := *res
	switch req.Kind {
	case KindServer:
		if srv != nil {
			t.servers[srv.ServerID] = final
		} else {
			t.servers[req.ServerID] = final
		}
	case KindDisk:
		t.disk = &final
	case KindNetwork:
		t.network = &final
	case KindHTTP:
		t.http = &final
	case KindRemote:
		t.remotes[req.Target] = final
	}
	t.cur, t.cancel = nil, nil
}

// figures is the bytes, the seconds and the speed a run measured, whatever its kind.
func figures(srv *ServerFigure, disk []DiskTestFigure, net *NetworkFigure, probe *ProbeFigure) (int64, float64, float64) {
	switch {
	case srv != nil:
		return srv.Bytes, srv.Seconds, srv.BytesPerSec
	case net != nil:
		return net.Bytes, net.Seconds, net.BytesPerSec
	case probe != nil:
		return probe.Bytes, probe.Seconds, probe.BytesPerSec
	}
	var n int64
	var sec float64
	for _, d := range disk {
		if d.Error == "" {
			n += d.Bytes
			sec += d.Seconds
		}
	}
	if sec > 0 {
		return n, sec, float64(n) / sec
	}
	return n, sec, 0
}

// serverTest connects like the connection test of the Servers screen, then
// downloads articles over a few connections until the count, the time or the
// byte limit is reached.
func (t *Tests) serverTest(ctx context.Context, req Request) (*ServerFigure, *Msg, error) {
	if t.d.Server == nil {
		return nil, nil, &Msg{Code: CodeUnavailable, Text: "server tests are not available"}
	}
	s, err := t.d.Server(ctx, req.ServerID)
	if err != nil {
		if errors.Is(err, servers.ErrNotFound) {
			return nil, nil, ErrNoSuchServer
		}
		return nil, nil, err
	}
	fig := &ServerFigure{ServerID: s.ID, ServerName: s.Name}
	conn := servers.Test(ctx, s)
	fig.ConnectMs = conn.LatencyMs
	if !conn.OK {
		return fig, nil, &Msg{Code: CodeConnectFailed, Params: map[string]any{"reason": reasonText(conn.Message)}, Text: conn.Message}
	}
	if t.d.Articles == nil {
		return fig, &Msg{Code: NoteNoArticles, Text: "No articles to download were available; only the connection was timed."}, nil
	}
	ids, from, aerr := t.d.Articles(ctx)
	if aerr != nil || len(ids) == 0 {
		return fig, &Msg{Code: NoteNoJob, Text: "No job with articles is in the history yet, so only the connection was timed. Add a job and run the test again."}, nil
	}
	fig.ArticleSource = from
	want := req.Articles
	if want <= 0 {
		want = DefaultArticles
	}
	want = min(want, MaxArticles, len(ids))
	secs := req.Seconds
	if secs <= 0 {
		secs = DefaultSeconds
	}
	limit := time.Duration(min(secs, MaxSeconds)) * time.Second
	workers := max(1, min(serverWorkers, s.MaxConns))
	if t.d.Slots != nil {
		// The connections come out of the account's allowance, the one the downloads share, and only
		// what is free: a test never takes a connection a job waits for.
		got, release := t.d.Slots(s, workers)
		if got < 1 {
			return fig, nil, &Msg{Code: CodeSlotsBusy, Params: map[string]any{"protocol": ProtocolUsenet}, Text: "every connection of the server is in use by downloads"}
		}
		defer release()
		workers = got
	}
	fig.Connections = workers

	tctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	var next, bytes, done, missing, errs atomic.Int64
	var mu sync.Mutex
	var lastErr string
	start := time.Now()
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, err := nntp.Dial(tctx, nntp.Config{Host: s.Host, Port: s.Port, TLS: s.TLS, Username: s.Username, Password: s.Password,
				IPVersion: s.IPNumber(), Proxy: s.EffectiveProxy, DialTimeout: 10 * time.Second, IOTimeout: 20 * time.Second})
			if err != nil {
				errs.Add(1)
				mu.Lock()
				lastErr = err.Error()
				mu.Unlock()
				return
			}
			defer func() { _ = c.Close() }()
			var buf []byte
			for tctx.Err() == nil && bytes.Load() < MaxServerBytes {
				i := next.Add(1) - 1
				if int(i) >= want {
					return
				}
				body, err := c.Body(tctx, ids[i], buf[:0])
				buf = body
				switch {
				case err == nil:
					bytes.Add(int64(len(body)))
					done.Add(1)
				case errors.Is(err, nntp.ErrArticleNotFound):
					missing.Add(1)
				case tctx.Err() != nil:
					return
				default:
					errs.Add(1)
					mu.Lock()
					lastErr = err.Error()
					mu.Unlock()
					return
				}
			}
		}()
	}
	wg.Wait()
	fig.Seconds = time.Since(start).Seconds()
	fig.Bytes, fig.Articles, fig.Missing, fig.Errors = bytes.Load(), int(done.Load()), int(missing.Load()), int(errs.Load())
	fig.LastError = lastErr
	if fig.Seconds > 0 {
		fig.BytesPerSec = float64(fig.Bytes) / fig.Seconds
		fig.PerConnBytesPerSec = fig.BytesPerSec / float64(workers)
	}
	if ctx.Err() != nil {
		return fig, nil, ctx.Err()
	}
	if fig.Articles == 0 {
		msg := "no article could be downloaded"
		reason := "failed"
		switch {
		case lastErr != "":
			msg += ": " + lastErr
			reason = reasonText(lastErr)
		case fig.Missing > 0:
			msg += ": the server no longer has the articles of the sampled job"
			reason = "articles_missing"
		}
		return fig, nil, &Msg{Code: CodeNoArticles, Params: map[string]any{"reason": reason}, Text: msg}
	}
	return fig, nil, nil
}

// diskTest writes and syncs a temporary file in each folder and deletes it.
func (t *Tests) diskTest(ctx context.Context) ([]DiskTestFigure, error) {
	if t.d.Dirs == nil {
		return nil, errors.New("the disk test is not available")
	}
	var out []DiskTestFigure
	for _, d := range t.d.Dirs() {
		if d.Path == "" || (d.Role != "incomplete" && d.Role != "complete") {
			continue
		}
		f := DiskTestFigure{Role: d.Role, Path: d.Path}
		fig, err := writeProbe(ctx, d.Path, diskBytes, diskBudget)
		f.Bytes, f.Seconds, f.BytesPerSec, f.SyncMs = fig.Bytes, fig.Seconds, fig.BytesPerSec, fig.SyncMs
		if err != nil {
			if ctx.Err() != nil {
				return out, ctx.Err()
			}
			f.Error = err.Error()
		}
		out = append(out, f)
	}
	if len(out) == 0 {
		return nil, errors.New("no folder is configured")
	}
	return out, nil
}

// networkTest downloads the test file through the outbound proxy.
func (t *Tests) networkTest(ctx context.Context) (*NetworkFigure, *Msg, error) {
	raw := ""
	if t.d.NetworkURL != nil {
		raw = t.d.NetworkURL(ctx)
	}
	if raw == "" {
		return nil, &Msg{Code: NoteNoURL, Text: "No test file address is set, so the network test was skipped. Enter the address of a file to download, or leave the test out."}, nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, nil, &Msg{Code: CodeTargetInvalid, Text: "the test file address is not an http or https address"}
	}
	client := http.DefaultClient
	if t.d.Client != nil {
		client = t.d.Client()
	}
	fig := &NetworkFigure{URL: redactURL(u)}
	if t.d.ProxyLabel != nil {
		fig.Proxy = t.d.ProxyLabel()
	}
	tctx, cancel := context.WithTimeout(ctx, MaxSeconds*time.Second/2)
	defer cancel()
	req, err := http.NewRequestWithContext(tctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, nil, &Msg{Code: CodeTargetInvalid, Text: "the test file address cannot be used"}
	}
	req.Header.Set("User-Agent", "gonzo-speedtest")
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return fig, nil, ctx.Err()
		}
		return fig, nil, &Msg{Code: CodeFetchFailed, Params: map[string]any{"reason": reasonOf(err)}, Text: "could not fetch the test file: " + scrub(err, raw)}
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fig, nil, &Msg{Code: CodeHTTPStatus, Params: map[string]any{"status": resp.StatusCode}, Text: fmt.Sprintf("the test file address answered %s", resp.Status)}
	}
	fig.FirstByteMs = time.Since(start).Milliseconds()
	first := time.Now()
	n, err := io.Copy(io.Discard, io.LimitReader(resp.Body, MaxNetworkBytes))
	fig.Bytes = n
	fig.Seconds = time.Since(first).Seconds()
	if n >= MaxNetworkBytes || (err != nil && tctx.Err() != nil && ctx.Err() == nil) {
		fig.Capped, err = true, nil
	}
	if err != nil {
		if ctx.Err() != nil {
			return fig, nil, ctx.Err()
		}
		return fig, nil, &Msg{Code: CodeFetchFailed, Params: map[string]any{"reason": reasonOf(err)}, Text: "the download of the test file broke off: " + scrub(err, raw)}
	}
	if fig.Seconds > 0 {
		fig.BytesPerSec = float64(fig.Bytes) / fig.Seconds
	}
	if fig.Bytes == 0 {
		return fig, nil, &Msg{Code: CodeEmpty, Text: "the test file was empty"}
	}
	return fig, nil, nil
}

// redactURL is u without credentials or query, safe to show and log.
func redactURL(u *url.URL) string {
	c := *u
	c.User, c.RawQuery, c.Fragment = nil, "", ""
	return c.String()
}

// scrub removes the address from an error text, which may carry credentials.
func scrub(err error, raw string) string {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err.Error()
	}
	return err.Error()
}

// ParseNetworkURL checks a test file address; "" is allowed and turns the
// network test off.
func ParseNetworkURL(raw string) error {
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return errors.New("use an http:// or https:// address of a file")
	}
	if u.User != nil {
		return errors.New("the address cannot carry a user name or password")
	}
	return nil
}
