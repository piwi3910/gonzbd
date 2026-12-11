// Command seed-serve starts a real gonzbd for the Playwright suite
// web/e2e/scale.e2e.ts (TestUILiveAndScale, GONZBD-96.1).
//
// It builds cmd/gonzbd, seeds a temporary state directory with thousands of
// queued and finished jobs, starts a fake news server (one huge, rate-limited
// release so the first job downloads for the whole run), starts gonzbd and
// serves it through a small reverse proxy on -listen. The proxy only exists so
// the browser tests can cut the live event stream the way a network does:
//
//	POST /__uiscale/drop-sse?hold=3000   kill open event streams and refuse new
//	                                     ones for 3000 ms (default 0)
//	GET  /__uiscale/info                 {"sse":<open streams>,"drops":<n>}
//
// Everything else is forwarded unchanged, including the Host header, so the
// session and CSRF checks behave as in production.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/test/uiscale/harness"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:18080", "address the browser talks to")
	queued := flag.Int("queued", 5000, "queued jobs behind the downloading one")
	history := flag.Int("history", 5000, "finished jobs in History")
	flag.Parse()
	if err := run(*listen, *queued, *history); err != nil {
		log.Fatalf("seed-serve: %v", err)
	}
}

func run(listen string, queued, history int) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	dir, err := os.MkdirTemp("", "gonzbd-uiscale-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()

	log.Print("building gonzbd")
	bin, err := harness.Build(dir)
	if err != nil {
		return err
	}

	// A 40 GiB release at about 4 x 1.5 MB/s lasts far longer than any run.
	rel := nntptest.NewStreamedRelease(96, nntptest.ReleaseSpec{
		Name:        "Lead.Download.2160p",
		Files:       []nntptest.FileSpec{{Name: "lead.mkv", Size: 40 << 30}},
		ArticleSize: nntptest.DefaultArticleSize,
	}, 0)
	news, err := nntptest.Listen(nntptest.Options{
		ArticleFunc: rel.Article, Username: "u", Password: "p", BytesPerSec: 1_500_000,
	})
	if err != nil {
		return err
	}
	defer news.Close()

	log.Printf("seeding %d queued and %d finished jobs", queued, history)
	start := time.Now()
	state := harness.StateDir(dir)
	if err := os.MkdirAll(state, 0o750); err != nil {
		return err
	}
	lead := job.NewJob{Name: "Lead.Download.2160p", Category: "movies", Bytes: 40 << 30, NZB: rel.NZB}
	if err := harness.Seed(ctx, state, harness.SeedSpec{Lead: &lead, Queued: queued, History: history}); err != nil {
		return err
	}
	log.Printf("seeded in %s", time.Since(start).Round(time.Millisecond))

	backend, err := harness.FreeAddr()
	if err != nil {
		return err
	}
	// A file, not our stderr: gonzbd must not hold the test runner's pipes open
	// if it outlives us.
	logFile, err := os.Create(filepath.Join(dir, "gonzbd.log")) //nolint:gosec // inside the temp dir created above
	if err != nil {
		return err
	}
	defer func() { _ = logFile.Close() }()
	inst, err := harness.Start(harness.Options{Binary: bin, Dir: dir, Listen: backend, Log: logFile, SameProcessGroup: true})
	if err != nil {
		return err
	}
	defer func() { _ = inst.Stop() }()

	// The proxy's origin is what the browser sees, so set everything up
	// through it: session cookies and the Origin check match.
	p := newProxy(backend)
	ln, err := net.Listen("tcp", listen)
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: p, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	defer func() { _ = srv.Close() }()

	c := harness.NewClient("http://" + listen)
	if err := c.Setup(); err != nil {
		return err
	}
	host, portStr, _ := net.SplitHostPort(news.Addr())
	port, _ := strconv.Atoi(portStr)
	if _, err := c.AddServer(host, port, 4); err != nil {
		return err
	}
	log.Printf("ready on http://%s (user %s)", listen, harness.Username)
	<-ctx.Done()
	return nil
}

// proxy forwards to gonzbd and can cut the event streams.
type proxy struct {
	rp *httputil.ReverseProxy

	mu    sync.Mutex
	conns map[int]chan struct{}
	next  int
	hold  time.Time
	drops int
}

func newProxy(backend string) *proxy {
	u := &url.URL{Scheme: "http", Host: backend}
	rp := httputil.NewSingleHostReverseProxy(u)
	rp.FlushInterval = -1 // events must not be buffered
	return &proxy{rp: rp, conns: map[int]chan struct{}{}}
}

func (p *proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/__uiscale/drop-sse":
		ms, _ := strconv.Atoi(r.URL.Query().Get("hold"))
		p.drop(time.Duration(ms) * time.Millisecond)
		w.WriteHeader(http.StatusNoContent)
		return
	case "/__uiscale/info":
		p.mu.Lock()
		out := map[string]int{"sse": len(p.conns), "drops": p.drops}
		p.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(out)
		return
	case "/api/v1/events":
		p.events(w, r)
		return
	}
	p.rp.ServeHTTP(w, r)
}

func (p *proxy) drop(hold time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.drops++
	p.hold = time.Now().Add(hold)
	for id, ch := range p.conns {
		close(ch)
		delete(p.conns, id)
	}
}

// events forwards one stream and aborts its connection when it is dropped.
func (p *proxy) events(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	if time.Now().Before(p.hold) {
		p.mu.Unlock()
		http.Error(w, "event stream unavailable", http.StatusServiceUnavailable)
		return
	}
	id := p.next
	p.next++
	cut := make(chan struct{})
	p.conns[id] = cut
	p.mu.Unlock()
	defer func() {
		p.mu.Lock()
		delete(p.conns, id)
		p.mu.Unlock()
	}()

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	cutDone := make(chan struct{})
	go func() {
		defer close(cutDone)
		select {
		case <-cut:
			cancel()
		case <-ctx.Done():
		}
	}()
	p.rp.ServeHTTP(w, r.WithContext(ctx))
	cancel()
	<-cutDone
	select {
	case <-cut:
		// Closing the connection without the final chunk is what a lost
		// network looks like to the browser.
		panic(http.ErrAbortHandler)
	default:
	}
}
