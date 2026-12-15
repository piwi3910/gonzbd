package servers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

func endpointIDs(eps []endpointJSON) []string {
	var ids []string
	for _, e := range eps {
		ids = append(ids, e.ID)
	}
	return ids
}

// TestServerEndpoints: GONZBD-247. A server has an ordered list of endpoints
// (host, port, TLS, label); the first is the primary and the server's own
// host, port and TLS mirror it. Test connection checks every endpoint and
// reports latency, TLS and sign-in for each.
// Fails if: the list is not stored in order, the primary is not mirrored, a
// write without endpoints loses them, an invalid list is accepted, or the test
// reports fewer results than endpoints or hides which one failed.
func TestServerEndpoints(t *testing.T) {
	e := newEnv(t)
	good := nntptest.NewServer(t, nntptest.Options{Username: "u", Password: "p"})
	gh, gp := hostPort(t, good.Addr())
	tlsSrv := nntptest.NewServer(t, nntptest.Options{TLS: true, Username: "u", Password: "p"})
	th, tp := hostPort(t, tlsSrv.Addr())
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	_, deadPort := hostPort(t, ln.Addr().String())
	_ = ln.Close()

	body := serverBody(1)
	delete(body, "account")
	delete(body, "account_max_conns")
	body["host"], body["port"], body["tls"] = "ignored.example", 1, false
	body["username"], body["password"] = "u", "p"
	body["endpoints"] = []map[string]any{
		{"host": gh, "port": gp, "tls": false, "label": "US"},
		{"host": th, "port": tp, "tls": true, "label": "EU"},
		{"host": gh, "port": deadPort, "tls": false, "label": "Alt"},
	}
	created := e.create(t, body)
	if len(created.Endpoints) != 3 || created.Host != gh || created.Port != gp || created.TLS {
		t.Fatalf("created %+v: want three endpoints and the primary's address mirrored", created)
	}
	for i, want := range []string{"US", "EU", "Alt"} {
		if created.Endpoints[i].Label != want || created.Endpoints[i].ID == "" {
			t.Fatalf("endpoint %d = %+v, want label %q and an id", i, created.Endpoints[i], want)
		}
	}
	if created.EndpointMode != "failover" || created.EndpointTuning == nil || !*created.EndpointTuning || *created.EndpointDistinctSpools {
		t.Fatalf("defaults: mode %q, tuning %v, spools %v", created.EndpointMode, created.EndpointTuning, created.EndpointDistinctSpools)
	}

	// Reading it back gives the same list in the same order.
	code, b := e.do(t, "GET", "/api/v1/servers/"+created.ID, nil)
	var got serverJSON
	_ = json.Unmarshal(b, &got)
	if code != http.StatusOK || !slices.Equal(endpointIDs(got.Endpoints), endpointIDs(created.Endpoints)) {
		t.Fatalf("get: %d %+v", code, got.Endpoints)
	}

	// A write without endpoints keeps them, ids and order included.
	put := serverBody(1)
	delete(put, "account")
	delete(put, "account_max_conns")
	put["host"], put["port"], put["tls"] = gh, gp, false
	put["password"] = maskedPassword
	code, b = e.do(t, "PUT", "/api/v1/servers/"+created.ID, put)
	var kept serverJSON
	_ = json.Unmarshal(b, &kept)
	if code != http.StatusOK || !slices.Equal(endpointIDs(kept.Endpoints), endpointIDs(created.Endpoints)) {
		t.Fatalf("a write without endpoints lost them: %d %s", code, b)
	}

	// A new order, and a changed label, keep the endpoints' ids.
	put["endpoints"] = []map[string]any{
		{"id": created.Endpoints[1].ID, "host": th, "port": tp, "tls": true, "label": "EU west"},
		{"host": gh, "port": gp, "tls": false, "label": "US"}, // no id: matched by address
	}
	code, b = e.do(t, "PUT", "/api/v1/servers/"+created.ID, put)
	var re serverJSON
	_ = json.Unmarshal(b, &re)
	if code != http.StatusOK || len(re.Endpoints) != 2 || re.Endpoints[0].ID != created.Endpoints[1].ID || re.Endpoints[1].ID != created.Endpoints[0].ID {
		t.Fatalf("reorder: %d %s", code, b)
	}
	if re.Host != th || re.Port != tp || !re.TLS {
		t.Fatalf("the server's address %s:%d tls=%v does not follow the new primary", re.Host, re.Port, re.TLS)
	}

	// Invalid lists are refused with the field named.
	for name, eps := range map[string][]map[string]any{
		"empty host": {{"host": "", "port": 119}},
		"bad port":   {{"host": "a.example", "port": 70000}},
		"duplicate":  {{"host": "a.example", "port": 119}, {"host": "A.example", "port": 119}},
		"label":      {{"host": "a.example", "port": 119, "label": strings.Repeat("x", 33)}},
	} {
		p := serverBody(2)
		p["endpoints"] = eps
		code, b := e.do(t, "POST", "/api/v1/servers", p)
		if code != http.StatusBadRequest || !strings.Contains(string(b), "endpoints[") {
			t.Errorf("%s: %d %s, want 400 naming the endpoint", name, code, b)
		}
	}
	many := make([]map[string]any, 9)
	for i := range many {
		many[i] = map[string]any{"host": "h" + string(rune('a'+i)) + ".example", "port": 119}
	}
	p := serverBody(3)
	p["endpoints"] = many
	if code, _ := e.do(t, "POST", "/api/v1/servers", p); code != http.StatusBadRequest {
		t.Errorf("nine endpoints: %d, want 400", code)
	}

	// Test connection: one result per endpoint, each with its own outcome.
	test := map[string]any{"id": created.ID, "name": "t", "host": gh, "port": gp, "max_conns": 2, "username": "u", "password": "",
		"endpoints": []map[string]any{
			{"host": gh, "port": gp, "tls": false, "label": "US"},
			{"host": th, "port": tp, "tls": true, "label": "EU"},
			{"host": gh, "port": deadPort, "tls": false, "label": "Alt"},
		}}
	code, b = e.do(t, "POST", "/api/v1/servers/test", test)
	var res TestResult
	if err := json.Unmarshal(b, &res); err != nil || code != http.StatusOK {
		t.Fatalf("test: %d %s", code, b)
	}
	if len(res.Endpoints) != 3 || !res.OK || res.Stage != StageOK {
		t.Fatalf("test result %+v: want three endpoints and the primary's result at the top", res)
	}
	us, eu, alt := res.Endpoints[0], res.Endpoints[1], res.Endpoints[2]
	if !us.OK || us.Label != "US" || us.Port != gp || us.LatencyMs < 0 || !strings.Contains(us.Message, "signed in") {
		t.Errorf("US = %+v, want ok and signed in", us)
	}
	if eu.OK || eu.Stage != StageTLS || eu.Label != "EU" {
		t.Errorf("EU = %+v, want the TLS stage to fail (self-signed certificate)", eu)
	}
	if alt.OK || alt.Stage != StageTCP || alt.Label != "Alt" {
		t.Errorf("Alt = %+v, want the TCP stage to fail", alt)
	}

	// A stored server tests all its endpoints too, with the stored password.
	code, b = e.do(t, "POST", "/api/v1/servers/"+created.ID+"/test", nil)
	_ = json.Unmarshal(b, &res)
	if code != http.StatusOK || len(res.Endpoints) != 2 {
		t.Fatalf("stored test: %d %s", code, b)
	}
}

// newEndpointEnv is a manager that builds real endpoint sets over the test
// servers, so Stats sees live endpoint figures.
func newEndpointEnv(t *testing.T) (*Manager, *clock) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "db.sqlite")
	clk := &clock{t: time.Date(2026, 3, 10, 12, 0, 0, 0, time.Local)}
	m := NewManager(NewRepo(openStore(t, path)), ManagerOptions{
		NewFetcher: func(s Server) (dl.Fetcher, int, io.Closer) {
			if len(s.Endpoints) < 2 {
				p := nntp.NewPool(nntp.Config{Host: s.Host, Port: s.Port, DialTimeout: 2 * time.Second, IOTimeout: 2 * time.Second}, nntp.PoolOptions{MaxConns: s.MaxConns})
				return p, s.MaxConns, p
			}
			var eps []nntp.Endpoint
			for _, x := range s.Endpoints {
				eps = append(eps, nntp.Endpoint{ID: x.ID, Label: x.Label, Host: x.Host, Port: x.Port, TLS: x.TLS})
			}
			set := nntp.NewEndpointSet(nntp.EndpointOptions{
				Base:      nntp.Config{DialTimeout: 2 * time.Second, IOTimeout: 2 * time.Second},
				Endpoints: eps, MaxConns: s.MaxConns, PipelineDepth: 1, Mode: s.Mode(), DistinctSpools: s.DistinctSpools(),
			})
			return set, s.MaxConns, set
		},
		FlushInterval: time.Hour,
		Now:           clk.Now,
	})
	return m, clk
}

// TestEndpointStats: GONZBD-247. The stats and the per-job replies of a server
// with endpoints say which endpoint served what: bytes and article counts per
// endpoint, which one is in use, and each reply with the endpoint that gave it.
// The counters survive a restart.
// Fails if: the per-endpoint counters do not add up to what the endpoints
// served, a reply loses its endpoint, a single-address server grows an
// endpoints block, or the counters are lost over a restart.
func TestEndpointStats(t *testing.T) {
	rel := nntptest.GenerateRelease(31, nntptest.ReleaseSpec{Name: "r", ArticleSize: 4000, Files: []nntptest.FileSpec{{Name: "a.bin", Size: 40_000}}})
	var ids []string
	for id := range rel.Articles {
		ids = append(ids, id)
	}
	missing := ids[0]
	a := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: map[string]bool{missing: true}})
	b := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	ah, ap := hostPort(t, a.Addr())
	bh, bp := hostPort(t, b.Addr())
	m, _ := newEndpointEnv(t)
	ctx := context.Background()
	srv, err := m.repo.Create(ctx, Server{Name: "multi", Host: ah, Port: ap, MaxConns: 2, Enabled: true, EndpointMode: EndpointFailover,
		Endpoints: []Endpoint{{Host: ah, Port: ap, Label: "US"}, {Host: bh, Port: bp, Label: "EU"}}})
	if err != nil {
		t.Fatal(err)
	}
	single, err := m.repo.Create(ctx, Server{Name: "single", Host: bh, Port: bp, MaxConns: 2, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	fetch := func(f dl.Fetcher, id string) error {
		_, err := f.Body(ctx, id, nil)
		return err
	}
	var multi dl.Server
	for _, s := range m.Eligible() {
		if s.ID == srv.ID {
			multi = s
		}
	}
	for _, id := range ids[1:6] {
		if err := fetch(multi.Fetcher, id); err != nil {
			t.Fatal(err)
		}
	}
	err = fetch(multi.Fetcher, missing)
	if !errors.Is(err, nntp.ErrArticleNotFound) || nntp.EndpointOf(err) == "" {
		t.Fatalf("missing article error %v (endpoint %q), want a not-found error that names the endpoint", err, nntp.EndpointOf(err))
	}
	m.Reply(srv.ID, "job1", err)

	st, ok := m.Stats(srv.ID)
	if !ok || len(st.Endpoints) != 2 || st.EndpointMode != EndpointFailover {
		t.Fatalf("stats = %+v, want two endpoints in failover mode", st)
	}
	us, eu := st.Endpoints[0], st.Endpoints[1]
	if us.Label != "US" || !us.Using || !us.Healthy || eu.Using {
		t.Fatalf("US = %+v, EU = %+v: want US in use and healthy, EU waiting", us, eu)
	}
	if us.ArticlesOK != 5 || us.ArticlesMissing != 1 || us.Bytes == 0 || eu.ArticlesOK != 0 || eu.Bytes != 0 {
		t.Fatalf("US served %d ok, %d missing, %d bytes; EU served %d ok, %d bytes: want all on US", us.ArticlesOK, us.ArticlesMissing, us.Bytes, eu.ArticlesOK, eu.Bytes)
	}
	if len(us.Replies) != 1 || us.Replies[0].Endpoint != us.ID || us.Replies[0].Kind != "not_found" || len(eu.Replies) != 0 {
		t.Fatalf("replies US %+v EU %+v: the reply must carry the endpoint that gave it", us.Replies, eu.Replies)
	}
	if got := m.JobReplies("job1")[srv.ID]; len(got) != 1 || got[0].Endpoint != us.ID {
		t.Fatalf("job replies %+v lack the endpoint", got)
	}
	snaps := m.Snapshots()
	var found bool
	for _, sn := range snaps {
		if sn.ID == srv.ID {
			found = len(sn.Endpoints) == 2 && sn.Endpoints[0].OK == 5
		}
		if sn.ID == single.ID && len(sn.Endpoints) != 0 {
			t.Fatalf("a server with one address has endpoint telemetry: %+v", sn.Endpoints)
		}
	}
	if !found {
		t.Fatalf("snapshots lack the endpoint figures: %+v", snaps)
	}
	if ss, _ := m.Stats(single.ID); len(ss.Endpoints) != 0 || ss.EndpointMode != "" {
		t.Fatalf("a server with one address reports endpoints: %+v", ss)
	}

	// Counters persist.
	if err := m.flush(ctx); err != nil {
		t.Fatal(err)
	}
	m2 := NewManager(m.repo, ManagerOptions{NewFetcher: m.o.NewFetcher, FlushInterval: time.Hour, Now: m.o.Now})
	if err := m2.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	st2, _ := m2.Stats(srv.ID)
	if len(st2.Endpoints) != 2 || st2.Endpoints[0].ArticlesOK != 5 || st2.Endpoints[0].Bytes != us.Bytes {
		t.Fatalf("after a restart %+v, want the counters restored", st2.Endpoints)
	}
}

// TestEndpointReorderApplies: a reordering stored through the manager (the
// tuner's, or an undo) is the order the live fetcher uses and the one a reload
// reads back, and turning the switch off is stored.
func TestEndpointReorderApplies(t *testing.T) {
	a := nntptest.NewServer(t, nntptest.Options{})
	b := nntptest.NewServer(t, nntptest.Options{})
	ah, ap := hostPort(t, a.Addr())
	bh, bp := hostPort(t, b.Addr())
	m, _ := newEndpointEnv(t)
	ctx := context.Background()
	srv, err := m.repo.Create(ctx, Server{Name: "multi", Host: ah, Port: ap, MaxConns: 2, Enabled: true,
		Endpoints: []Endpoint{{Host: ah, Port: ap, Label: "US"}, {Host: bh, Port: bp, Label: "EU"}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	src := m.EndpointSource()
	if sv := src.EndpointServers(); len(sv) != 1 || sv[0].Locked || sv[0].Order[0].Label != "US" {
		t.Fatalf("endpoint servers = %+v", sv)
	}
	order := []string{srv.Endpoints[1].ID, srv.Endpoints[0].ID}
	if err := src.ReorderEndpoints(ctx, srv.ID, order); err != nil {
		t.Fatal(err)
	}
	if st, _ := m.Stats(srv.ID); st.Endpoints[0].Label != "EU" || !st.Endpoints[0].Using {
		t.Fatalf("live order after reorder: %+v", st.Endpoints)
	}
	got, err := m.repo.Get(ctx, srv.ID)
	if err != nil || got.Endpoints[0].Label != "EU" || got.Host != bh || got.Port != bp {
		t.Fatalf("stored order %+v host %s: want EU first and the server's address following", got.Endpoints, got.Host)
	}
	if err := src.ReorderEndpoints(ctx, srv.ID, []string{order[0]}); err == nil {
		t.Fatal("an order that leaves an endpoint out was accepted")
	}
	// A reload keeps the live order (same endpoints, so the fetcher stays).
	if err := m.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	if st, _ := m.Stats(srv.ID); st.Endpoints[0].Label != "EU" {
		t.Fatalf("a reload lost the order: %+v", st.Endpoints)
	}
	if err := src.LockEndpoints(ctx, srv.ID); err != nil {
		t.Fatal(err)
	}
	if sv := src.EndpointServers(); !sv[0].Locked {
		t.Fatal("the lock was not applied")
	}
	got, _ = m.repo.Get(ctx, srv.ID)
	if got.TuneEndpoints() {
		t.Fatal("the lock was not stored")
	}
	// The tuning API reports the state.
	mux := http.NewServeMux()
	m.Routes(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/servers/"+srv.ID+"/endpoints/tuning", nil))
	var tj endpointTuningJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &tj); err != nil || rec.Code != http.StatusOK || tj.Enabled || !slices.Equal(tj.Order, order) || tj.Decisions == nil {
		t.Fatalf("tuning state: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v1/servers/"+srv.ID+"/endpoints/tuning/undo", nil))
	if rec.Code != http.StatusNotFound { // no endpoint tuner attached here
		t.Fatalf("undo without a tuner: %d", rec.Code)
	}
}
