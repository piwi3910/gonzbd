package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/backup"
	"github.com/piwi3910/gonzo/internal/buildinfo"
	"github.com/piwi3910/gonzo/internal/nntptest"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/store"
)

type running struct {
	addr string
	dir  string
	logs *syncBuffer
	stop func()
}

// syncBuffer is a bytes.Buffer safe to read while serve still writes logs.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// A fresh database costs about 126 fsyncs to create: 106 migrations, each its own
// synchronous=FULL commit, plus the first settings. On a disk that other test
// binaries share, a start that takes 100 ms here took over 10 s once fsync took
// 100 ms, and "timed out waiting for ready" followed with nothing wrong in the
// server (strace -e inject=fsync:delay_enter=100000 reproduces it). So the serve
// tests start from a database that already has its migrations, made once per test
// process, which leaves the start with a few commits. Tests of the migrations
// themselves use the store package, not this helper.
var migratedDB struct {
	once sync.Once
	dir  string
	err  error
}

// seedMigratedDB copies the migrated template into a state directory.
func seedMigratedDB(t *testing.T, stateDir string) {
	t.Helper()
	migratedDB.once.Do(func() {
		migratedDB.dir, migratedDB.err = os.MkdirTemp("", "gonzo-migrated-db")
		if migratedDB.err != nil {
			return
		}
		ctx := context.Background()
		st, err := store.Open(ctx, filepath.Join(migratedDB.dir, backup.DBFile))
		if err != nil {
			migratedDB.err = err
			return
		}
		// What the first start records, so the next one is no upgrade and writes no backup.
		if err := settings.New(st).Set(ctx, settings.KeyLastVersion, buildinfo.Version); err != nil {
			migratedDB.err = err
		}
		if err := st.Close(); err != nil && migratedDB.err == nil {
			migratedDB.err = err
		}
	})
	if migratedDB.err != nil {
		t.Fatalf("migrated database template: %v", migratedDB.err)
	}
	b, err := os.ReadFile(filepath.Join(migratedDB.dir, backup.DBFile)) //nolint:gosec // the template this process made
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(stateDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stateDir, backup.DBFile), b, 0o600); err != nil { //nolint:gosec // stateDir is the test's own temp dir
		t.Fatal(err)
	}
}

// removeMigratedDB deletes the template when the test binary ends.
func removeMigratedDB() {
	if migratedDB.dir != "" {
		_ = os.RemoveAll(migratedDB.dir)
	}
}

func startServe(t *testing.T, extraEnv ...string) *running {
	t.Helper()
	return startServeHooked(t, nil, extraEnv...)
}

// startServeHooked is startServe that hands the app to started when it has started (for a test that
// reads the app's routes or reaches into its parts). The hook is the test's own: other servers of the
// process, one of a test running beside this one, do not call it.
func startServeHooked(t *testing.T, started func(*app), extraEnv ...string) *running {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	// Each server gets a torrent port of its own: the default (51413) is one per machine, and a
	// server of another test run (or another package of the same run) holding it fails every
	// torrent job of this one with "address already in use".
	pl, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	torrentPort := pl.Addr().(*net.TCPAddr).Port
	_ = pl.Close()
	dir := t.TempDir()
	seedMigratedDB(t, dir+"/state")
	env := []string{
		"GONZO_TORRENT_PORT=" + strconv.Itoa(torrentPort),
		"GONZO_LISTEN=" + addr,
		"GONZO_STATE_DIR=" + dir + "/state",
		"GONZO_TEMP_DIR=" + dir + "/tmp",
		"GONZO_INCOMPLETE_DIR=" + dir + "/incomplete",
		"GONZO_COMPLETE_DIR=" + dir + "/complete",
	}
	env = append(env, extraEnv...)
	if started != nil {
		key := dir + "/incomplete"
		startedFor.Store(key, started)
		t.Cleanup(func() { startedFor.Delete(key) })
	}
	ctx, cancel := context.WithCancel(context.Background())
	logs := &syncBuffer{}
	done := make(chan error, 1)
	go func() { done <- runServe(ctx, "", env, logs) }()
	r := &running{addr: addr, dir: dir, logs: logs}
	var once sync.Once
	r.stop = func() {
		once.Do(func() {
			cancel()
			select {
			case err := <-done:
				if err != nil {
					t.Errorf("serve returned %v", err)
				}
			case <-time.After(20 * time.Second):
				t.Error("serve did not stop after cancel")
			}
		})
	}
	t.Cleanup(r.stop)
	return r
}

func probe(addr, name string) int {
	resp, err := http.Get(fmt.Sprintf("http://%s/healthz/%s", addr, name))
	if err != nil {
		return 0
	}
	_ = resp.Body.Close()
	return resp.StatusCode
}

// waitFor polls f every 50 ms until it holds, and fails once d has passed in
// which the test process ran. A CI runner that freezes the whole process (a
// starved or paused VM; the same run failed throughput tests of internal/engine
// with the process standing still) would otherwise spend the budget of a start
// that was about to finish: the poll finds the deadline passed on waking, before
// the server it waits for has run again. A gap far beyond the poll interval is
// time the process did not run, so it is not charged. A start that is slow
// while the process runs still fails.
func waitFor(t *testing.T, what string, d time.Duration, f func() bool) {
	t.Helper()
	if !pollUntil(d, f) {
		t.Fatalf("timed out waiting for %s", what)
	}
}

// pollUntil is waitFor's loop: whether f held within d of running time.
func pollUntil(d time.Duration, f func() bool) bool {
	const (
		poll       = 50 * time.Millisecond
		stallAfter = time.Second // far above one poll, which includes a probe round trip
	)
	deadline := time.Now().Add(d)
	last := time.Now() // when the previous round began
	for !f() {
		now := time.Now()
		if gap := now.Sub(last); gap > stallAfter {
			deadline = deadline.Add(gap - poll)
		}
		if now.After(deadline) {
			return false
		}
		last = now
		time.Sleep(poll)
	}
	return true
}

// TestWaitForDoesNotChargeAStall fails if waitFor counts the time the process
// stood still against its budget (the CI failure "timed out waiting for ready"
// of a server that was starting normally), or if it stops failing a condition
// that never holds. The stall is a round that takes 2 s against a 300 ms budget.
func TestWaitForDoesNotChargeAStall(t *testing.T) {
	calls := 0
	if !pollUntil(300*time.Millisecond, func() bool {
		calls++
		if calls == 2 {
			time.Sleep(2 * time.Second)
		}
		return calls >= 3
	}) {
		t.Fatal("a stall of the process used up the budget")
	}
	start := time.Now()
	if pollUntil(300*time.Millisecond, func() bool { return false }) {
		t.Fatal("a condition that never holds was reported as met")
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Fatalf("a running process got %v for a 300 ms budget", took)
	}
}

// TestReadinessWaitsForReconciliation fails if readiness turns true before
// startup reconciliation has finished (e.g. SetReady moved before start).
func TestReadinessWaitsForReconciliation(t *testing.T) {
	release := make(chan struct{})
	entered := make(chan struct{})
	reconcileHook = func(ctx context.Context) {
		close(entered)
		select {
		case <-release:
		case <-ctx.Done():
		}
	}
	t.Cleanup(func() { reconcileHook = nil })
	r := startServe(t)
	select {
	case <-entered:
	case <-time.After(10 * time.Second):
		t.Fatalf("reconciliation never ran; logs:\n%s", r.logs)
	}
	if got := probe(r.addr, "startup"); got != http.StatusOK {
		t.Fatalf("startup probe = %d during reconciliation, want 200", got)
	}
	if got := probe(r.addr, "ready"); got == http.StatusOK {
		t.Fatal("ready before reconciliation finished")
	}
	close(release)
	waitFor(t, "ready", 10*time.Second, func() bool { return probe(r.addr, "ready") == http.StatusOK })
}

// client is a browser-like API client: cookie jar, CSRF header, Origin.
type client struct {
	t    *testing.T
	base string
	hc   *http.Client
	csrf string
}

func (c *client) do(method, path, contentType string, body io.Reader, out any) int {
	c.t.Helper()
	req, err := http.NewRequest(method, c.base+path, body)
	if err != nil {
		c.t.Fatal(err)
	}
	req.Header.Set("Origin", c.base)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if c.csrf != "" {
		req.Header.Set("X-CSRF-Token", c.csrf)
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	if out != nil && resp.StatusCode < 300 {
		if err := json.Unmarshal(b, out); err != nil {
			c.t.Fatalf("%s %s: decode %q: %v", method, path, b, err)
		}
	}
	if resp.StatusCode >= 300 {
		c.t.Logf("%s %s -> %d %s", method, path, resp.StatusCode, b)
	}
	return resp.StatusCode
}

func (c *client) json(method, path string, in, out any) int {
	c.t.Helper()
	b, _ := json.Marshal(in)
	return c.do(method, path, "application/json", bytes.NewReader(b), out)
}

// TestServeDownloadsEndToEnd fails if any wiring between auth, servers, the
// API and the engine is broken: it drives `gonzod serve` over HTTP from
// first-run setup to a completed, byte-identical download.
func TestServeDownloadsEndToEnd(t *testing.T) {
	rel := nntptest.GenerateRelease(7, nntptest.ReleaseSpec{
		Name:        "Wired.Release",
		Files:       []nntptest.FileSpec{{Name: "a.bin", Size: 1_500_000}, {Name: "b.bin", Size: 700_000}},
		ArticleSize: 200_000,
	})
	news := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Username: "u", Password: "p"})
	host, portStr, _ := net.SplitHostPort(news.Addr())
	port, _ := strconv.Atoi(portStr)

	r := startServe(t)
	waitFor(t, "ready", 10*time.Second, func() bool { return probe(r.addr, "ready") == http.StatusOK })
	jar, _ := cookiejar.New(nil)
	c := &client{t: t, base: "http://" + r.addr, hc: &http.Client{Jar: jar, Timeout: 10 * time.Second}}

	if code := c.do("GET", "/api/v1/queue", "", nil, nil); code != http.StatusForbidden {
		t.Fatalf("queue before setup = %d, want 403", code)
	}
	if code := c.json("POST", "/api/v1/auth/setup", map[string]string{"username": "admin", "password": "correct horse"}, nil); code >= 300 {
		t.Fatalf("setup = %d", code)
	}
	var sess struct {
		CSRFToken string `json:"csrfToken"`
	}
	c.do("GET", "/api/v1/auth/session", "", nil, &sess)
	c.csrf = sess.CSRFToken

	srvBody := map[string]any{"name": "test", "host": host, "port": port, "username": "u", "password": "p",
		"max_conns": 4, "pipeline_depth": 2, "enabled": true, "role": "primary"}
	if code := c.json("POST", "/api/v1/servers", srvBody, nil); code != http.StatusCreated && code != http.StatusOK {
		t.Fatalf("create server = %d", code)
	}

	var mp bytes.Buffer
	w := multipart.NewWriter(&mp)
	fw, _ := w.CreateFormFile("nzb", "Wired.Release.nzb")
	_, _ = fw.Write(rel.NZB)
	_ = w.Close()
	var sub struct {
		IDs []string `json:"ids"`
	}
	if code := c.do("POST", "/api/v1/jobs", w.FormDataContentType(), &mp, &sub); code != http.StatusCreated || len(sub.IDs) != 1 {
		t.Fatalf("submit = %d %v", code, sub.IDs)
	}

	var state string
	waitFor(t, "job completed", 60*time.Second, func() bool {
		var d struct {
			Job struct {
				State       string `json:"state"`
				Explanation string `json:"explanation"`
			} `json:"job"`
		}
		c.do("GET", "/api/v1/jobs/"+sub.IDs[0], "", nil, &d)
		state = d.Job.State
		if state == "failed" {
			t.Fatalf("job failed: %s\nlogs:\n%s", d.Job.Explanation, r.logs)
		}
		return state == "completed"
	})
	entries, _ := os.ReadDir(filepath.Join(r.dir, "complete"))
	if len(entries) != 1 {
		t.Fatalf("complete dir has %d entries, want 1", len(entries))
	}
	for _, f := range rel.Files {
		got, err := os.ReadFile(filepath.Join(r.dir, "complete", entries[0].Name(), f.Name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, f.Data) {
			t.Fatalf("%s differs from the posted data", f.Name)
		}
	}
	if !strings.Contains(r.logs.String(), "startup reconciliation") {
		t.Error("startup reconciliation was not logged")
	}
}
