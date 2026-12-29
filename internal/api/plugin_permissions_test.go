package api

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/plugins"
)

// permissionsEnv serves the API over a plugin manager that reads allow_unsigned_plugins from the settings.
func permissionsEnv(t *testing.T) *env {
	t.Helper()
	e := sorterEnv(t)
	dir := filepath.Join(t.TempDir(), "plugins")
	if err := os.MkdirAll(filepath.Join(dir, "netty"), 0o750); err != nil {
		t.Fatal(err)
	}
	man := `{"id":"netty","name":"Netty","version":"1.0.0","kind":"js","entry":"index.js","capabilities":["events","http"],"hosts":["api.example.net"],"hooks":["job.added"]}`
	for n, b := range map[string]string{plugins.ManifestFile: man, "index.js": "function onEvent(e) {}"} {
		if err := os.WriteFile(filepath.Join(dir, "netty", n), []byte(b), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	m := plugins.NewManager(plugins.Options{Store: e.st, Dir: dir, Jobs: apiJobs{}, Version: "1.0.0",
		AllowUnsigned: func(ctx context.Context) bool { ok, _ := e.set.AllowUnsignedPlugins(ctx); return ok }})
	t.Cleanup(m.Close)
	if err := m.Scan(context.Background()); err != nil {
		t.Fatal(err)
	}
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, Intake: e.api.intake, Plugins: m, Activity: activity.New(e.st)})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	return e
}

// TestPluginPermissionChangesAudited: revoking and granting a plugin's network access and switching
// allow_unsigned_plugins each write one audit entry and so one Activity entry with a code and params
// (no sentence); a call that changes nothing writes none. Fails if a change is missing, twice, or
// lacks its params.
func TestPluginPermissionChangesAudited(t *testing.T) {
	e := permissionsEnv(t)
	var gen struct {
		Allow bool `json:"allow_unsigned_plugins"`
	}
	e.json(t, "GET", "/api/v1/settings/general", "", 200, &gen)
	if gen.Allow {
		t.Fatal("allow_unsigned_plugins is on by default")
	}
	var info plugins.Info
	e.json(t, "PUT", "/api/v1/plugins/netty/network", `{"granted":false}`, 200, &info)
	if info.Network == nil || info.Network.Granted || len(info.Network.Hosts) != 1 {
		t.Fatalf("network = %+v", info.Network)
	}
	e.json(t, "PUT", "/api/v1/plugins/netty/network", `{"granted":false}`, 200, nil) // no change
	e.json(t, "PUT", "/api/v1/plugins/netty/network", `{"granted":true}`, 200, &info)
	if !info.Network.Granted {
		t.Fatalf("network = %+v", info.Network)
	}
	e.json(t, "PUT", "/api/v1/plugins/netty/network", `{}`, 400, nil)
	e.json(t, "PUT", "/api/v1/plugins/nope/network", `{"granted":false}`, 404, nil)
	e.json(t, "PUT", "/api/v1/settings/general", `{"allow_unsigned_plugins":true}`, 200, &gen)
	if !gen.Allow {
		t.Fatal("the setting did not take")
	}
	e.json(t, "PUT", "/api/v1/settings/general", `{"allow_unsigned_plugins":true}`, 200, nil) // no change
	e.json(t, "PUT", "/api/v1/settings/general", `{"allow_unsigned_plugins":false}`, 200, &gen)

	var ev activityEventsJSON
	e.json(t, "GET", "/api/v1/activity?type=audit.plugin.&limit=50", "", 200, &ev)
	if len(ev.Events) != 4 {
		t.Fatalf("activity has %d plugin permission entries, want 4: %+v", len(ev.Events), ev.Events)
	}
	var net, uns []bool
	for _, x := range ev.Events {
		switch x.Type {
		case "audit.plugin.network":
			if x.TargetType != "plugin" || x.TargetID != "netty" || x.Params["plugin"] != "netty" {
				t.Errorf("network entry = %+v", x)
			}
			net = append(net, x.Params["granted"].(bool))
		case "audit.plugin.allow_unsigned":
			uns = append(uns, x.Params["allowed"].(bool))
		default:
			t.Errorf("unexpected %q", x.Type)
		}
	}
	if len(net) != 2 || net[0] == net[1] || len(uns) != 2 || uns[0] == uns[1] {
		t.Errorf("params: network %v unsigned %v", net, uns)
	}
}

// TestPluginNetworkAPIErrors: the network call needs the plugin to ask for http, and an install of an
// unsigned package with the switch off answers 403 with the reason unsigned_plugins_not_allowed.
func TestPluginNetworkAPIErrors(t *testing.T) {
	e := permissionsEnv(t)
	pkg := pluginPackage(t, "1.0.0", `["log"]`)
	buf, ct := uploadPackage(t, pkg, nil)
	rec := e.do("POST", "/api/v1/plugin-installs", buf, ct)
	if rec.Code != 403 || !strings.Contains(rec.Body.String(), `"reason":"unsigned_plugins_not_allowed"`) {
		t.Fatalf("stage unsigned with the switch off = %d: %s", rec.Code, rec.Body)
	}
	e.json(t, "PUT", "/api/v1/settings/general", `{"allow_unsigned_plugins":true}`, 200, nil)
	buf, ct = uploadPackage(t, pkg, nil)
	if rec := e.do("POST", "/api/v1/plugin-installs", buf, ct); rec.Code != 201 {
		t.Fatalf("stage unsigned with the switch on = %d: %s", rec.Code, rec.Body)
	}
}
