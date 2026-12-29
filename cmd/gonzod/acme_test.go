package main

import (
	"context"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/acmetls"
	"github.com/piwi3910/gonzo/internal/acmetls/acmetest"
	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/httpserver"
	"github.com/piwi3910/gonzo/internal/store"
)

type livePublisher struct {
	mu     sync.Mutex
	topics []string
}

func (p *livePublisher) Publish(topic, _ string, _ any) {
	p.mu.Lock()
	p.topics = append(p.topics, topic)
	p.mu.Unlock()
}

func (p *livePublisher) count(topic string) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	n := 0
	for _, t := range p.topics {
		if t == topic {
			n++
		}
	}
	return n
}

// TestACMEFailureEvent fails if a failed certificate request does not raise exactly one live event and
// one Activity entry, as a code with parameters, or if plain HTTP stops answering while it fails.
func TestACMEFailureEvent(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gonzo.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	act := activity.New(st)
	pub := &livePublisher{}
	act.SetPublisher(pub)
	go func() { _ = act.Run(ctx) }()

	// plain HTTP, the main listener
	srv := httpserver.New(httpserver.Options{Addr: "127.0.0.1:0"})
	srv.MarkStarted()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(ctx, ln) }()

	// a certificate authority that cannot validate the name
	ca := acmetest.New(ln.Addr().String())
	defer ca.Close()
	ca.FailValidation(true)
	solver := acmetls.NewHTTP01()
	srv.SetACMEChallenge(solver)
	mgr := acmetls.NewManager(acmetls.Options{
		Store: acmetls.NewStore(t.TempDir()), Solver: solver, Report: acmeReporter(act), RetryWait: time.Millisecond,
	})
	mgr.SetConfig(acmetls.Config{Enabled: true, Domains: []string{"gonzo.test"}, AcceptTerms: true, Directory: ca.DirectoryURL()})
	mgr.Step(ctx)

	var page activity.Page
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		page, err = act.List(ctx, activity.Filter{Type: "acme.", Limit: 10})
		if err == nil && len(page.Events) > 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(200 * time.Millisecond) // a second entry would have arrived by now
	page, err = act.List(ctx, activity.Filter{Type: "acme.", Limit: 10})
	if err != nil || len(page.Events) != 1 {
		t.Fatalf("%d entries (err %v), want exactly one", len(page.Events), err)
	}
	e := page.Events[0]
	if e.Type != acmetls.EventIssueFailed || e.Level != activity.LevelError || e.Params["reason"] != acmetls.CodeChallenge ||
		e.Params["attempt"] != float64(1) || e.Params["retry_at"] == nil {
		t.Fatalf("entry = %+v", e)
	}
	if strings.Contains(e.Title+e.Detail, "PRIVATE KEY") {
		t.Fatal("a key in the entry")
	}
	if n := pub.count("activity"); n != 1 {
		t.Fatalf("%d live events, want 1", n)
	}
	// plain HTTP is still there
	resp, err := http.Get("http://" + ln.Addr().String() + "/healthz/live")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("plain HTTP: %v %v", resp, err)
	}
	_ = resp.Body.Close()
}
