package engine

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/internal/store"
)

// env is a store, job repo and download directories for one test.
type env struct {
	t       *testing.T
	dbPath  string
	st      *store.Store
	repo    *job.Repo
	inc     string
	comp    string
	servers *source
}

func newEnv(t *testing.T) *env {
	t.Helper()
	dir := t.TempDir()
	v := &env{t: t, dbPath: filepath.Join(dir, "gonzbd.db"), inc: filepath.Join(dir, "incomplete"), comp: filepath.Join(dir, "complete"), servers: &source{}}
	v.open()
	return v
}

func (v *env) open() {
	st, err := store.Open(context.Background(), v.dbPath)
	if err != nil {
		v.t.Fatal(err)
	}
	v.st = st
	v.repo = job.NewRepo(st)
	v.t.Cleanup(func() { _ = st.Close() })
}

// reopen simulates a process restart: a fresh store handle on the same file.
func (v *env) reopen() {
	v.t.Helper()
	if err := v.st.Close(); err != nil {
		v.t.Fatal(err)
	}
	v.open()
}

func (v *env) engine(mod func(*Options)) *Engine {
	o := Options{
		Jobs: v.repo, Store: v.st, Servers: v.servers,
		IncompleteDir: v.inc, CompleteDir: v.comp,
		MemoryBudget: 16 << 20, CheckpointInterval: 50 * time.Millisecond,
		Backoff: 5 * time.Millisecond, ProgressInterval: 50 * time.Millisecond,
		// The tests' files are small: windows of the default size would hold
		// a whole file and the tests that count writes would see none. This
		// is the article size of slowRelease: one write per article.
		WriteWindow: 20_000,
	}
	if mod != nil {
		mod(&o)
	}
	return New(o)
}

func (v *env) submit(name string, rel nntptest.Release) job.Job {
	v.t.Helper()
	j, err := v.repo.Create(context.Background(), job.NewJob{Name: name, NZB: rel.NZB})
	if err != nil {
		v.t.Fatal(err)
	}
	v.advance(j.ID, job.Queued)
	return j
}

func (v *env) advance(id string, states ...job.State) {
	v.t.Helper()
	for _, s := range states {
		if err := v.repo.Transition(context.Background(), id, s, "test "+string(s)); err != nil {
			v.t.Fatalf("transition %s -> %s: %v", id, s, err)
		}
	}
}

func (v *env) state(id string) job.Job {
	v.t.Helper()
	j, err := v.repo.Get(context.Background(), id)
	if err != nil {
		v.t.Fatal(err)
	}
	return j
}

func (v *env) waitState(id string, d time.Duration, states ...job.State) job.Job {
	v.t.Helper()
	deadline := time.Now().Add(d)
	for {
		j := v.state(id)
		for _, s := range states {
			if j.State == s {
				return j
			}
		}
		if time.Now().After(deadline) {
			v.t.Fatalf("job %s: state %s (%q), want one of %v after %v", id, j.State, j.Explanation, states, d)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// start runs the engine until the returned stop function is called.
func (v *env) start(e *Engine) (stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); _ = e.Run(ctx) }()
	var once sync.Once
	stop = func() { once.Do(func() { cancel(); <-done }) }
	v.t.Cleanup(stop)
	return stop
}

// source is a mutable dl.ServerSource.
type source struct {
	mu sync.Mutex
	s  []dl.Server
}

func (s *source) Eligible() []dl.Server {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]dl.Server(nil), s.s...)
}

func (s *source) set(srv ...dl.Server) {
	s.mu.Lock()
	s.s = srv
	s.mu.Unlock()
}

// connFetcher is a dl.Fetcher over a fixed set of nntp connections that are
// dialled lazily and replaced after any error other than "not found".
type connFetcher struct {
	addr  string
	slots chan *nntp.Conn
}

func newConnFetcher(t testing.TB, addr string, n int) *connFetcher {
	f := &connFetcher{addr: addr, slots: make(chan *nntp.Conn, n)}
	for range n {
		f.slots <- nil
	}
	t.Cleanup(func() {
		for range n {
			if c := <-f.slots; c != nil {
				_ = c.Close()
			}
		}
	})
	return f
}

// take returns a connection, dialling one when the slot has none; put gives
// it back, closing it after any error other than "not found".
func (f *connFetcher) take(ctx context.Context) (*nntp.Conn, error) {
	var c *nntp.Conn
	select {
	case c = <-f.slots:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if c == nil {
		host, port, _ := net.SplitHostPort(f.addr)
		p, _ := strconv.Atoi(port)
		var err error
		if c, err = nntp.Dial(ctx, nntp.Config{Host: host, Port: p, DialTimeout: 5 * time.Second, IOTimeout: 5 * time.Second}); err != nil {
			f.slots <- nil
			return nil, err
		}
	}
	return c, nil
}

func (f *connFetcher) put(c *nntp.Conn, err error) {
	if err != nil && !errors.Is(err, nntp.ErrArticleNotFound) {
		_ = c.Close()
		c = nil
	}
	f.slots <- c
}

func (f *connFetcher) Body(ctx context.Context, id string, dst []byte) ([]byte, error) {
	c, err := f.take(ctx)
	if err != nil {
		return dst, err
	}
	out, err := c.Body(ctx, id, dst)
	f.put(c, err)
	return out, err
}

// BodyStream makes connFetcher a dl.StreamFetcher, so the engine tests that
// use it run the streaming path.
func (f *connFetcher) BodyStream(ctx context.Context, id string, d dl.BodyDecoder) error {
	c, err := f.take(ctx)
	if err != nil {
		return err
	}
	err = c.BodyStream(ctx, id, d)
	f.put(c, err)
	return err
}

// bodyOnly hides everything but Body of a fetcher, so the engine takes its
// buffered fallback.
type bodyOnly struct{ dl.Fetcher }

// tracker proves no article is ever in flight on two servers at once.
type tracker struct {
	mu         sync.Mutex
	inflight   map[string]int
	violations []string
}

type trackedFetcher struct {
	inner dl.Fetcher
	tr    *tracker
}

func (f trackedFetcher) Body(ctx context.Context, id string, dst []byte) ([]byte, error) {
	f.tr.mu.Lock()
	if f.tr.inflight == nil {
		f.tr.inflight = map[string]int{}
	}
	f.tr.inflight[id]++
	if f.tr.inflight[id] > 1 {
		f.tr.violations = append(f.tr.violations, id)
	}
	f.tr.mu.Unlock()
	out, err := f.inner.Body(ctx, id, dst)
	f.tr.mu.Lock()
	f.tr.inflight[id]--
	f.tr.mu.Unlock()
	return out, err
}

// usage records outcomes per server.
type usage struct {
	mu  sync.Mutex
	got map[string]map[dl.Outcome]int
	rec map[string]int
}

func (u *usage) Record(server string, _ int64, o dl.Outcome) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.got == nil {
		u.got = map[string]map[dl.Outcome]int{}
	}
	if u.got[server] == nil {
		u.got[server] = map[dl.Outcome]int{}
	}
	u.got[server][o]++
}

// Recovered implements dl.RecoverySink.
func (u *usage) Recovered(server string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.rec == nil {
		u.rec = map[string]int{}
	}
	u.rec[server]++
}

func (u *usage) recovered(server string) int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.rec[server]
}

func (u *usage) count(o dl.Outcome) int {
	u.mu.Lock()
	defer u.mu.Unlock()
	n := 0
	for _, m := range u.got {
		n += m[o]
	}
	return n
}

// events counts published messages.
type events struct{ n atomic.Int64 }

func (e *events) Publish(string, string, any) { e.n.Add(1) }

// countingWriter wraps a file writer, counting bytes and optionally delaying.
type countingWriter struct {
	w     io.WriterAt
	delay time.Duration
	bytes *atomic.Int64
	n     *atomic.Int64
}

func (c countingWriter) WriteAt(p []byte, off int64) (int, error) {
	if c.delay > 0 {
		time.Sleep(c.delay)
	}
	n, err := c.w.WriteAt(p, off)
	c.bytes.Add(int64(n))
	c.n.Add(1)
	return n, err
}

func totalBodyRequests(s *nntptest.Server) int {
	n := 0
	for _, c := range s.Stats().BodyRequests {
		n += c
	}
	return n
}

func sortedIDs(rel nntptest.Release) []string {
	ids := make([]string, 0, len(rel.Articles))
	for id := range rel.Articles {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// checkOutput verifies every file of rel is in dir, byte for byte.
func checkOutput(t *testing.T, dir string, rel nntptest.Release) {
	t.Helper()
	for _, f := range rel.Files {
		got, err := os.ReadFile(filepath.Join(dir, f.Name)) //nolint:gosec // test path
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, f.Data) {
			t.Fatalf("%s: content differs (got %d bytes, want %d)", f.Name, len(got), len(f.Data))
		}
	}
}

func outputPath(t *testing.T, v *env, id string) string {
	t.Helper()
	var p string
	if err := v.st.Read().QueryRow(`SELECT output_path FROM jobs WHERE id = ?`, id).Scan(&p); err != nil {
		t.Fatal(err)
	}
	return p
}

func checkpointDone(t *testing.T, v *env, id string) (perFile map[int]int, total int) {
	t.Helper()
	rows, err := v.st.Read().Query(`SELECT idx, bitmap FROM download_files WHERE job_id = ?`, id)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	perFile = map[int]int{}
	for rows.Next() {
		var idx int
		var bm []byte
		if err := rows.Scan(&idx, &bm); err != nil {
			t.Fatal(err)
		}
		perFile[idx] = popcount(bm)
		total += perFile[idx]
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return perFile, total
}

func waitFor(t *testing.T, d time.Duration, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(d)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out after %v waiting for %s", d, what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}
