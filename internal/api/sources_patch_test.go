package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/dl"
	"github.com/piwi3910/gonzo/internal/servers"
	"github.com/piwi3910/gonzo/internal/store"
)

func (f *sourcesFixture) patch(t *testing.T, id, body string, want int, out any) {
	t.Helper()
	f.e.json(t, "PATCH", "/api/v1/sources/"+id, body, want, out)
}

type refusalJSON struct {
	Error  string            `json:"error"`
	Field  string            `json:"field"`
	Reason string            `json:"reason"`
	Params map[string]string `json:"params"`
}

// TestPatchSourceEnabledAndName: one call switches a Usenet server off and renames it, renames a debrid
// account and a remote source, and the next GET /sources shows each change; the answer is the source
// itself. Fails if a kind that has the field ignores it, or if the list still shows the old value.
func TestPatchSourceEnabledAndName(t *testing.T) {
	f := newSourcesFixture(t)
	var got sourceJSON
	f.patch(t, "server:1", `{"enabled": false, "name": "Main (old)"}`, 200, &got)
	if got.ID != "server:1" || got.Enabled || got.Name != "Main (old)" || got.State != SourceDisabled {
		t.Fatalf("answer = %+v, want server:1 switched off and renamed", got)
	}
	f.patch(t, "server:2", `{"enabled": true}`, 200, &got)
	if !got.Enabled || got.Name != "Backup" {
		t.Fatalf("server:2 = %+v, want it on with its name kept", got)
	}
	f.patch(t, "debrid:"+f.debrid, `{"name": "Premium two"}`, 200, nil)
	f.patch(t, "remote:"+f.remote, `{"name": "Box"}`, 200, nil)
	list := f.get(t)
	for id, name := range map[string]string{"server:1": "Main (old)", "server:2": "Backup", "debrid:" + f.debrid: "Premium two", "remote:" + f.remote: "Box"} {
		if s := list.byID(t, id); s.Name != name {
			t.Errorf("%s name = %q, want %q", id, s.Name, name)
		}
	}
	if s := list.byID(t, "server:1"); s.Enabled {
		t.Errorf("server:1 still enabled in the list")
	}
	if s := list.byID(t, "server:2"); !s.Enabled {
		t.Errorf("server:2 not enabled in the list")
	}
	// The debrid account kept its token and slots: the rename is not an edit of the rest.
	acc, err := f.account.Get(context.Background(), f.debrid)
	if err != nil || acc.Token != "tok" || acc.Slots != 3 {
		t.Errorf("account after rename = %+v, %v; want token and slots kept", acc, err)
	}
	// A name that is blank is refused with a code, and nothing changes.
	var ref refusalJSON
	f.patch(t, "server:1", `{"name": "  "}`, 400, &ref)
	if ref.Reason != reasonNameInvalid || ref.Field != "name" {
		t.Errorf("blank name = %+v, want %s on name", ref, reasonNameInvalid)
	}
}

// TestPatchSourceUnsupportedField: a field the kind does not have is a 400 with the reason code
// source_field_unsupported and the field and kind as params, never ignored; a refused call changes nothing,
// including the field of the same body that the kind does have. Fails if the torrent network accepts a
// name, if a debrid account accepts a switch, or if a half of a refused body is applied.
func TestPatchSourceUnsupportedField(t *testing.T) {
	f := newSourcesFixture(t)
	for _, c := range []struct{ id, body, field, kind string }{
		{"torrent:network", `{"name": "x"}`, "name", "torrent"},
		{"torrent:network", `{"enabled": false}`, "enabled", "torrent"},
		{"debrid:" + f.debrid, `{"enabled": false}`, "enabled", "debrid"},
		{"debrid:" + f.debrid, `{"name": "Renamed", "enabled": false}`, "enabled", "debrid"},
		{"remote:" + f.remote, `{"enabled": false}`, "enabled", "remote"},
		{"site:files.example.org:8443", `{"name": "x"}`, "name", "http"},
		{"server:1", `{"colour": "red"}`, "colour", "server"},
	} {
		var ref refusalJSON
		f.patch(t, c.id, c.body, 400, &ref)
		if ref.Reason != reasonFieldUnsupported || ref.Params["field"] != c.field || ref.Field != c.field || ref.Params["kind"] != c.kind {
			t.Errorf("PATCH %s %s = %+v, want %s with field %s and kind %s", c.id, c.body, ref, reasonFieldUnsupported, c.field, c.kind)
		}
	}
	for _, id := range []string{"debrid:" + f.debrid, "remote:" + f.remote} {
		if s := f.get(t).byID(t, id); s.Name == "Renamed" || !s.Enabled {
			t.Errorf("%s = %+v after refused calls, want it unchanged", id, s)
		}
	}
	var ref refusalJSON
	f.patch(t, "server:1", `{}`, 400, &ref)
	if ref.Reason != reasonNoChange {
		t.Errorf("empty body = %+v, want %s", ref, reasonNoChange)
	}
}

// TestPatchSourceUnknownID: an id that names no source of its type, or no type at all, is 404, and a
// changed source shows in the next GET. Fails if a missing source answers 400 or 200.
func TestPatchSourceUnknownID(t *testing.T) {
	f := newSourcesFixture(t)
	for _, id := range []string{"server:nope", "debrid:nope", "remote:nope", "site:nope.example.org", "torrent:other", "nothing", "bogus:1", ":1", "server:"} {
		f.patch(t, id, `{"name": "x"}`, 404, nil)
	}
	f.patch(t, "server:1", `{"name": "Seen next"}`, 200, nil)
	if s := f.get(t).byID(t, "server:1"); s.Name != "Seen next" {
		t.Errorf("GET /sources after the change shows %q", s.Name)
	}
}

type activityEventsJSON struct {
	Events []struct {
		Type       string         `json:"type"`
		Source     string         `json:"source"`
		TargetType string         `json:"target_type"`
		TargetID   string         `json:"target_id"`
		Params     map[string]any `json:"params"`
	} `json:"events"`
}

// TestPatchSourceAuditedInActivity: every change is one audit entry and so one Activity entry, with the
// kind as target type, the id as target and the change as type and params; a call that changes nothing
// adds none. Fails if a change is recorded twice or not at all, or if the params are lost.
func TestPatchSourceAuditedInActivity(t *testing.T) {
	f := newSourcesFixture(t)
	f.patch(t, "server:1", `{"enabled": false, "name": "Primary"}`, 200, nil)
	f.patch(t, "server:1", `{"enabled": false, "name": "Primary"}`, 200, nil) // no change
	f.patch(t, "remote:"+f.remote, `{"name": "Box"}`, 200, nil)
	var ev activityEventsJSON
	f.e.json(t, "GET", "/api/v1/activity?type=audit.source.&limit=50", "", 200, &ev)
	if len(ev.Events) != 3 {
		t.Fatalf("activity has %d source entries, want 3 (switch, rename, rename): %+v", len(ev.Events), ev.Events)
	}
	seen := map[string]bool{}
	for _, e := range ev.Events {
		seen[e.Type+" "+e.TargetType+" "+e.TargetID] = true
		switch e.Type {
		case "audit.source.enabled":
			if e.Params["enabled"] != false {
				t.Errorf("enabled params = %v", e.Params)
			}
		case "audit.source.renamed":
			if e.TargetID == "server:1" && (e.Params["from"] != "Main" || e.Params["to"] != "Primary") {
				t.Errorf("renamed params = %v", e.Params)
			}
		}
	}
	for _, k := range []string{"audit.source.enabled nzb server:1", "audit.source.renamed nzb server:1", "audit.source.renamed remote remote:" + f.remote} {
		if !seen[k] {
			t.Errorf("no activity entry %q in %v", k, seen)
		}
	}
	// The audit table holds the same change.
	rows, err := f.e.st.Read().QueryContext(context.Background(), `SELECT action, target_type, target_id, detail FROM audit_log WHERE action LIKE 'source.%'`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	n := 0
	for rows.Next() {
		var a, tt, id, d string
		if err := rows.Scan(&a, &tt, &id, &d); err != nil {
			t.Fatal(err)
		}
		n++
		if !json.Valid([]byte(d)) {
			t.Errorf("audit detail %q is not the params", d)
		}
	}
	if n != 3 {
		t.Errorf("audit log has %d source entries, want 3", n)
	}
}

type nopFetcher struct{}

func (nopFetcher) Body(context.Context, string, []byte) ([]byte, error) { return nil, nil }

// TestPatchSourceDisableDrainsServer: with the real servers manager, disabling a server through the
// sources call takes it out of the servers the engine fetches from at once, exactly as PUT
// /api/v1/servers/{id} with enabled=false does, and switching it on puts it back. Fails if the manager is
// not reloaded or the switch is only written to the database.
func TestPatchSourceDisableDrainsServer(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "s.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	repo := servers.NewRepo(st)
	mgr := servers.NewManager(repo, servers.ManagerOptions{
		NewFetcher:    func(servers.Server) (dl.Fetcher, int, io.Closer) { return nopFetcher{}, 4, nil },
		FlushInterval: time.Hour,
	})
	srv, err := repo.Create(ctx, servers.Server{Name: "Usenet", Host: "news.example.org", Port: 563, TLS: true, MaxConns: 4, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := mgr.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	e := newEnv(t, 0)
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, ServerSource: mgr})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	if len(mgr.Eligible()) != 1 {
		t.Fatalf("eligible = %d before, want 1", len(mgr.Eligible()))
	}
	do := func(body string) *httptest.ResponseRecorder {
		return e.do("PATCH", "/api/v1/sources/server:"+srv.ID, strings.NewReader(body), "application/json")
	}
	if rec := do(`{"enabled": false}`); rec.Code != 200 {
		t.Fatalf("patch = %d %s", rec.Code, rec.Body)
	}
	if n := len(mgr.Eligible()); n != 0 {
		t.Errorf("eligible = %d after the switch off, want 0: the server is still fetched from", n)
	}
	if got, _ := repo.Get(ctx, srv.ID); got.Enabled {
		t.Errorf("stored server still enabled")
	}
	var snap []servers.Snapshot = mgr.Snapshots()
	if len(snap) != 1 || snap[0].Enabled {
		t.Errorf("snapshots = %+v, want the server disabled", snap)
	}
	if rec := do(`{"enabled": true}`); rec.Code != 200 || len(mgr.Eligible()) != 1 {
		t.Errorf("switch on = %d, eligible %d, want 200 and 1", rec.Code, len(mgr.Eligible()))
	}
	if rec := e.do("PATCH", "/api/v1/sources/server:zzz", strings.NewReader(`{"enabled": false}`), "application/json"); rec.Code != 404 {
		t.Errorf("unknown server = %d, want 404", rec.Code)
	}
}
