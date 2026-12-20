package servers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/nntptest"
	"github.com/piwi3910/gonzbd/internal/store"
)

type fakeFetcher struct{}

func (fakeFetcher) Body(context.Context, string, []byte) ([]byte, error) { return nil, nil }

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) Now() time.Time  { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) set(t time.Time) { c.mu.Lock(); c.t = t; c.mu.Unlock() }

type env struct {
	st  *store.Store
	m   *Manager
	clk *clock
	h   *http.ServeMux
}

func openStore(t *testing.T, path string) *store.Store {
	t.Helper()
	st, err := store.Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func newManager(st *store.Store, clk *clock) *Manager {
	return NewManager(NewRepo(st), ManagerOptions{
		NewFetcher:    func(Server) (dl.Fetcher, int, io.Closer) { return fakeFetcher{}, 4, nil },
		FlushInterval: time.Hour,
		Now:           clk.Now,
	})
}

func newEnv(t *testing.T) *env {
	t.Helper()
	st := openStore(t, filepath.Join(t.TempDir(), "db.sqlite"))
	clk := &clock{t: time.Date(2026, 3, 10, 12, 0, 0, 0, time.Local)}
	m := newManager(st, clk)
	if err := m.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	m.Routes(mux)
	return &env{st: st, m: m, clk: clk, h: mux}
}

func (e *env) do(t *testing.T, method, path string, body any) (int, []byte) {
	t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, httptest.NewRequest(method, path, rd))
	return rec.Code, rec.Body.Bytes()
}

func serverBody(i int) map[string]any {
	return map[string]any{
		"name": fmt.Sprintf("srv%d", i), "host": fmt.Sprintf("news%d.example.com", i), "port": 563 + i,
		"tls": true, "username": "user", "password": "s3cret-pw", "max_conns": 10 + i,
		"pipeline_depth": 2, "priority": i, "role": "primary", "enabled": true, "retention_days": 3000,
		"account": "acct", "account_max_conns": 30, "quota_bytes": 1 << 30, "quota_period": "monthly",
		"quota_reset_day": 5,
	}
}

func (e *env) create(t *testing.T, body map[string]any) serverJSON {
	t.Helper()
	code, b := e.do(t, "POST", "/api/v1/servers", body)
	if code != http.StatusCreated {
		t.Fatalf("create: %d %s", code, b)
	}
	var j serverJSON
	if err := json.Unmarshal(b, &j); err != nil {
		t.Fatal(err)
	}
	return j
}

// Fails if any response leaks a stored password or CRUD stops persisting a field.
func TestServerCRUD(t *testing.T) {
	e := newEnv(t)
	var ids []string
	for i := range 6 {
		j := e.create(t, serverBody(i))
		if j.Password != maskedPassword {
			t.Fatalf("password = %q", j.Password)
		}
		ids = append(ids, j.ID)
	}
	code, b := e.do(t, "GET", "/api/v1/servers/"+ids[2], nil)
	if code != 200 {
		t.Fatal(code, string(b))
	}
	var got serverJSON
	_ = json.Unmarshal(b, &got)
	want := serverBody(2)
	if got.Host != want["host"] || got.Port != 565 || !got.TLS || got.Username != "user" || got.MaxConns != 12 ||
		got.PipelineDepth != 2 || got.Priority != 2 || got.Role != "primary" || !got.Enabled || got.RetentionDays != 3000 ||
		got.Account != "acct" || got.AccountMaxConns != 30 || got.QuotaBytes != 1<<30 || got.QuotaPeriod != "monthly" ||
		got.QuotaResetDay != 5 || got.CreatedAt.IsZero() {
		t.Fatalf("read back %+v", got)
	}
	if code, b = e.do(t, "GET", "/api/v1/servers", nil); code != 200 {
		t.Fatal(code)
	}
	var list []serverJSON
	_ = json.Unmarshal(b, &list)
	if len(list) != 6 {
		t.Fatalf("list has %d", len(list))
	}

	// Update with an empty password keeps the stored one.
	upd := serverBody(2)
	upd["password"] = ""
	upd["role"] = "fallback"
	upd["max_conns"] = 33
	if code, b = e.do(t, "PUT", "/api/v1/servers/"+ids[2], upd); code != 200 {
		t.Fatal(code, string(b))
	}
	cur, err := e.m.repo.Get(context.Background(), ids[2])
	if err != nil {
		t.Fatal(err)
	}
	if cur.Password != "s3cret-pw" || cur.Role != "fallback" || cur.MaxConns != 33 {
		t.Fatalf("after update %+v", cur)
	}
	upd["password"] = "new-pw"
	e.do(t, "PUT", "/api/v1/servers/"+ids[2], upd)
	if cur, _ = e.m.repo.Get(context.Background(), ids[2]); cur.Password != "new-pw" {
		t.Fatalf("password not replaced: %q", cur.Password)
	}

	if code, _ = e.do(t, "DELETE", "/api/v1/servers/"+ids[2], nil); code != http.StatusNoContent {
		t.Fatal(code)
	}
	if code, _ = e.do(t, "GET", "/api/v1/servers/"+ids[2], nil); code != http.StatusNotFound {
		t.Fatal(code)
	}
	if _, ok := e.m.Stats(ids[2]); ok {
		t.Fatal("deleted server still live in the manager")
	}

	// Validation errors name the field.
	bad := serverBody(9)
	bad["port"] = 70000
	code, b = e.do(t, "POST", "/api/v1/servers", bad)
	var ve map[string]string
	_ = json.Unmarshal(b, &ve)
	if code != 400 || ve["field"] != "port" || ve["error"] == "" {
		t.Fatalf("validation: %d %s", code, b)
	}
}

// Fails if normalize accepts inconsistent quota settings, an unknown role or a missing host.
func TestServerValidation(t *testing.T) {
	ok := Server{Host: "h", Port: 119, MaxConns: 1}
	cases := map[string]func(*Server){
		"host":            func(s *Server) { s.Host = " " },
		"port":            func(s *Server) { s.Port = 0 },
		"max_conns":       func(s *Server) { s.MaxConns = 0 },
		"role":            func(s *Server) { s.Role = "boss" },
		"quota_period":    func(s *Server) { s.QuotaBytes = 5 },
		"quota_reset_day": func(s *Server) { s.QuotaPeriod = "monthly"; s.QuotaBytes = 5; s.QuotaResetDay = 29 },
	}
	for field, mut := range cases {
		s := ok
		mut(&s)
		err := s.normalize()
		ve, isVE := asVE(err)
		if !isVE || ve.Field != field {
			t.Errorf("%s: got %v", field, err)
		}
	}
	s := ok
	if err := s.normalize(); err != nil || s.Role != "primary" || s.QuotaPeriod != "none" {
		t.Fatalf("defaults: %v %+v", err, s)
	}
}

// Fails if any endpoint serialises the stored password instead of the mask.
func TestPasswordNeverReturned(t *testing.T) {
	e := newEnv(t)
	j := e.create(t, serverBody(1))
	for _, p := range []string{"/api/v1/servers", "/api/v1/servers/" + j.ID, "/api/v1/servers/" + j.ID + "/stats"} {
		_, b := e.do(t, "GET", p, nil)
		if strings.Contains(string(b), "s3cret-pw") {
			t.Fatalf("%s leaked the password: %s", p, b)
		}
	}
	_, b := e.do(t, "GET", "/api/v1/servers/"+j.ID, nil)
	if !strings.Contains(string(b), `"password":"********"`) {
		t.Fatalf("mask missing: %s", b)
	}
	nopw := serverBody(2)
	nopw["password"] = ""
	j2 := e.create(t, nopw)
	_, b = e.do(t, "GET", "/api/v1/servers/"+j2.ID, nil)
	if !strings.Contains(string(b), `"password":""`) {
		t.Fatalf("empty password should stay empty: %s", b)
	}
	// Responses to writes never echo it either.
	code, b := e.do(t, "PUT", "/api/v1/servers/"+j.ID, serverBody(1))
	if code != 200 || strings.Contains(string(b), "s3cret-pw") {
		t.Fatalf("PUT leaked: %d %s", code, b)
	}
}

func hostPort(t *testing.T, addr string) (string, int) {
	t.Helper()
	h, p, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatal(err)
	}
	n, _ := strconv.Atoi(p)
	return h, n
}

// Fails if two failure modes map to the same stage or the success path stops reporting ok.
func TestConnectionTestStages(t *testing.T) {
	ctx := context.Background()
	plain := nntptest.NewServer(t, nntptest.Options{})
	host, port := hostPort(t, plain.Addr())

	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	_, closedPort := hostPort(t, ln.Addr().String())
	_ = ln.Close()

	tlsSrv := nntptest.NewServer(t, nntptest.Options{TLS: true})
	_, tlsPort := hostPort(t, tlsSrv.Addr())
	authSrv := nntptest.NewServer(t, nntptest.Options{Username: "u", Password: "p"})
	_, authPort := hostPort(t, authSrv.Addr())

	cases := []struct {
		name  string
		s     Server
		stage string
		ok    bool
		msg   string
	}{
		{"dns", Server{Host: "no-such-host.invalid", Port: 119}, StageDNS, false, "Could not find the server name no-such-host.invalid"},
		{"tcp", Server{Host: host, Port: closedPort}, StageTCP, false, "refused the connection"},
		{"tls", Server{Host: host, Port: tlsPort, TLS: true}, StageTLS, false, "TLS certificate is not valid for " + host},
		{"auth", Server{Host: host, Port: authPort, Username: "u", Password: "wrong"}, StageAuth, false, "rejected the username or password"},
		{"ok", Server{Host: host, Port: port}, StageOK, true, "Connected to"},
		{"auth ok", Server{Host: host, Port: authPort, Username: "u", Password: "p"}, StageOK, true, "signed in"},
	}
	seen := map[string]bool{}
	for _, c := range cases {
		r := Test(ctx, c.s)
		if r.Stage != c.stage || r.OK != c.ok || !strings.Contains(r.Message, c.msg) {
			t.Errorf("%s: got %+v", c.name, r)
		}
		if !c.ok {
			if seen[r.Message] {
				t.Errorf("%s: message not distinct: %q", c.name, r.Message)
			}
			seen[r.Message] = true
		}
	}
}

// Fails if the test endpoint ignores the stored password for a body that carries an id.
func TestConnectionTestEndpointUsesStoredPassword(t *testing.T) {
	e := newEnv(t)
	srv := nntptest.NewServer(t, nntptest.Options{Username: "u", Password: "right"})
	host, port := hostPort(t, srv.Addr())
	j := e.create(t, map[string]any{"host": host, "port": port, "max_conns": 1, "username": "u", "password": "right"})
	body := map[string]any{"id": j.ID, "host": host, "port": port, "username": "u", "password": ""}
	code, b := e.do(t, "POST", "/api/v1/servers/test", body)
	var r TestResult
	_ = json.Unmarshal(b, &r)
	if code != 200 || !r.OK {
		t.Fatalf("body test: %d %s", code, b)
	}
	code, b = e.do(t, "POST", "/api/v1/servers/"+j.ID+"/test", nil)
	_ = json.Unmarshal(b, &r)
	if code != 200 || !r.OK {
		t.Fatalf("stored test: %d %s", code, b)
	}
}

// Fails if Record stops counting by outcome or the stats endpoint stops exposing the counters.
func TestServerStats(t *testing.T) {
	e := newEnv(t)
	j := e.create(t, serverBody(1))
	e.m.Record(j.ID, 1000, dl.OK)
	e.m.Record(j.ID, 500, dl.OK)
	e.m.Record(j.ID, 0, dl.Missing)
	e.m.Record(j.ID, 0, dl.Failed)
	e.m.Record("unknown", 5, dl.OK) // ignored, must not panic
	code, b := e.do(t, "GET", "/api/v1/servers/"+j.ID+"/stats", nil)
	if code != 200 {
		t.Fatal(code, string(b))
	}
	var st Stats
	_ = json.Unmarshal(b, &st)
	if st.Bytes != 1500 || st.ArticlesOK != 2 || st.ArticlesMiss != 1 || st.ArticlesFailed != 1 || st.QuotaUsed != 1500 || st.QuotaBytes != 1<<30 {
		t.Fatalf("stats %+v", st)
	}
	if code, _ = e.do(t, "GET", "/api/v1/servers/nope/stats", nil); code != 404 {
		t.Fatal(code)
	}
	// Throughput is the byte rate over the sampling window.
	e.clk.set(e.clk.Now().Add(10 * time.Second))
	e.m.Record(j.ID, 10_000, dl.OK)
	if st, _ = e.m.Stats(j.ID); st.Throughput != 1150 {
		t.Fatalf("throughput = %v", st.Throughput)
	}
}

// Fails if flushing happens per Record call or the counters are not reloaded on Start.
func TestStatsFlushIsBatched(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db.sqlite")
	st := openStore(t, path)
	clk := &clock{t: time.Date(2026, 3, 10, 12, 0, 0, 0, time.Local)}
	m := newManager(st, clk)
	j, err := m.repo.Create(context.Background(), Server{Host: "h", Port: 119, MaxConns: 2, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- m.Start(ctx) }()
	for len(m.Eligible()) == 0 {
		time.Sleep(time.Millisecond)
	}
	for range 100_000 {
		m.Record(j.ID, 10, dl.OK)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if n := m.flushes.Load(); n < 1 || n > 3 {
		t.Fatalf("flushes = %d, want a handful", n)
	}

	m2 := newManager(st, clk)
	ctx2, cancel2 := context.WithCancel(context.Background())
	done2 := make(chan error)
	go func() { done2 <- m2.Start(ctx2) }()
	defer func() {
		cancel2()
		if err := <-done2; err != nil {
			t.Error(err)
		}
	}()
	for len(m2.Eligible()) == 0 {
		time.Sleep(time.Millisecond)
	}
	s, _ := m2.Stats(j.ID)
	if s.ArticlesOK != 100_000 || s.Bytes != 1_000_000 {
		t.Fatalf("after restart %+v", s)
	}
}

func startManager(t *testing.T, st *store.Store, clk *clock) (*Manager, func()) {
	t.Helper()
	m := newManager(st, clk)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- m.Start(ctx) }()
	for len(m.Eligible()) == 0 {
		time.Sleep(time.Millisecond)
	}
	return m, func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
}

// Fails if usage is not flushed on shutdown or not reloaded for the same period.
func TestUsageSurvivesRestart(t *testing.T) {
	st := openStore(t, filepath.Join(t.TempDir(), "db.sqlite"))
	clk := &clock{t: time.Date(2026, 3, 10, 12, 0, 0, 0, time.Local)}
	j, err := NewRepo(st).Create(context.Background(), Server{Host: "h", Port: 119, MaxConns: 2, Enabled: true,
		QuotaBytes: 1000, QuotaPeriod: PeriodDaily})
	if err != nil {
		t.Fatal(err)
	}
	m, stop := startManager(t, st, clk)
	m.Record(j.ID, 400, dl.OK)
	stop()
	m2, stop2 := startManager(t, st, clk)
	defer stop2()
	if s, _ := m2.Stats(j.ID); s.QuotaUsed != 400 {
		t.Fatalf("usage after restart = %d", s.QuotaUsed)
	}
	m2.Record(j.ID, 700, dl.OK)
	if len(m2.Eligible()) != 0 {
		t.Fatal("server over quota after restart should be ineligible")
	}
}

// Fails if Eligible ignores quota, the fallback is dropped with it, or order is not priority then role.
func TestQuotaExhaustion(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	primary, _ := e.m.repo.Create(ctx, Server{Name: "p", Host: "p", Port: 119, MaxConns: 2, Enabled: true, Priority: 0,
		QuotaBytes: 1000, QuotaPeriod: PeriodMonthly, QuotaResetDay: 1})
	fb, _ := e.m.repo.Create(ctx, Server{Name: "f", Host: "f", Port: 119, MaxConns: 2, Enabled: true, Priority: 0, Role: RoleFallback})
	_, _ = e.m.repo.Create(ctx, Server{Name: "o", Host: "o", Port: 119, MaxConns: 2, Enabled: false})
	hi, _ := e.m.repo.Create(ctx, Server{Name: "h", Host: "h", Port: 119, MaxConns: 2, Enabled: true, Priority: 5})
	if err := e.m.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	ids := func() []string {
		var out []string
		for _, s := range e.m.Eligible() {
			out = append(out, s.ID)
		}
		return out
	}
	if got := ids(); fmt.Sprint(got) != fmt.Sprint([]string{primary.ID, fb.ID, hi.ID}) {
		t.Fatalf("order = %v", got)
	}
	e.m.Record(primary.ID, 999, dl.OK)
	if len(ids()) != 3 {
		t.Fatal("under quota must stay eligible")
	}
	e.m.Record(primary.ID, 1, dl.OK)
	if got := ids(); fmt.Sprint(got) != fmt.Sprint([]string{fb.ID, hi.ID}) {
		t.Fatalf("after exhaustion = %v", got)
	}
	if !e.m.Eligible()[0].Fallback {
		t.Fatal("fallback should remain eligible")
	}
}

// Fails if period boundaries are computed wrongly or usage is not cleared when a period rolls over.
func TestQuotaResetSchedule(t *testing.T) {
	loc := time.Local
	at := func(y int, mo time.Month, d, h int) time.Time { return time.Date(y, mo, d, h, 0, 0, 0, loc) }
	cases := []struct {
		name        string
		srv         Server
		start       time.Time
		before      time.Time
		after       time.Time
		wantNext    time.Time
		wantNextNew time.Time
	}{
		{"monthly", Server{QuotaPeriod: PeriodMonthly, QuotaResetDay: 15}, at(2026, 1, 20, 9), at(2026, 2, 14, 23), at(2026, 2, 15, 0),
			at(2026, 2, 15, 0), at(2026, 3, 15, 0)},
		{"weekly", Server{QuotaPeriod: PeriodWeekly, QuotaResetDay: 1}, at(2026, 3, 10, 9), at(2026, 3, 15, 23), at(2026, 3, 16, 0), // Mon 16th
			at(2026, 3, 16, 0), at(2026, 3, 23, 0)},
		{"daily", Server{QuotaPeriod: PeriodDaily}, at(2026, 3, 10, 9), at(2026, 3, 10, 23), at(2026, 3, 11, 0),
			at(2026, 3, 11, 0), at(2026, 3, 12, 0)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			st := openStore(t, filepath.Join(t.TempDir(), "db.sqlite"))
			clk := &clock{t: c.start}
			s := c.srv
			s.Host, s.Port, s.MaxConns, s.Enabled, s.QuotaBytes = "h", 119, 1, true, 100
			j, err := NewRepo(st).Create(context.Background(), s)
			if err != nil {
				t.Fatal(err)
			}
			m, stop := startManager(t, st, clk)
			defer stop()
			m.Record(j.ID, 100, dl.OK)
			clk.set(c.before)
			s1, _ := m.Stats(j.ID)
			if s1.QuotaUsed != 100 || len(m.Eligible()) != 0 || !s1.NextReset.Equal(c.wantNext) {
				t.Fatalf("before boundary: %+v eligible=%d", s1, len(m.Eligible()))
			}
			clk.set(c.after)
			s2, _ := m.Stats(j.ID)
			if s2.QuotaUsed != 0 || len(m.Eligible()) != 1 || !s2.NextReset.Equal(c.wantNextNew) {
				t.Fatalf("after boundary: %+v want next %v", s2, c.wantNextNew)
			}
			if s2.Bytes != 100 {
				t.Fatalf("lifetime bytes must not reset: %d", s2.Bytes)
			}
		})
	}
}

// Fails if servers sharing an account may together exceed the account's connection allowance.
func TestAccountSharesConnections(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	for _, n := range []string{"a", "b"} {
		if _, err := e.m.repo.Create(ctx, Server{Name: n, Host: n, Port: 119, MaxConns: 4, Enabled: true, Account: "x", AccountMaxConns: 4}); err != nil {
			t.Fatal(err)
		}
	}
	_ = e.m.Reload(ctx)
	total := 0
	for _, s := range e.m.Eligible() {
		total += s.Slots
	}
	if total > 4 {
		t.Fatalf("slots = %d, want ≤ 4", total)
	}
}

type closeCounter struct{ n *int }

func (c closeCounter) Close() error { *c.n++; return nil }

// Fails if Reload rebuilds untouched fetchers or leaks the fetcher of a removed or changed server.
func TestReloadRebuildsOnlyChanged(t *testing.T) {
	st := openStore(t, filepath.Join(t.TempDir(), "db.sqlite"))
	built, closed := 0, 0
	m := NewManager(NewRepo(st), ManagerOptions{
		NewFetcher: func(Server) (dl.Fetcher, int, io.Closer) { built++; return fakeFetcher{}, 1, closeCounter{&closed} },
	})
	ctx := context.Background()
	a, _ := m.repo.Create(ctx, Server{Host: "a", Port: 1, MaxConns: 1, Enabled: true})
	b, _ := m.repo.Create(ctx, Server{Host: "b", Port: 1, MaxConns: 1, Enabled: true})
	_ = m.Reload(ctx)
	_ = m.Reload(ctx)
	if built != 2 {
		t.Fatalf("built = %d", built)
	}
	a.Priority = 3 // not a connection setting
	_, _ = m.repo.Update(ctx, a)
	_ = m.Reload(ctx)
	if built != 2 || closed != 0 {
		t.Fatalf("priority change rebuilt: built=%d closed=%d", built, closed)
	}
	b.MaxConns = 9
	_, _ = m.repo.Update(ctx, b)
	_ = m.Reload(ctx)
	if built != 3 || closed != 1 {
		t.Fatalf("conn change: built=%d closed=%d", built, closed)
	}
	mustNil(t, m.repo.Delete(ctx, a.ID))
	_ = m.Reload(ctx)
	if closed != 2 || len(m.Eligible()) != 1 {
		t.Fatalf("delete: closed=%d", closed)
	}
}

func asVE(err error) (*ValidationError, bool) {
	var ve *ValidationError
	ok := errors.As(err, &ve)
	return ve, ok
}

func mustNil(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// A server the engine has marked down reports it, with the reason and the
// time of the next retry, through the stats endpoint; an up server has no
// down object.
func TestServerDownStateInAPI(t *testing.T) {
	e := newEnv(t)
	j := e.create(t, serverBody(1))
	var h Health
	e.m.SetHealthSource(func(id string) (Health, bool) { return h, id == j.ID })
	get := func() (Stats, bool) {
		code, b := e.do(t, "GET", "/api/v1/servers/"+j.ID+"/stats", nil)
		if code != 200 {
			t.Fatal(code, string(b))
		}
		var st Stats
		_ = json.Unmarshal(b, &st)
		return st, bytes.Contains(b, []byte(`"down"`))
	}
	if st, has := get(); st.Down != nil || has {
		t.Fatalf("up server reports down: %+v", st.Down)
	}
	since := e.clk.Now()
	h = Health{Down: true, Failures: 4, Since: since, NextRetry: since.Add(8 * time.Second), LastError: "dial tcp: connection refused"}
	st, has := get()
	if !has || st.Down == nil || st.Down.ConsecutiveFailures != 4 || st.Down.LastError != "dial tcp: connection refused" ||
		!st.Down.Since.Equal(since) || !st.Down.NextRetry.Equal(since.Add(8*time.Second)) {
		t.Fatalf("down state %+v", st.Down)
	}
	// Failing but not yet down is not reported as down.
	h = Health{Failures: 2}
	if st, has := get(); st.Down != nil || has {
		t.Fatalf("not-yet-down reported down: %+v", st.Down)
	}
}

// TestStatsFlushCommitsLazily: saving the counters does not wait for the log
// to reach the disk; the next ordinary commit makes it durable. Fails if flush
// uses a full-sync commit, which on a busy ZFS pool queues behind the data
// fsyncs of a running download.
func TestStatsFlushCommitsLazily(t *testing.T) {
	st := openStore(t, filepath.Join(t.TempDir(), "db.sqlite"))
	m := newManager(st, &clock{t: time.Date(2026, 3, 10, 12, 0, 0, 0, time.Local)})
	j, err := m.repo.Create(context.Background(), Server{Host: "h", Port: 119, MaxConns: 2, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}
	m.Record(j.ID, 10, dl.OK)
	total0, lazy0 := st.Commits()
	if err := m.flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	total, lazy := st.Commits()
	if total-total0 != 1 || lazy-lazy0 != 1 {
		t.Fatalf("flush made %d commits, %d of them lazy; want one, lazy", total-total0, lazy-lazy0)
	}
}
