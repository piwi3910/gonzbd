package servers

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/tuning"
)

type limitedFetcher struct {
	limit   atomic.Int32
	ceiling int
}

func (*limitedFetcher) Body(context.Context, string, []byte) ([]byte, error) { return nil, nil }
func (f *limitedFetcher) SetLimit(n int)                                     { f.limit.Store(int32(n)) } //nolint:gosec // small test value
func (f *limitedFetcher) Stats() nntp.PoolStats                              { return nntp.PoolStats{Ceiling: f.ceiling} }

// TestTuningRoutes fails if the tuner's limit does not reach the engine's
// slots and the pool, if the tuning API shows or accepts wrong values, or if
// an override and its decisions do not survive a restart.
func TestTuningRoutes(t *testing.T) {
	ctx := context.Background()
	st := openStore(t, filepath.Join(t.TempDir(), "db.sqlite"))
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	fetchers := map[string]*limitedFetcher{}
	build := func() (*Manager, *tuning.Tuner, *http.ServeMux) {
		m := NewManager(NewRepo(st), ManagerOptions{
			NewFetcher: func(s Server) (dl.Fetcher, int, io.Closer) {
				f := &limitedFetcher{ceiling: s.MaxConns}
				fetchers[s.ID] = f
				return f, s.MaxConns * s.PipelineDepth, nil
			},
			FlushInterval: time.Hour, Logger: log,
		})
		tu := tuning.New(m.TuningSource(), nil, tuning.NewRepo(st), tuning.Config{Logger: log})
		if err := tu.Load(ctx); err != nil {
			t.Fatal(err)
		}
		m.SetTuner(tu)
		mux := http.NewServeMux()
		m.Routes(mux)
		return m, tu, mux
	}
	do := func(h http.Handler, method, path, body string) (int, []byte) {
		req := httptest.NewRequest(method, path, nil)
		if body != "" {
			req = httptest.NewRequest(method, path, strings.NewReader(body))
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code, rec.Body.Bytes()
	}

	m, tu, h := build()
	s, err := NewRepo(st).Create(ctx, Server{Name: "a", Host: "news.example.com", Port: 563, MaxConns: 20, PipelineDepth: 2, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	// The server starts at the tuner's conservative value, not its ceiling.
	if got := fetchers[s.ID].limit.Load(); got != 4 {
		t.Fatalf("pool limit = %d, want the start value 4", got)
	}
	if el := m.Eligible(); len(el) != 1 || el[0].Slots != 8 {
		t.Fatalf("eligible = %+v, want 8 slots (4 connections x depth 2)", el)
	}

	code, b := do(h, "GET", "/api/v1/servers/"+s.ID+"/tuning", "")
	var status tuning.Status
	_ = json.Unmarshal(b, &status)
	if code != 200 || status.Tuned != 4 || status.Ceiling != 20 || status.Override != nil || len(status.Decisions) != 1 || status.Decisions[0].Reason == "" {
		t.Fatalf("GET tuning: %d %+v", code, status)
	}

	// The tuner applies a new limit: slots and pool follow.
	m.TuningSource().Apply(s.ID, 9)
	if got := fetchers[s.ID].limit.Load(); got != 9 {
		t.Fatalf("pool limit = %d, want 9", got)
	}
	if el := m.Eligible(); el[0].Slots != 18 {
		t.Fatalf("slots = %d, want 18", el[0].Slots)
	}

	for _, body := range []string{`{"override":0}`, `{"override":21}`, `not json`} {
		if code, _ := do(h, "PUT", "/api/v1/servers/"+s.ID+"/tuning", body); code != 400 {
			t.Errorf("PUT %s = %d, want 400", body, code)
		}
	}
	if code, _ := do(h, "PUT", "/api/v1/servers/nope/tuning", `{"override":3}`); code != 404 {
		t.Errorf("unknown server = %d, want 404", code)
	}
	code, b = do(h, "PUT", "/api/v1/servers/"+s.ID+"/tuning", `{"override":7}`)
	_ = json.Unmarshal(b, &status)
	if code != 200 || status.Override == nil || *status.Override != 7 || status.Tuned != 7 || status.State != "pinned" {
		t.Fatalf("PUT override: %d %+v", code, status)
	}
	if got := fetchers[s.ID].limit.Load(); got != 7 {
		t.Fatalf("pool limit = %d, want the override 7", got)
	}

	tu.Sample(time.Now()) // persists the start decision recorded when the server was built

	// Restart: a new manager and tuner on the same database.
	m2, tu2, h2 := build()
	if err := m2.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	if got := fetchers[s.ID].limit.Load(); got != 7 {
		t.Fatalf("pool limit after restart = %d, want the override 7", got)
	}
	m2.TuningSource().Apply(s.ID, 7)
	tu2.Sample(time.Now()) // the tuner learns about the server
	code, b = do(h2, "GET", "/api/v1/servers/"+s.ID+"/tuning", "")
	status = tuning.Status{}
	_ = json.Unmarshal(b, &status)
	if code != 200 || status.Override == nil || *status.Override != 7 || len(status.Decisions) < 2 || status.Decisions[0].Kind != tuning.KindOverride {
		t.Fatalf("after restart: %d %+v", code, status)
	}

	code, b = do(h2, "PUT", "/api/v1/servers/"+s.ID+"/tuning", `{"override":null}`)
	_ = json.Unmarshal(b, &status)
	if code != 200 || status.Override != nil || status.Decisions[0].Kind != tuning.KindClear {
		t.Fatalf("clear override: %d %+v", code, status)
	}

	// Without a tuner the routes answer 404 and servers use their ceiling.
	plain := NewManager(NewRepo(st), ManagerOptions{NewFetcher: func(s Server) (dl.Fetcher, int, io.Closer) {
		return &limitedFetcher{}, s.MaxConns * s.PipelineDepth, nil
	}})
	if err := plain.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	plain.Routes(mux)
	if code, _ := do(mux, "GET", "/api/v1/servers/"+s.ID+"/tuning", ""); code != 404 {
		t.Errorf("no tuner: %d, want 404", code)
	}
	if el := plain.Eligible(); el[0].Slots != 40 {
		t.Errorf("untuned slots = %d, want the ceiling 40", el[0].Slots)
	}
}
