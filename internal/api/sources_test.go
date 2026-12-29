package api

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/backup/remote"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/debrid/debridtest"
	"github.com/piwi3910/gonzo/internal/httpdl"
	"github.com/piwi3910/gonzo/internal/outbound"
	"github.com/piwi3910/gonzo/internal/remotedl"
	"github.com/piwi3910/gonzo/internal/servers"
	"github.com/piwi3910/gonzo/internal/torrentdl"
)

// srcServers is a server manager whose snapshots and per-server stats the test sets.
type srcServers struct {
	fakeServers
	stats map[string]servers.Stats
}

// Patch is the manager's switch and rename, on the snapshots the test holds.
func (s *srcServers) Patch(_ context.Context, id string, enabled *bool, name *string) (servers.Server, error) {
	for i := range s.snaps {
		if s.snaps[i].ID != id {
			continue
		}
		if enabled != nil {
			s.snaps[i].Enabled = *enabled
		}
		if name != nil {
			s.snaps[i].Name = *name
		}
		return servers.Server{ID: id}, nil
	}
	return servers.Server{}, servers.ErrNotFound
}

func (s *srcServers) Stats(id string) (servers.Stats, bool) {
	st, ok := s.stats[id]
	return st, ok
}

// sourcesFixture is an installation with one of every kind of source: two Usenet servers (a primary
// that is busy and a disabled fallback), a debrid account, a remote source, a site and the torrent
// network.
type sourcesFixture struct {
	e       *env
	srv     *srcServers
	net     *fakeTorrentNet
	debrid  string
	remote  string
	account *debrid.Accounts
}

func newSourcesFixture(t *testing.T) *sourcesFixture {
	t.Helper()
	ctx := context.Background()
	f := &sourcesFixture{e: newEnv(t, 0)}
	f.srv = &srcServers{stats: map[string]servers.Stats{}}
	f.srv.snaps = []servers.Snapshot{
		{ID: "1", Name: "Main", Enabled: true},
		{ID: "2", Name: "Backup", Fallback: true},
	}
	f.srv.stats["1"] = servers.Stats{ServerID: "1", Throughput: 5 << 20, ActiveConns: 8, QuotaBytes: 100 << 30, QuotaUsed: 10 << 30}
	f.srv.stats["2"] = servers.Stats{ServerID: "2"}
	f.net = &fakeTorrentNet{fakeTorrent: fakeTorrent{seq: map[string]bool{}, active: []torrentdl.Active{{ID: "a", Peers: 3}, {ID: "b", Peers: 4}}}}
	f.build(t)
	f.account = debrid.NewAccounts(f.e.st)
	acc, err := f.account.Create(ctx, debrid.Account{Name: "Premium", Service: debrid.RealDebrid, Token: "tok", Slots: 3})
	if err != nil {
		t.Fatal(err)
	}
	f.debrid = acc.ID
	rs := remotedl.Source{Name: "Seedbox", Kind: remote.KindFTP, Config: remote.Config{Host: "127.0.0.1", Port: 21, Username: "u", Path: "/"}, MaxParallel: 2}
	if err := f.e.api.remoteSources.Save(ctx, &rs); err != nil {
		t.Fatal(err)
	}
	f.remote = rs.ID
	if err := f.e.api.httpSites.Put(ctx, httpdl.Site{Host: "files.example.org:8443", Headers: map[string]string{"X-Key": "v"}}); err != nil {
		t.Fatal(err)
	}
	return f
}

// build makes the API over the fixture's store, as a restart does.
func (f *sourcesFixture) build(t *testing.T) {
	t.Helper()
	fake := debridtest.New(t, debrid.RealDebrid)
	mgr := debrid.NewManager(debrid.Options{
		Accounts: debrid.NewAccounts(f.e.st),
		HTTP:     debrid.NewHTTPClient(outbound.Guard{AllowPrivate: func(context.Context) bool { return true }}, nil),
		BaseURL:  func(debrid.Service) string { return fake.BaseURL() },
	})
	f.net.TorrentControl = torrentdl.New(torrentdl.Options{Jobs: f.e.jobs, StateDir: t.TempDir()})
	f.e.api = New(Options{
		Jobs: f.e.jobs, Control: f.e.ctl, Settings: f.e.set, Store: f.e.st, Debrid: mgr, Torrent: f.net, ServerSource: f.srv,
		RemoteSources: remotedl.NewSources(f.e.st), HTTPSites: httpdl.NewSites(f.e.st), Activity: activity.New(f.e.st),
	})
	f.e.mux = http.NewServeMux()
	f.e.api.Routes(f.e.mux)
}

type sourceJSON struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Enabled     bool   `json:"enabled"`
	State       string `json:"state"`
	StateReason *struct {
		Code   string         `json:"code"`
		Params map[string]any `json:"params"`
	} `json:"state_reason"`
	Role        string `json:"role"`
	SpeedBps    int64  `json:"speed_bps"`
	Connections *int   `json:"connections"`
	Quota       *struct {
		Unit        string `json:"unit"`
		Used, Limit int64
	} `json:"quota"`
	LastError *struct {
		Code string `json:"code"`
	} `json:"last_error"`
}

type sourcesJSON struct {
	Sources []sourceJSON `json:"sources"`
	Summary struct {
		Total, Healthy, Slow, Down, Idle, Disabled int
	} `json:"summary"`
}

func (f *sourcesFixture) get(t *testing.T) sourcesJSON {
	t.Helper()
	var out sourcesJSON
	f.e.json(t, "GET", "/api/v1/sources", "", 200, &out)
	return out
}

func (s sourcesJSON) byID(t *testing.T, id string) sourceJSON {
	t.Helper()
	for _, x := range s.Sources {
		if x.ID == id {
			return x
		}
	}
	t.Fatalf("no source %q in %+v", id, s.Sources)
	return sourceJSON{}
}

// TestSourcesListsEveryKind: one item per Usenet server, debrid account, remote source, site and the
// torrent network, each with the fixed fields. Fails if a kind is missing or listed twice, if a field
// of the shape is absent (a key must be there, null when it does not apply), or if a figure is not the
// source's own (a server's speed and connections, a quota, the peers of the torrent network).
func TestSourcesListsEveryKind(t *testing.T) {
	f := newSourcesFixture(t)
	got := f.get(t)
	if len(got.Sources) != 6 || got.Summary.Total != 6 {
		t.Fatalf("sources = %+v, want 2 servers, 1 debrid account, 1 remote source, 1 site and the torrent network", got.Sources)
	}
	for id, kind := range map[string]string{
		"server:1": "nzb", "server:2": "nzb", "debrid:" + f.debrid: "debrid", "remote:" + f.remote: "remote",
		"site:files.example.org:8443": "http", "torrent:network": "torrent",
	} {
		if s := got.byID(t, id); s.Kind != kind || s.Name == "" && id != "torrent:network" {
			t.Errorf("%s = %+v, want kind %s and a name", id, s, kind)
		}
	}
	main := got.byID(t, "server:1")
	if main.SpeedBps != 5<<20 || main.Connections == nil || *main.Connections != 8 || main.Quota == nil || main.Quota.Unit != "bytes" || main.Quota.Limit != 100<<30 || main.Quota.Used != 10<<30 || !main.Enabled || main.State != SourceHealthy {
		t.Errorf("server:1 = %+v, want 5 MiB/s over 8 connections, a byte quota, enabled and healthy", main)
	}
	if q := got.byID(t, "debrid:"+f.debrid).Quota; q == nil || q.Unit != "slots" || q.Limit != 3 {
		t.Errorf("the debrid account's quota = %+v, want its 3 slots", q)
	}
	if n := got.byID(t, "torrent:network"); n.Connections == nil || *n.Connections != 7 {
		t.Errorf("torrent:network connections = %v, want the 7 peers of the torrents in the client", n.Connections)
	}
	// Every key is present on every item, null where it does not apply.
	var raw struct {
		Sources []map[string]json.RawMessage `json:"sources"`
	}
	if err := json.Unmarshal(f.e.do("GET", "/api/v1/sources", nil, "").Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	for _, it := range raw.Sources {
		for _, k := range []string{"id", "kind", "name", "enabled", "state", "state_reason", "speed_bps", "connections", "quota", "last_error"} {
			if _, ok := it[k]; !ok {
				t.Errorf("%s has no %q", it["id"], k)
			}
		}
	}
}

// TestSourceIDsStableAndUnique: an id is the type and the key the source already has, so a restart
// (a new API over the same stores) gives the same ids, no two sources share one, and a server and a
// site that carry the same key stay apart. Fails if an id depends on the order of the list, if two types
// collide, or if an id does not split back into its type and key.
func TestSourceIDsStableAndUnique(t *testing.T) {
	f := newSourcesFixture(t)
	// A site named like a server id: the type keeps them apart.
	if err := f.e.api.httpSites.Put(context.Background(), httpdl.Site{Host: "1", Headers: map[string]string{"X": "y"}}); err != nil {
		t.Fatal(err)
	}
	ids := func() []string {
		var out []string
		for _, s := range f.get(t).Sources {
			out = append(out, s.ID)
		}
		return out
	}
	before := ids()
	seen := map[string]bool{}
	for _, id := range before {
		if seen[id] {
			t.Errorf("id %s is used twice", id)
		}
		seen[id] = true
		typ, key, ok := SplitSourceID(id)
		if !ok || SourceID(typ, key) != id || !slices.Contains([]string{"server", "debrid", "remote", "site", "torrent"}, typ) {
			t.Errorf("id %q does not split into a known type and a key (%q, %q)", id, typ, key)
		}
	}
	if !seen["server:1"] || !seen["site:1"] {
		t.Fatalf("ids = %v, want server:1 and site:1 side by side", before)
	}
	f.srv.snaps[0], f.srv.snaps[1] = f.srv.snaps[1], f.srv.snaps[0] // another order, the same ids
	f.build(t)                                                      // a restart
	after := ids()
	slices.Sort(before)
	slices.Sort(after)
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("ids changed over a restart:\nbefore %v\nafter  %v", before, after)
	}
}

// TestSourceStateMapping: what each kind already knows of its health maps to one of the five states, and
// the mapping is fixed here case by case. Fails if a case changes state, if a state is outside the closed
// set, or if a state other than healthy and idle comes without a reason.
func TestSourceStateMapping(t *testing.T) {
	retry := time.Now().Add(time.Minute)
	type want struct {
		state, code string
	}
	check := func(name string, state string, reason *sourceReason, w want) {
		t.Helper()
		if !slices.Contains(SourceStates, state) {
			t.Errorf("%s: state %q is not in the closed set", name, state)
		}
		code := ""
		if reason != nil {
			code = reason.Code
		}
		if state != w.state || code != w.code {
			t.Errorf("%s = %s/%q, want %s/%q", name, state, code, w.state, w.code)
		}
	}
	for _, c := range []struct {
		name  string
		snap  servers.Snapshot
		stats servers.Stats
		have  bool
		want  want
	}{
		{"server switched off", servers.Snapshot{}, servers.Stats{}, true, want{SourceDisabled, "switched_off"}},
		{"server with no stats", servers.Snapshot{Enabled: true}, servers.Stats{}, false, want{SourceIdle, ""}},
		{"server idle", servers.Snapshot{Enabled: true}, servers.Stats{}, true, want{SourceIdle, ""}},
		{"server moving data", servers.Snapshot{Enabled: true}, servers.Stats{Throughput: 1}, true, want{SourceHealthy, ""}},
		{"server with open connections", servers.Snapshot{Enabled: true}, servers.Stats{ActiveConns: 2}, true, want{SourceHealthy, ""}},
		{"server routed around", servers.Snapshot{Enabled: true}, servers.Stats{Down: &servers.DownState{NextRetry: retry, ConsecutiveFailures: 3}}, true, want{SourceDown, "server_down"}},
		{"server erroring", servers.Snapshot{Enabled: true}, servers.Stats{Erroring: true, ErrorsHour: 40}, true, want{SourceSlow, "erroring"}},
		{"server with a slow answer", servers.Snapshot{Enabled: true}, servers.Stats{LatencyP95Ms: 5000}, true, want{SourceSlow, "high_latency"}},
		{"server down and switched off", servers.Snapshot{}, servers.Stats{Down: &servers.DownState{}}, true, want{SourceDisabled, "switched_off"}},
	} {
		state, reason, _ := serverSourceState(c.snap, c.stats, c.have)
		check(c.name, state, reason, c.want)
	}
	for _, c := range []struct {
		name  string
		st    debrid.AccountStatus
		speed int64
		want  want
	}{
		{"debrid unknown", debrid.AccountStatus{State: debrid.StateUnknown, Token: "unknown"}, 0, want{SourceIdle, ""}},
		{"debrid ok and idle", debrid.AccountStatus{State: debrid.StateOK, Token: "valid"}, 0, want{SourceIdle, ""}},
		{"debrid ok and in use", debrid.AccountStatus{State: debrid.StateOK, Token: "valid", SlotsUsed: 1}, 0, want{SourceHealthy, ""}},
		{"debrid downloading", debrid.AccountStatus{State: debrid.StateOK}, 100, want{SourceHealthy, ""}},
		{"debrid token refused", debrid.AccountStatus{State: debrid.StateRefused, Token: "refused"}, 0, want{SourceDown, "token_refused"}},
		{"debrid token refused by a call", debrid.AccountStatus{State: debrid.StateUnknown, Token: "refused"}, 0, want{SourceDown, "token_refused"}},
		{"debrid premium ended", debrid.AccountStatus{State: debrid.StateExpired}, 0, want{SourceDown, "premium_expired"}},
		{"debrid service failing", debrid.AccountStatus{State: debrid.StateDown, BackoffUntil: retry}, 0, want{SourceDown, "service_down"}},
		{"debrid rate limited", debrid.AccountStatus{State: debrid.StateRateLimited, BackoffUntil: retry}, 0, want{SourceSlow, "rate_limited"}},
		{"debrid full", debrid.AccountStatus{State: debrid.StateFull, SlotsUsed: 2, Slots: 2}, 0, want{SourceSlow, "slots_full"}},
	} {
		state, reason := debridSourceState(c.st, c.speed)
		check(c.name, state, reason, c.want)
	}

	// Remote sources, the torrent network and the sites come from the stores and the client.
	f := newSourcesFixture(t)
	src := func() sourceJSON { return f.get(t).byID(t, "remote:"+f.remote) }
	if s := src(); s.State != SourceIdle || s.StateReason != nil {
		t.Errorf("a remote source not tested yet = %s, want idle", s.State)
	}
	f.e.api.probes.record("remote:"+f.remote, true)
	if s := src(); s.State != SourceIdle {
		t.Errorf("a reachable remote source that moves nothing = %s, want idle", s.State)
	}
	f.e.api.probes.record("remote:"+f.remote, false)
	if s := src(); s.State != SourceDown || s.StateReason == nil || s.StateReason.Code != "unreachable" || s.LastError == nil {
		t.Errorf("an unreachable remote source = %+v, want down, unreachable, with its last error", s)
	}
	if s := f.get(t).byID(t, "site:files.example.org:8443"); s.State != SourceIdle {
		t.Errorf("a site that moves nothing = %s, want idle", s.State)
	}
	if s := f.get(t).byID(t, "torrent:network"); s.State != SourceHealthy || s.StateReason != nil {
		t.Errorf("the torrent network with peers = %+v, want healthy", s)
	}
	f.net.mu.Lock()
	f.net.down = "interface wg0 is down"
	f.net.mu.Unlock()
	if s := f.get(t).byID(t, "torrent:network"); s.State != SourceDown || s.StateReason == nil || s.StateReason.Code != "path_down" || s.StateReason.Params["mode"] != "interface" {
		t.Errorf("the torrent network with the kill switch held = %+v, want down, path_down", s)
	}
	f.net.active = nil
	f.net.mu.Lock()
	f.net.down = ""
	f.net.mu.Unlock()
	if s := f.get(t).byID(t, "torrent:network"); s.State != SourceIdle {
		t.Errorf("the torrent network with no peers = %s, want idle", s.State)
	}
}

var englishWord = regexp.MustCompile(`\s`)

// TestSourceReasonsAreCodesOnly: reasons and last errors are codes with parameters. Fails if a field
// other than a name holds text with a space in it (an English sentence), if the text a server sent
// reaches the answer, if a state other than healthy and idle has no reason, or if a healthy or idle one has.
func TestSourceReasonsAreCodesOnly(t *testing.T) {
	f := newSourcesFixture(t)
	const sent = "502 authentication failed for user bob at news.example.net"
	f.srv.stats["1"] = servers.Stats{ServerID: "1", Down: &servers.DownState{LastError: sent, NextRetry: time.Now().Add(time.Minute), Since: time.Now(), ConsecutiveFailures: 4}}
	f.net.mu.Lock()
	f.net.down = "interface wg0 is down"
	f.net.mu.Unlock()
	f.e.api.probes.record("remote:"+f.remote, false)
	f.e.api.probes.record("debrid:"+f.debrid, false)

	body := f.e.do("GET", "/api/v1/sources", nil, "").Body.Bytes()
	if strings.Contains(string(body), "bob") || strings.Contains(string(body), "news.example.net") {
		t.Fatalf("the text a server sent reached the answer: %s", body)
	}
	var tree any
	if err := json.Unmarshal(body, &tree); err != nil {
		t.Fatal(err)
	}
	var walk func(path string, v any)
	walk = func(path string, v any) {
		switch x := v.(type) {
		case map[string]any:
			for k, c := range x {
				if k != "name" { // what the user called a source is theirs
					walk(path+"."+k, c)
				}
			}
		case []any:
			for _, c := range x {
				walk(path, c)
			}
		case string:
			if englishWord.MatchString(x) {
				t.Errorf("%s holds text with a space: %q", path, x)
			}
		}
	}
	walk("", tree)

	got := f.get(t)
	down := got.byID(t, "server:1")
	if down.State != SourceDown || down.LastError == nil || down.LastError.Code != "auth_failed" {
		t.Fatalf("server:1 = %+v, want down with the auth_failed code", down)
	}
	for _, s := range got.Sources {
		needs := s.State != SourceHealthy && s.State != SourceIdle
		if needs != (s.StateReason != nil) {
			t.Errorf("%s is %s with state_reason %+v", s.ID, s.State, s.StateReason)
		}
		if s.StateReason != nil && !regexp.MustCompile(`^[a-z_]+$`).MatchString(s.StateReason.Code) {
			t.Errorf("%s: reason code %q is not a code", s.ID, s.StateReason.Code)
		}
	}
}

// TestSourcesListsDisabledProtocol: a source that is switched off, and the torrent network of a build
// that has no torrent client, are in the list as disabled with the reason, never left out. Fails if
// either is missing, is enabled, or has another state.
func TestSourcesListsDisabledProtocol(t *testing.T) {
	f := newSourcesFixture(t)
	got := f.get(t)
	if s := got.byID(t, "server:2"); s.State != SourceDisabled || s.Enabled || s.StateReason == nil || s.StateReason.Code != "switched_off" {
		t.Errorf("a server that is switched off = %+v, want disabled", s)
	}
	if got.Summary.Disabled != 1 {
		t.Errorf("summary = %+v, want one disabled source", got.Summary)
	}
	// No torrent client at all.
	f.e.api = New(Options{Jobs: f.e.jobs, Control: f.e.ctl, Settings: f.e.set, Store: f.e.st, ServerSource: f.srv})
	f.e.mux = http.NewServeMux()
	f.e.api.Routes(f.e.mux)
	n := f.get(t).byID(t, "torrent:network")
	if n.State != SourceDisabled || n.Enabled || n.StateReason == nil || n.StateReason.Code != "unavailable" || n.Connections != nil {
		t.Errorf("the torrent network without a client = %+v, want disabled and unavailable", n)
	}
}

// TestSourceRoleUsenetOnly: primary or fallback is said of a Usenet server and of nothing else. Fails if
// a server has no role, has a role it does not have, or if another kind carries the key.
func TestSourceRoleUsenetOnly(t *testing.T) {
	f := newSourcesFixture(t)
	var raw struct {
		Sources []map[string]any `json:"sources"`
	}
	if err := json.Unmarshal(f.e.do("GET", "/api/v1/sources", nil, "").Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	for _, s := range raw.Sources {
		role, has := s["role"]
		switch id := s["id"].(string); {
		case id == "server:1" && role != "primary", id == "server:2" && role != "fallback":
			t.Errorf("%s has role %v", id, role)
		case !strings.HasPrefix(id, "server:") && has:
			t.Errorf("%s has a role (%v); only Usenet servers have one", id, role)
		}
	}
}

// TestSourceEndpointsUnchanged: the endpoints the list is made from answer what they did, and reading
// the list changes none of them (it does not record a test, start a probe or reset a counter). Fails if
// a call of GET /sources alters the answer of one of them, or if one drops a key it had.
func TestSourceEndpointsUnchanged(t *testing.T) {
	f := newSourcesFixture(t)
	f.e.api.probes.record("remote:"+f.remote, true)
	paths := []string{
		"/api/v1/settings/debrid-accounts", "/api/v1/remote-sources", "/api/v1/settings/http-sites",
		"/api/v1/settings/torrent-network", "/api/v1/protocols/health",
	}
	snap := func() map[string]string {
		out := map[string]string{}
		for _, p := range paths {
			rec := f.e.do("GET", p, nil, "")
			if rec.Code != 200 {
				t.Fatalf("GET %s = %d: %s", p, rec.Code, rec.Body)
			}
			out[p] = rec.Body.String()
		}
		return out
	}
	before := snap()
	for range 3 {
		f.get(t)
	}
	after := snap()
	for _, p := range paths {
		if before[p] != after[p] {
			t.Errorf("GET %s changed after reading the sources:\nbefore %s\nafter  %s", p, before[p], after[p])
		}
	}
	keys := func(p string) []string {
		var m map[string]json.RawMessage
		if err := json.Unmarshal([]byte(after[p]), &m); err != nil {
			t.Fatal(err)
		}
		var ks []string
		for k := range m {
			ks = append(ks, k)
		}
		slices.Sort(ks)
		return ks
	}
	for p, want := range map[string][]string{
		"/api/v1/settings/debrid-accounts": {"accounts", "services"},
		"/api/v1/remote-sources":           {"kinds", "sources"},
		"/api/v1/settings/http-sites":      {"sites"},
		"/api/v1/protocols/health":         {"debrid", "remote_sources", "usenet", "web_sites"},
	} {
		if got := keys(p); !reflect.DeepEqual(got, want) {
			t.Errorf("GET %s has the keys %v, want %v", p, got, want)
		}
	}
}
