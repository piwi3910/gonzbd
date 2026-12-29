// Package fault is the black-box fault-injection suite of Gonzo (GONZBD-95).
//
// It builds the real Gonzo binary once (with the faulttest build tag, which
// adds env-driven failure hooks, see cmd/gonzod/faulttest.go), runs
// `gonzod serve` as a subprocess against in-process NNTP servers and injects
// the failures the spec (§14, §16, §18) promises to survive: SIGKILL at
// every stage, a full disk, provider outages, worker crashes, dropped SSE
// connections and a locked database. docs/fault-tests.md maps every failure
// mode to the subtest that proves it.
package fault

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/cookiejar"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/nntptest"
)

// gonzoBin is the Gonzo executable built by TestMain.
var gonzoBin string

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	dir, err := os.MkdirTemp("", "fault-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer func() { _ = os.RemoveAll(dir) }()
	gonzoBin = filepath.Join(dir, "faultd")                                                                                                // not named gonzo: stray pkill/killall of Gonzo must not hit the suite
	out, err := exec.Command("go", "build", "-tags", "faulttest", "-o", gonzoBin, "github.com/piwi3910/gonzo/cmd/gonzod").CombinedOutput() //nolint:gosec // fixed arguments
	if err != nil {
		fmt.Fprintf(os.Stderr, "building gonzo: %v\n%s", err, out)
		return 1
	}
	return m.Run()
}

// ---- process under test ----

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

// site is one Gonzo installation (state, incomplete and complete dirs) that
// outlives the processes started on it.
type site struct {
	t       *testing.T
	dir     string
	baseEnv []string
	setup   bool
	quiet   bool  // print the logs of the last process only when the test fails
	last    *proc // the most recently started process
}

func newSite(t *testing.T, env ...string) *site {
	t.Helper()
	s := &site{t: t, dir: t.TempDir()}
	s.baseEnv = append([]string{
		"GONZO_STATE_DIR=" + s.dir + "/state",
		"GONZO_TEMP_DIR=" + s.dir + "/tmp",
		"GONZO_INCOMPLETE_DIR=" + s.incomplete(),
		"GONZO_COMPLETE_DIR=" + s.complete(),
		"GONZO_MIN_FREE_INCOMPLETE=0",
		"GONZO_MIN_FREE_COMPLETE=0",
		"GONZO_SHUTDOWN_TIMEOUT=10s",
		"GONZO_TEST_ENGINE=checkpoint=100ms,lag=1s,backoff=100ms,attempts=6,space=200ms",
		"GONZO_TEST_STAGE_BACKOFF=50ms",
	}, env...)
	return s
}

func (s *site) incomplete() string { return s.dir + "/incomplete" }
func (s *site) complete() string   { return s.dir + "/complete" }

// proc is one running `gonzod serve`.
type proc struct {
	s      *site
	cmd    *exec.Cmd
	addr   string
	logs   *syncBuffer
	exited chan struct{}
	c      *client
}

// startMu serialises the choice of a port with the start of the process that
// takes it. The port is found by listening on :0 and closing again, so two
// tests that do so at the same moment can be handed the same port: one
// process then fails to bind, and the other test's readiness check, setup
// and login reach the first test's server instead.
var startMu sync.Mutex

// start launches gonzod serve on a fresh port, waits until it is ready and
// returns it with a signed-in client. extra overrides the site's environment.
func (s *site) start(extra ...string) *proc {
	s.t.Helper()
	var p *proc
	for attempt := 1; ; attempt++ {
		var taken bool
		p, taken = s.launch(extra)
		// Tests of other packages can still take the port in between.
		if !taken || attempt == 5 {
			break
		}
	}
	addr := p.addr
	jar, _ := cookiejar.New(nil)
	p.c = &client{t: s.t, base: "http://" + addr, hc: &http.Client{Jar: jar, Timeout: 20 * time.Second}}
	creds := map[string]string{"username": "admin", "password": "correct horse"}
	if !s.setup {
		if code := p.c.json("POST", "/api/v1/auth/setup", creds, nil); code >= 300 {
			s.t.Fatalf("setup = %d", code)
		}
		s.setup = true
	} else if code := p.c.json("POST", "/api/v1/auth/login", creds, nil); code >= 300 {
		s.t.Fatalf("login = %d", code)
	}
	p.c.refreshCSRF()
	return p
}

// launch starts one process and waits until it is ready; taken reports that it
// could not bind its port.
func (s *site) launch(extra []string) (p *proc, taken bool) {
	s.t.Helper()
	startMu.Lock()
	defer startMu.Unlock()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		s.t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	cmd := exec.Command(gonzoBin, "serve") //nolint:gosec // the binary this test built
	cmd.Env = append(os.Environ(), s.baseEnv...)
	cmd.Env = append(cmd.Env, "GONZO_LISTEN="+addr, "GONZO_LOG_LEVEL=debug")
	cmd.Env = append(cmd.Env, extra...)
	logs := &syncBuffer{}
	cmd.Stdout, cmd.Stderr = logs, logs
	if err := cmd.Start(); err != nil {
		s.t.Fatal(err)
	}
	p = &proc{s: s, cmd: cmd, addr: addr, logs: logs, exited: make(chan struct{})}
	s.last = p
	go func() { _ = cmd.Wait(); close(p.exited) }()
	s.t.Cleanup(func() {
		select {
		case <-p.exited:
		default:
			_ = cmd.Process.Kill()
			<-p.exited
		}
		if s.t.Failed() && (!s.quiet || s.last == p) {
			s.t.Logf("Gonzo logs (%s):\n%s", addr, logs)
		}
	})
	waitFor(s.t, "Gonzo ready", 30*time.Second, func() bool {
		select {
		case <-p.exited:
			if strings.Contains(logs.String(), "address already in use") {
				taken = true
				return true
			}
			s.t.Fatalf("Gonzo exited during startup:\n%s", logs)
		default:
		}
		// Another Gonzo on the same address would answer too: this one says it is ready itself.
		if !strings.Contains(logs.String(), `"msg":"ready"`) {
			return false
		}
		resp, err := http.Get("http://" + addr + "/healthz/ready")
		if err != nil {
			return false
		}
		_ = resp.Body.Close()
		return resp.StatusCode == http.StatusOK
	})
	return p, taken
}

func (p *proc) running() bool {
	select {
	case <-p.exited:
		return false
	default:
		return true
	}
}

// kill9 sends SIGKILL and waits for the process to be gone.
func (p *proc) kill9() {
	p.s.t.Helper()
	_ = p.cmd.Process.Signal(syscall.SIGKILL)
	select {
	case <-p.exited:
	case <-time.After(10 * time.Second):
		p.s.t.Fatal("process survived SIGKILL")
	}
}

// term sends SIGTERM and waits for a clean exit.
func (p *proc) term(within time.Duration) {
	p.s.t.Helper()
	_ = p.cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-p.exited:
	case <-time.After(within):
		p.s.t.Fatalf("no exit within %s of SIGTERM:\n%s", within, p.logs)
	}
}

// ---- HTTP client ----

type client struct {
	t    *testing.T
	base string
	hc   *http.Client
	csrf string
}

func (c *client) try(method, path, contentType string, body io.Reader, out any) (int, error) {
	req, err := http.NewRequest(method, c.base+path, body)
	if err != nil {
		return 0, err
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
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	if out != nil && resp.StatusCode < 300 {
		if err := json.Unmarshal(b, out); err != nil {
			return resp.StatusCode, fmt.Errorf("%s %s: decode %q: %w", method, path, b, err)
		}
	}
	return resp.StatusCode, nil
}

func (c *client) do(method, path, contentType string, body io.Reader, out any) int {
	c.t.Helper()
	code, err := c.try(method, path, contentType, body, out)
	if err != nil {
		c.t.Fatal(err)
	}
	return code
}

func (c *client) json(method, path string, in, out any) int {
	c.t.Helper()
	b, _ := json.Marshal(in)
	return c.do(method, path, "application/json", bytes.NewReader(b), out)
}

func (c *client) refreshCSRF() {
	var sess struct {
		CSRFToken string `json:"csrfToken"`
	}
	c.do("GET", "/api/v1/auth/session", "", nil, &sess)
	c.csrf = sess.CSRFToken
}

func (c *client) addServer(addr, name, role string, priority int) {
	c.t.Helper()
	host, portStr, _ := net.SplitHostPort(addr)
	port, _ := strconv.Atoi(portStr)
	body := map[string]any{"name": name, "host": host, "port": port, "username": "u", "password": "p",
		"max_conns": 2, "pipeline_depth": 1, "enabled": true, "role": role, "priority": priority}
	if code := c.json("POST", "/api/v1/servers", body, nil); code != http.StatusCreated && code != http.StatusOK {
		c.t.Fatalf("create server %s = %d", name, code)
	}
}

// submitNZB posts the NZB and returns the job id; it returns ("", err) when
// the request itself failed (for example because the process was killed).
func (c *client) submitNZB(name string, nzb []byte) (string, int, error) {
	var mp bytes.Buffer
	w := multipart.NewWriter(&mp)
	fw, _ := w.CreateFormFile("nzb", name+".nzb")
	_, _ = fw.Write(nzb)
	_ = w.Close()
	var sub struct {
		IDs []string `json:"ids"`
	}
	code, err := c.try("POST", "/api/v1/jobs", w.FormDataContentType(), &mp, &sub)
	if err != nil || code != http.StatusCreated || len(sub.IDs) != 1 {
		return "", code, err
	}
	return sub.IDs[0], code, nil
}

func (c *client) submit(name string, nzb []byte) string {
	c.t.Helper()
	id, code, err := c.submitNZB(name, nzb)
	if err != nil || id == "" {
		c.t.Fatalf("submit %s: code=%d err=%v", name, code, err)
	}
	return id
}

type jobView struct {
	State       string `json:"state"`
	Explanation string `json:"explanation"`
}

func (c *client) job(id string) (jobView, error) {
	var d struct {
		Job jobView `json:"job"`
	}
	code, err := c.try("GET", "/api/v1/jobs/"+id, "", nil, &d)
	if err == nil && code != http.StatusOK {
		err = fmt.Errorf("GET job %s = %d", id, code)
	}
	return d.Job, err
}

func (c *client) state(id string) string {
	c.t.Helper()
	j, err := c.job(id)
	if err != nil {
		c.t.Fatal(err)
	}
	return j.State
}

// await polls the job until pred holds. A job that failed (and pred does not
// accept "failed") fails the test at once, with its explanation.
func (c *client) await(id, what string, d time.Duration, pred func(jobView) bool) jobView {
	c.t.Helper()
	var last jobView
	deadline := time.Now().Add(d)
	for {
		j, err := c.job(id)
		if err != nil {
			c.t.Fatal(err)
		}
		last = j
		if pred(j) {
			return last
		}
		if j.State == "failed" || j.State == "cancelled" {
			c.t.Fatalf("job %s ended %s while waiting for %s: %s", id, j.State, what, j.Explanation)
		}
		if time.Now().After(deadline) {
			c.t.Fatalf("timed out after %s waiting for %s: job %s is %s (%s)", d, what, id, j.State, j.Explanation)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func (c *client) awaitCompleted(id string, d time.Duration) {
	c.t.Helper()
	c.await(id, "job completed", d, func(j jobView) bool { return j.State == "completed" })
}

type stageAttempt struct {
	Stage   string `json:"stage"`
	Attempt int    `json:"attempt"`
	OK      bool   `json:"ok"`
	Outcome any    `json:"outcome"`
	Error   string `json:"error"`
	Log     string `json:"log"`
}

func (c *client) stageLogs(id string) []stageAttempt {
	c.t.Helper()
	var d struct {
		Stages []stageAttempt `json:"stages"`
	}
	if code := c.do("GET", "/api/v1/jobs/"+id+"/logs", "", nil, &d); code != http.StatusOK {
		c.t.Fatalf("job logs = %d", code)
	}
	return d.Stages
}

func waitFor(t *testing.T, what string, d time.Duration, f func() bool) {
	t.Helper()
	deadline := time.Now().Add(d)
	for !f() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out after %s waiting for %s", d, what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// ---- NNTP side ----

// articles is a concurrent article store a server serves from, so releases
// can be added while the server runs.
type articles struct{ m sync.Map }

func (a *articles) add(rel nntptest.Release) {
	for id, b := range rel.Articles {
		a.m.Store(id, b)
	}
}

func (a *articles) get(id string) ([]byte, bool) {
	v, ok := a.m.Load(id)
	if !ok {
		return nil, false
	}
	return v.([]byte), true
}

// news starts an NNTP server serving the added releases.
func news(t *testing.T, latency time.Duration, rels ...nntptest.Release) (*nntptest.Server, *articles) {
	t.Helper()
	a := &articles{}
	for _, r := range rels {
		a.add(r)
	}
	return nntptest.NewServer(t, nntptest.Options{ArticleFunc: a.get, Username: "u", Password: "p", Latency: latency}), a
}

func bodyRequests(s *nntptest.Server) int {
	n := 0
	for _, c := range s.Stats().BodyRequests {
		n += c
	}
	return n
}

// proxy is a TCP forwarder in front of an NNTP server whose outage the test
// controls: down closes the listener and every connection, so clients see
// connection refused as with a provider that is offline; up listens again on
// the same address.
type proxy struct {
	t      *testing.T
	target string
	addr   string
	mu     sync.Mutex
	ln     net.Listener
	conns  map[net.Conn]struct{}
}

func newProxy(t *testing.T, target string) *proxy {
	t.Helper()
	p := &proxy{t: t, target: target, conns: map[net.Conn]struct{}{}}
	p.listen("127.0.0.1:0")
	p.addr = p.ln.Addr().String()
	t.Cleanup(p.down)
	return p
}

func (p *proxy) listen(addr string) {
	var ln net.Listener
	var err error
	for i := 0; i < 100; i++ {
		if ln, err = net.Listen("tcp", addr); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil {
		p.t.Fatalf("proxy listen %s: %v", addr, err)
	}
	p.mu.Lock()
	p.ln = ln
	p.mu.Unlock()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			up, err := net.Dial("tcp", p.target)
			if err != nil {
				_ = c.Close()
				continue
			}
			p.mu.Lock()
			p.conns[c], p.conns[up] = struct{}{}, struct{}{}
			p.mu.Unlock()
			go func() { _, _ = io.Copy(up, c); _ = up.Close(); _ = c.Close() }()
			go func() { _, _ = io.Copy(c, up); _ = up.Close(); _ = c.Close() }()
		}
	}()
}

func (p *proxy) down() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.ln != nil {
		_ = p.ln.Close()
		p.ln = nil
	}
	for c := range p.conns {
		_ = c.Close()
	}
	clear(p.conns)
}

func (p *proxy) up() { p.listen(p.addr) }

// ---- releases and verification ----

// expected is a release together with the files its published output must
// hold, byte for byte.
type expected struct {
	name  string
	rel   nntptest.Release
	files map[string][]byte
}

func randBytes(seed int64, n int) []byte {
	var key [32]byte
	binary.LittleEndian.PutUint64(key[:], uint64(seed)) //nolint:gosec // bit pattern reuse is intended
	b := make([]byte, n)
	_, _ = rand.NewChaCha8(key).Read(b)
	return b
}

// plain is a release of count files of size bytes, published as they are.
func plain(name string, seed int64, count, size, articleSize int) expected {
	spec := nntptest.ReleaseSpec{Name: name, ArticleSize: articleSize}
	for i := range count {
		spec.Files = append(spec.Files, nntptest.FileSpec{Name: fmt.Sprintf("file%d.bin", i), Size: size})
	}
	rel := nntptest.GenerateRelease(seed, spec)
	e := expected{name: name, rel: rel, files: map[string][]byte{}}
	for _, f := range rel.Files {
		e.files[f.Name] = f.Data
	}
	return e
}

// zipped is a release holding one zip archive; its output is the extracted
// payload, so the job passes through the extract worker.
func zipped(name string, seed int64, size int) expected {
	payload := randBytes(seed, size)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.CreateHeader(&zip.FileHeader{Name: "payload.bin", Method: zip.Store})
	_, _ = w.Write(payload)
	_ = zw.Close()
	return expected{
		name:  name,
		rel:   nntptest.ReleaseFromFiles(name, map[string][]byte{name + ".zip": buf.Bytes()}),
		files: map[string][]byte{"payload.bin": payload},
	}
}

// verifyOutput checks the complete directory: every expected release is
// published exactly once with the exact bytes, nothing else is there (no
// duplicates "(2)", no staging leftovers, no partial directories).
func verifyOutput(t *testing.T, complete string, want ...expected) {
	t.Helper()
	entries, err := os.ReadDir(complete)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, e := range withoutProbes(entries) {
		seen[e.Name()] = false
	}
	for _, w := range want {
		if _, ok := seen[w.name]; !ok {
			t.Errorf("%s: missing from the complete directory (have %v)", w.name, names(entries))
			continue
		}
		seen[w.name] = true
		dir := filepath.Join(complete, w.name)
		got := map[string][]byte{}
		_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err == nil && d.Type().IsRegular() {
				rel, _ := filepath.Rel(dir, p)
				got[filepath.ToSlash(rel)], _ = os.ReadFile(p) //nolint:gosec // test path
			}
			return nil
		})
		for n, data := range w.files {
			if !bytes.Equal(got[n], data) {
				t.Errorf("%s/%s differs from the posted data (got %d bytes, want %d)", w.name, n, len(got[n]), len(data))
			}
		}
		for n := range got {
			if _, ok := w.files[n]; !ok {
				t.Errorf("%s: unexpected file %s in the output", w.name, n)
			}
		}
	}
	for n, used := range seen {
		if !used {
			t.Errorf("unexpected entry %q in the complete directory (duplicate, staging leftover or partial output)", n)
		}
	}
}

// probePrefix starts the name of the file of Gonzo's disk write probe (internal/syshealth). The probe
// writes it into the complete directory while it runs and removes it when it ends, so a test that reads
// the directory at a bad moment sees it: it is not output, and not a leftover of the job.
const probePrefix = ".gonzo-health-"

// withoutProbes drops the files of Gonzo's disk write probe from a directory listing.
func withoutProbes(es []os.DirEntry) []os.DirEntry {
	var out []os.DirEntry
	for _, e := range es {
		if !strings.HasPrefix(e.Name(), probePrefix) {
			out = append(out, e)
		}
	}
	return out
}

func names(es []os.DirEntry) []string {
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	return out
}

// emptyDir fails if dir holds anything.
func emptyDir(t *testing.T, dir, why string) {
	t.Helper()
	entries, _ := os.ReadDir(dir)
	if entries = withoutProbes(entries); len(entries) != 0 {
		t.Fatalf("%s: %s is not empty: %v", why, dir, names(entries))
	}
}

// pidAlive reports whether pid is a running process (a zombie counts as gone).
func pidAlive(pid int) bool {
	if err := syscall.Kill(pid, 0); err != nil {
		return false
	}
	out, err := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output() //nolint:gosec // test helper
	if err != nil {
		return false
	}
	return !strings.HasPrefix(strings.TrimSpace(string(out)), "Z")
}

// workerPIDs lists the pids workers recorded in dir (see
// GONZO_TEST_WORKER_DIR), by kind.
func workerPIDs(dir, kind string) []int {
	entries, _ := os.ReadDir(dir)
	var pids []int
	for _, e := range entries {
		if k, p, ok := strings.Cut(e.Name(), "."); ok && k == kind {
			if n, err := strconv.Atoi(p); err == nil {
				pids = append(pids, n)
			}
		}
	}
	return pids
}

func waitWorker(t *testing.T, dir, kind string) int {
	t.Helper()
	var pid int
	waitFor(t, kind+" worker to start", 30*time.Second, func() bool {
		if p := workerPIDs(dir, kind); len(p) > 0 {
			pid = p[len(p)-1]
			return true
		}
		return false
	})
	return pid
}

// reapWorkers makes sure no worker the test saw outlives the test; on Linux
// the kernel must already have killed them (Pdeathsig), elsewhere the test
// does it and says so.
func reapWorkers(t *testing.T, dir string, parentKilled bool) {
	t.Helper()
	for _, kind := range []string{"extract", "repair"} {
		for _, pid := range workerPIDs(dir, kind) {
			if parentKilled && pidAlive(pid) && runtime.GOOS == "linux" {
				waitFor(t, fmt.Sprintf("orphaned %s worker %d to die with its supervisor", kind, pid), 10*time.Second, func() bool { return !pidAlive(pid) })
			}
			if pidAlive(pid) {
				if !parentKilled {
					t.Errorf("%s worker %d still running", kind, pid)
				}
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}
	}
}
