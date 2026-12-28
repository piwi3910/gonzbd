package api

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/backup/remote/remotetest"
	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/debrid/debridtest"
	"github.com/piwi3910/gonzo/internal/httpdl"
	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/outbound"
	"github.com/piwi3910/gonzo/internal/remotedl"
	"github.com/piwi3910/gonzo/internal/servers"
	"github.com/piwi3910/gonzo/internal/torrentdl"
)

// healthServers is a server manager with two enabled servers (one the engine routes around), one
// switched off, and the Stats of the real manager.
type healthServers struct {
	fakeServers
	down map[string]bool
}

func (h *healthServers) Stats(id string) (servers.Stats, bool) {
	st := servers.Stats{ServerID: id}
	if h.down[id] {
		st.Down = &servers.DownState{LastError: "refused"}
	}
	return st, true
}

type protocolHealthJSON struct {
	Usenet *struct {
		Total, Enabled, Up int
	} `json:"usenet"`
	BitTorrent *struct {
		Mode, State, Reason string
		Indexers            int
	} `json:"bittorrent"`
	Debrid *struct {
		Total, Valid, Invalid, Untested int
	} `json:"debrid"`
	RemoteSources *struct {
		Total, Reachable, Unreachable, Untested int
	} `json:"remote_sources"`
	WebSites *struct{ Sites int } `json:"web_sites"`
}

// TestProtocolHealthSummary: one answer holds the state of every protocol in use. Fails if a protocol
// that is neither configured nor used shows up; if Usenet does not count the servers that are up, the
// torrent network does not report the kill switch, debrid accounts and remote sources are not counted
// by the last result of their test (a refused token and an unreachable source are told apart from one
// not tested yet); if the answer connects to anything by itself; or if the test of an edit that is not
// saved changes what is said about the stored source.
func TestProtocolHealthSummary(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, 0)

	get := func() protocolHealthJSON {
		var h protocolHealthJSON
		e.json(t, "GET", "/api/v1/protocols/health", "", 200, &h)
		return h
	}
	var fake *debridtest.Fake
	build := func(srv *healthServers, net *fakeTorrentNet) {
		fake = debridtest.New(t, debrid.RealDebrid)
		acc := debrid.NewAccounts(e.st)
		mgr := debrid.NewManager(debrid.Options{
			Accounts: acc,
			HTTP:     debrid.NewHTTPClient(outbound.Guard{AllowPrivate: func(context.Context) bool { return true }}, nil),
			BaseURL:  func(debrid.Service) string { return fake.BaseURL() },
		})
		net.TorrentControl = torrentdl.New(torrentdl.Options{Jobs: e.jobs, StateDir: t.TempDir()})
		e.api = New(Options{
			Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, Debrid: mgr, Torrent: net, ServerSource: srv,
			RemoteSources: remotedl.NewSources(e.st), HTTPSites: httpdl.NewSites(e.st),
			Intake: intake.New(intake.Options{Jobs: e.jobs, Categories: categories.NewRepo(e.st), DebridAccounts: acc}),
		})
		e.mux = http.NewServeMux()
		e.api.Routes(e.mux)
	}

	// Nothing is configured and no job exists: no protocol is in use, so none is listed.
	srv := &healthServers{down: map[string]bool{}}
	net := &fakeTorrentNet{fakeTorrent: fakeTorrent{seq: map[string]bool{}}}
	build(srv, net)
	if h := get(); h.Usenet != nil || h.BitTorrent != nil || h.Debrid != nil || h.RemoteSources != nil || h.WebSites != nil {
		t.Fatalf("an empty installation lists protocols: %s", e.do("GET", "/api/v1/protocols/health", nil, "").Body)
	}

	// Usenet: three servers, one switched off, one the engine routes around: 1 of the 2 enabled is up.
	srv.snaps = []servers.Snapshot{{ID: "s1", Name: "One", Enabled: true}, {ID: "s2", Name: "Two", Enabled: true}, {ID: "s3", Name: "Three"}}
	srv.down["s2"] = true
	if u := get().Usenet; u == nil || u.Total != 3 || u.Enabled != 2 || u.Up != 1 {
		t.Fatalf("usenet = %+v, want 3 servers, 2 enabled, 1 up", u)
	}

	// BitTorrent: the direct route and no indexer or job is no use of it; bound to a VPN that is down it
	// is, and the kill switch says why.
	if get().BitTorrent != nil {
		t.Fatal("BitTorrent is listed although it is not used")
	}
	net.mu.Lock()
	net.down = "interface wg0 is down"
	net.mu.Unlock()
	if b := get().BitTorrent; b == nil || b.State != "down" || b.Mode != "interface" || !strings.Contains(b.Reason, "wg0") {
		t.Fatalf("bittorrent = %+v, want the kill switch down", b)
	}

	// Debrid: three accounts: one tested good, one refused, one not tested.
	acc := func(name, token string) string {
		var out struct{ ID string }
		e.json(t, "POST", "/api/v1/settings/debrid-accounts", fmt.Sprintf(`{"name":%q,"service":"realdebrid","token":%q}`, name, token), 201, &out)
		return out.ID
	}
	good, bad := acc("Good", debridtest.Token), acc("Bad", "refused-token")
	acc("Idle", debridtest.Token)
	var tr struct{ OK bool }
	e.json(t, "POST", "/api/v1/settings/debrid-accounts/test", `{"id":"`+good+`"}`, 200, &tr)
	if !tr.OK {
		t.Fatal("the good token was refused")
	}
	e.json(t, "POST", "/api/v1/settings/debrid-accounts/test", `{"id":"`+bad+`"}`, 200, &tr)
	if tr.OK {
		t.Fatal("the bad token was accepted")
	}
	calls := len(fake.CallList())
	if d := get().Debrid; d == nil || d.Total != 3 || d.Valid != 1 || d.Invalid != 1 || d.Untested != 1 {
		t.Fatalf("debrid = %+v, want 3 accounts: 1 valid, 1 refused, 1 not tested", d)
	}
	if len(fake.CallList()) != calls {
		t.Fatalf("the summary called the debrid service: %v", fake.CallList()[calls:])
	}
	// A typed token for a stored account is not the stored token: its result is not remembered.
	e.json(t, "POST", "/api/v1/settings/debrid-accounts/test", `{"id":"`+bad+`","token":"`+debridtest.Token+`"}`, 200, &tr)
	if d := get().Debrid; d.Invalid != 1 || d.Valid != 1 {
		t.Fatalf("a typed token changed the stored account: %+v", d)
	}
	// Removing an account drops its result.
	e.json(t, "DELETE", "/api/v1/settings/debrid-accounts/"+good, "", 204, nil)
	if d := get().Debrid; d.Total != 2 || d.Valid != 0 {
		t.Fatalf("after removing the valid account: %+v", d)
	}

	// Remote sources: one that answers, one that does not, one not tested.
	base := t.TempDir()
	_ = os.MkdirAll(filepath.Join(base, "root"), 0o750)
	ftpd := remotetest.StartFTP(t, base, false, false)
	src := func(name string, port int) string {
		body := fmt.Sprintf(`{"name":%q,"kind":"ftp","config":{"host":"127.0.0.1","port":%d,"username":"gonzo","path":"/root"},"secrets":{"password":"ftp-pass"}}`, name, port)
		var out struct{ ID string }
		e.json(t, "POST", "/api/v1/remote-sources", body, 201, &out)
		return out.ID
	}
	up, down := src("Up", ftpd.Port()), src("Down", 1)
	src("Idle", ftpd.Port())
	test := func(id, name string, port int) bool {
		var r struct{ OK bool }
		body := fmt.Sprintf(`{"id":%q,"name":%q,"kind":"ftp","config":{"host":"127.0.0.1","port":%d,"username":"gonzo","path":"/root"},"secrets":{"password":"********"}}`, id, name, port)
		e.json(t, "POST", "/api/v1/remote-sources/test", body, 200, &r)
		return r.OK
	}
	if !test(up, "Up", ftpd.Port()) || test(down, "Down", 1) {
		t.Fatal("the tests of the sources gave the wrong answers")
	}
	if r := get().RemoteSources; r == nil || r.Total != 3 || r.Reachable != 1 || r.Unreachable != 1 || r.Untested != 1 {
		t.Fatalf("remote sources = %+v, want 3: 1 reachable, 1 unreachable, 1 not tested", r)
	}
	// The test of an edit that is not saved (another port) says nothing about the stored source.
	if test(up, "Up", 1) {
		t.Fatal("a closed port was reachable")
	}
	if r := get().RemoteSources; r.Reachable != 1 || r.Unreachable != 1 {
		t.Fatalf("a test of an unsaved edit changed the stored source: %+v", r)
	}
	// Removing a source drops its result.
	e.json(t, "DELETE", "/api/v1/remote-sources/"+up, "", 200, nil)
	if r := get().RemoteSources; r.Total != 2 || r.Reachable != 0 {
		t.Fatalf("after removing the reachable source: %+v", r)
	}

	// Web sites: counted once a site has its own headers.
	e.json(t, "PUT", "/api/v1/settings/http-sites", `{"host":"files.example.org","headers":{"Authorization":"Bearer x"},"cookie":""}`, 200, nil)
	if w := get().WebSites; w == nil || w.Sites != 1 {
		t.Fatalf("web sites = %+v, want 1", w)
	}

	// A protocol shows because a job uses it, with nothing configured for it: a web job, on an
	// installation that has no site.
	e2 := newEnv(t, 0)
	e2.api = New(Options{Jobs: e2.jobs, Control: e2.ctl, Settings: e2.set, HTTPSites: httpdl.NewSites(e2.st)})
	e2.mux = http.NewServeMux()
	e2.api.Routes(e2.mux)
	var h2 protocolHealthJSON
	e2.json(t, "GET", "/api/v1/protocols/health", "", 200, &h2)
	if h2.WebSites != nil {
		t.Fatalf("web sites listed without a site or a job: %+v", h2.WebSites)
	}
	e2.api.inUse = kindsInUse{} // the kinds in use are remembered for a minute
	if _, err := e2.jobs.Create(ctx, job.NewJob{Name: "x", Kind: job.KindHTTP, Source: "https://example.test/x", HTTP: &job.HTTPSource{URL: "https://example.test/x"}}); err != nil {
		t.Fatal(err)
	}
	e2.json(t, "GET", "/api/v1/protocols/health", "", 200, &h2)
	if h2.WebSites == nil || h2.WebSites.Sites != 0 {
		t.Fatalf("a web job did not list Web sites: %+v", h2.WebSites)
	}
}
