package syshealth

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/internal/servers"
)

func wait(t *testing.T, ts *Tests) Result {
	t.Helper()
	done := make(chan struct{})
	go func() { ts.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("the test run did not end")
	}
	s := ts.Snapshot()
	if s.Current != nil {
		t.Fatalf("a run is still current: %+v", s.Current)
	}
	return Result{}
}

func newsServer(t *testing.T, o nntptest.Options) servers.Server {
	t.Helper()
	ns := nntptest.NewServer(t, o)
	host, port, _ := net.SplitHostPort(ns.Addr())
	p, _ := strconv.Atoi(port)
	return servers.Server{ID: "s1", Name: "Local", Host: host, Port: p, Enabled: true, MaxConns: 3}
}

func articleIDs(n int) []string {
	ids := make([]string, n)
	for i := range ids {
		ids[i] = "art" + strconv.Itoa(i) + "@test"
	}
	return ids
}

func TestSpeedTests(t *testing.T) {
	body := []byte(strings.Repeat("abcdefghij0123456789\r\n", 5000)) // about 110 kB

	t.Run("server test downloads articles and reports figures", func(t *testing.T) {
		s := newsServer(t, nntptest.Options{ArticleFunc: func(string) ([]byte, bool) { return body, true }})
		ts := NewTests(TestDeps{
			Server:   func(context.Context, string) (servers.Server, error) { return s, nil },
			Articles: func(context.Context) ([]string, string, error) { return articleIDs(30), `job "x"`, nil },
		})
		started, err := ts.Start(Request{Kind: KindServer, ServerID: "s1", Articles: 12})
		if err != nil || started.State != StateRunning {
			t.Fatalf("got %+v, %v", started, err)
		}
		wait(t, ts)
		got := ts.Snapshot().Servers
		if len(got) != 1 || got[0].State != StateDone || got[0].Server == nil {
			t.Fatalf("got %+v", got)
		}
		f := got[0].Server
		if f.Articles != 12 || f.Bytes < 12*int64(len(body))/2 || f.BytesPerSec <= 0 || f.Connections != 3 ||
			f.PerConnBytesPerSec <= 0 || f.PerConnBytesPerSec > f.BytesPerSec || f.ArticleSource == "" {
			t.Fatalf("figures: %+v", f)
		}
		if ts.PerConn() != f.PerConnBytesPerSec {
			t.Fatalf("PerConn %v != %v", ts.PerConn(), f.PerConnBytesPerSec)
		}
	})

	t.Run("server test stops at its article count and byte bound", func(t *testing.T) {
		s := newsServer(t, nntptest.Options{ArticleFunc: func(string) ([]byte, bool) { return body, true }})
		ts := NewTests(TestDeps{
			Server:   func(context.Context, string) (servers.Server, error) { return s, nil },
			Articles: func(context.Context) ([]string, string, error) { return articleIDs(5), "a job", nil },
		})
		// 1000 asked, 5 available, never more than the maximum.
		if _, err := ts.Start(Request{Kind: KindServer, ServerID: "s1", Articles: 1000}); err != nil {
			t.Fatal(err)
		}
		wait(t, ts)
		if f := ts.Snapshot().Servers[0].Server; f.Articles != 5 {
			t.Fatalf("got %d articles", f.Articles)
		}
	})

	t.Run("a server that is unreachable fails with the reason; no articles still times the connection", func(t *testing.T) {
		ts := NewTests(TestDeps{
			Server: func(context.Context, string) (servers.Server, error) {
				return servers.Server{ID: "s1", Name: "Down", Host: "127.0.0.1", Port: 1, MaxConns: 2}, nil
			},
		})
		if _, err := ts.Start(Request{Kind: KindServer, ServerID: "s1"}); err != nil {
			t.Fatal(err)
		}
		wait(t, ts)
		if r := ts.Snapshot().Servers[0]; r.State != StateFailed || r.Error == "" {
			t.Fatalf("got %+v", r)
		}
		s := newsServer(t, nntptest.Options{})
		ts = NewTests(TestDeps{Server: func(context.Context, string) (servers.Server, error) { return s, nil },
			Articles: func(context.Context) ([]string, string, error) { return nil, "", errors.New("none") }})
		if _, err := ts.Start(Request{Kind: KindServer, ServerID: "s1"}); err != nil {
			t.Fatal(err)
		}
		wait(t, ts)
		if r := ts.Snapshot().Servers[0]; r.State != StateDone || r.Note == "" || r.Server.Articles != 0 {
			t.Fatalf("got %+v", r)
		}
	})

	t.Run("an unknown server and a bad request are refused", func(t *testing.T) {
		ts := NewTests(TestDeps{Server: func(context.Context, string) (servers.Server, error) {
			return servers.Server{}, servers.ErrNotFound
		}})
		if _, err := ts.Start(Request{Kind: "x"}); err == nil {
			t.Fatal("unknown kind accepted")
		}
		if _, err := ts.Start(Request{Kind: KindServer}); err == nil {
			t.Fatal("server test without a server accepted")
		}
		if _, err := ts.Start(Request{Kind: KindServer, ServerID: "nope"}); err != nil {
			t.Fatal(err)
		}
		wait(t, ts)
		if r := ts.Snapshot().Servers[0]; r.State != StateFailed {
			t.Fatalf("got %+v", r)
		}
	})

	t.Run("two tests never run at once, and a run can be cancelled", func(t *testing.T) {
		release := make(chan struct{})
		slowSrv := nntptest.Options{ArticleFunc: func(string) ([]byte, bool) {
			<-release
			return body, true
		}}
		s := newsServer(t, slowSrv)
		ts := NewTests(TestDeps{
			Server:   func(context.Context, string) (servers.Server, error) { return s, nil },
			Articles: func(context.Context) ([]string, string, error) { return articleIDs(20), "a job", nil },
			Dirs:     func() []Dir { return nil },
		})
		if _, err := ts.Start(Request{Kind: KindServer, ServerID: "s1", Seconds: 30}); err != nil {
			t.Fatal(err)
		}
		if _, err := ts.Start(Request{Kind: KindDisk}); !errors.Is(err, ErrBusy) {
			t.Fatalf("a second test started: %v", err)
		}
		if _, err := ts.Start(Request{Kind: KindNetwork}); !errors.Is(err, ErrBusy) {
			t.Fatalf("a third test started: %v", err)
		}
		time.Sleep(100 * time.Millisecond) // connected and waiting for an article
		if !ts.Cancel() {
			t.Fatal("nothing to cancel")
		}
		close(release)
		wait(t, ts)
		if r := ts.Snapshot().Servers[0]; r.State != StateCancelled {
			t.Fatalf("got %+v", r)
		}
		if ts.Cancel() {
			t.Fatal("cancelled with nothing running")
		}
		// And a new run is possible afterwards.
		if _, err := ts.Start(Request{Kind: KindDisk}); err != nil {
			t.Fatal(err)
		}
		wait(t, ts)
	})

	t.Run("disk test writes in incomplete and complete and removes its files", func(t *testing.T) {
		inc, comp := t.TempDir(), t.TempDir()
		ts := NewTests(TestDeps{Dirs: func() []Dir {
			return []Dir{{"incomplete", inc}, {"complete", comp}, {"temp", t.TempDir()}}
		}})
		if _, err := ts.Start(Request{Kind: KindDisk}); err != nil {
			t.Fatal(err)
		}
		wait(t, ts)
		r := ts.Snapshot().Disk
		if r == nil || r.State != StateDone || len(r.Disks) != 2 {
			t.Fatalf("got %+v", r)
		}
		for _, d := range r.Disks {
			if d.Bytes <= 0 || d.BytesPerSec <= 0 || d.Error != "" {
				t.Fatalf("figures: %+v", d)
			}
		}
		for _, dir := range []string{inc, comp} {
			if left, _ := os.ReadDir(dir); len(left) != 0 {
				t.Fatalf("%s still holds %d files", dir, len(left))
			}
		}
	})

	t.Run("disk test reports a folder that cannot be written", func(t *testing.T) {
		ts := NewTests(TestDeps{Dirs: func() []Dir { return []Dir{{"incomplete", t.TempDir()}, {"complete", "/nonexistent/gz"}} }})
		if _, err := ts.Start(Request{Kind: KindDisk}); err != nil {
			t.Fatal(err)
		}
		wait(t, ts)
		r := ts.Snapshot().Disk
		if r.State != StateDone || r.Disks[1].Error == "" || r.Disks[0].Error != "" {
			t.Fatalf("got %+v", r)
		}
	})

	t.Run("network test downloads the file through the given client", func(t *testing.T) {
		payload := make([]byte, 3<<20)
		var hits atomic.Int32
		web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			_, _ = w.Write(payload)
		}))
		defer web.Close()
		var viaClient atomic.Bool
		ts := NewTests(TestDeps{
			NetworkURL: func(context.Context) string { return web.URL + "/file?token=secret" },
			Client: func() *http.Client {
				viaClient.Store(true)
				return web.Client()
			},
			ProxyLabel: func() string { return "http://proxy.lan:3128" },
		})
		if _, err := ts.Start(Request{Kind: KindNetwork}); err != nil {
			t.Fatal(err)
		}
		wait(t, ts)
		r := ts.Snapshot().Network
		if r == nil || r.State != StateDone || r.Network.Bytes != int64(len(payload)) || r.Network.BytesPerSec <= 0 || !viaClient.Load() || hits.Load() != 1 {
			t.Fatalf("got %+v", r)
		}
		if strings.Contains(r.Network.URL, "secret") || r.Network.Proxy != "http://proxy.lan:3128" {
			t.Fatalf("the shown address leaks the query or lacks the proxy: %+v", r.Network)
		}
	})

	t.Run("network test without an address is skipped and says so", func(t *testing.T) {
		ts := NewTests(TestDeps{NetworkURL: func(context.Context) string { return "" }})
		if _, err := ts.Start(Request{Kind: KindNetwork}); err != nil {
			t.Fatal(err)
		}
		wait(t, ts)
		r := ts.Snapshot().Network
		if r.State != StateSkipped || !strings.Contains(r.Note, "No test file address") {
			t.Fatalf("got %+v", r)
		}
	})

	t.Run("network test fails clearly on an error status", func(t *testing.T) {
		web := httptest.NewServer(http.NotFoundHandler())
		defer web.Close()
		ts := NewTests(TestDeps{NetworkURL: func(context.Context) string { return web.URL }, Client: web.Client})
		if _, err := ts.Start(Request{Kind: KindNetwork}); err != nil {
			t.Fatal(err)
		}
		wait(t, ts)
		if r := ts.Snapshot().Network; r.State != StateFailed || !strings.Contains(r.Error, "404") {
			t.Fatalf("got %+v", r)
		}
	})

	t.Run("pause downloads only on request and resumes after", func(t *testing.T) {
		var paused, resumed atomic.Int32
		d := TestDeps{
			Dirs: func() []Dir { return []Dir{{"incomplete", t.TempDir()}} },
			Pause: func(context.Context) (func(), error) {
				paused.Add(1)
				return func() { resumed.Add(1) }, nil
			},
		}
		ts := NewTests(d)
		if _, err := ts.Start(Request{Kind: KindDisk}); err != nil {
			t.Fatal(err)
		}
		wait(t, ts)
		if paused.Load() != 0 {
			t.Fatal("paused without being asked")
		}
		if _, err := ts.Start(Request{Kind: KindDisk, PauseDownloads: true}); err != nil {
			t.Fatal(err)
		}
		wait(t, ts)
		if paused.Load() != 1 || resumed.Load() != 1 || !ts.Snapshot().Disk.Paused {
			t.Fatalf("paused %d, resumed %d", paused.Load(), resumed.Load())
		}
		// Already paused by the user: nothing to resume.
		d.Pause = func(context.Context) (func(), error) { paused.Add(1); return nil, nil }
		ts = NewTests(d)
		if _, err := ts.Start(Request{Kind: KindDisk, PauseDownloads: true}); err != nil {
			t.Fatal(err)
		}
		wait(t, ts)
		if resumed.Load() != 1 {
			t.Fatal("resumed downloads the user had paused")
		}
	})
}

func TestParseNetworkURL(t *testing.T) {
	for raw, ok := range map[string]bool{"": true, "https://a.example/f.bin": true, "http://10.0.0.1:8080/f": true,
		"ftp://a/f": false, "a.example/f": false, "https://u:p@a.example/f": false} {
		if (ParseNetworkURL(raw) == nil) != ok {
			t.Errorf("%q: ok=%v", raw, ok)
		}
	}
}
