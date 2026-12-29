package api

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/plugins"
)

type apiJobs struct{}

func (apiJobs) Get(context.Context, string) (plugins.JobInfo, error) {
	return plugins.JobInfo{ID: "j"}, nil
}
func (apiJobs) Apply(context.Context, string, plugins.JobChange) error { return nil }

// TestPluginAPI: the minimal plugin API lists what is in the plugins folder,
// enables and disables a plugin, hands a remote plugin its credentials once,
// and refuses what cannot work.
// Fails if a plugin runs before it is enabled, a secret is listed or shown
// twice, an unusable plugin enables, or a call about a missing plugin is not 404.
func TestPluginAPI(t *testing.T) {
	e := sorterEnv(t)
	dir := filepath.Join(t.TempDir(), "plugins")
	mk := func(id, manifest string, files map[string]string) {
		if err := os.MkdirAll(filepath.Join(dir, id), 0o750); err != nil {
			t.Fatal(err)
		}
		files[plugins.ManifestFile] = manifest
		for n, c := range files {
			if err := os.WriteFile(filepath.Join(dir, id, n), []byte(c), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	mk("hello", `{"id":"hello","name":"Hello","version":"1.0.0","kind":"js","entry":"index.js","capabilities":["events","log"],"hooks":["job.added"]}`,
		map[string]string{"index.js": "function onEvent(e) { console.log('hi'); }"})
	mk("bad", `{"id":"bad","name":"Bad","version":"1.0.0","kind":"js","entry":"index.js","capabilities":["teleport"]}`, map[string]string{"index.js": ""})
	mk("svc", `{"id":"svc","name":"Svc","version":"1.0.0","kind":"remote","entry":"http://svc.lan:9000/ev","capabilities":["events","job.read"],"hooks":["job.added"],"hosts":["svc.lan:9000"]}`, map[string]string{})
	m := plugins.NewManager(plugins.Options{Store: e.st, Dir: dir, Jobs: apiJobs{}, Version: "1.0.0", AllowUnsigned: func(context.Context) bool { return true }})
	t.Cleanup(m.Close)
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, Intake: e.api.intake, Plugins: m})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)

	var list struct {
		Plugins []plugins.Info `json:"plugins"`
	}
	e.json(t, "GET", "/api/v1/plugins", "", 200, &list)
	if len(list.Plugins) != 0 {
		t.Fatalf("plugins before a scan: %+v", list.Plugins)
	}
	e.json(t, "POST", "/api/v1/plugins/rescan", "", 200, &list)
	by := map[string]plugins.Info{}
	for _, p := range list.Plugins {
		by[p.ID] = p
	}
	if len(by) != 3 || by["hello"].State != "disabled" || by["hello"].Enabled || by["bad"].State != "unusable" || !strings.Contains(by["bad"].Error, "teleport") {
		t.Fatalf("after a rescan: %+v", by)
	}

	var on struct {
		plugins.Info
		Credentials *plugins.Credentials `json:"credentials"`
	}
	e.json(t, "POST", "/api/v1/plugins/hello/enable", "", 200, &on)
	if on.State != "enabled" || !on.Enabled || on.Credentials != nil {
		t.Fatalf("enable = %+v", on)
	}
	e.json(t, "POST", "/api/v1/plugins/bad/enable", "", 422, nil)
	e.json(t, "POST", "/api/v1/plugins/nope/enable", "", 404, nil)

	// A remote plugin: the credentials come once, with the enable.
	var svc struct {
		plugins.Info
		Credentials *plugins.Credentials `json:"credentials"`
	}
	e.json(t, "POST", "/api/v1/plugins/svc/enable", "", 200, &svc)
	if svc.Credentials == nil || !strings.HasPrefix(svc.Credentials.APIKey, "gzp_") || svc.Key == nil || svc.Key.Prefix == "" {
		t.Fatalf("svc enable = %+v", svc)
	}
	body := e.get("/api/v1/plugins/svc").Body.String()
	if strings.Contains(body, svc.Credentials.APIKey) || strings.Contains(body, svc.Credentials.SigningSecret) {
		t.Fatalf("a secret is in the plugin's description: %s", body)
	}
	var rot plugins.Credentials
	e.json(t, "POST", "/api/v1/plugins/svc/key", "", 201, &rot)
	if rot.APIKey == svc.Credentials.APIKey {
		t.Fatal("the key was not replaced")
	}
	e.json(t, "POST", "/api/v1/plugins/hello/key", "", 422, nil) // not a remote plugin
	e.json(t, "DELETE", "/api/v1/plugins/svc/key", "", 204, nil)
	e.json(t, "DELETE", "/api/v1/plugins/svc/key", "", 404, nil)

	var log struct {
		Entries []plugins.LogEntry `json:"entries"`
	}
	e.json(t, "GET", "/api/v1/plugins/hello/log", "", 200, &log)
	if len(log.Entries) == 0 || log.Entries[0].Msg != "enabled" {
		t.Fatalf("log = %+v", log)
	}
	var off plugins.Info
	e.json(t, "POST", "/api/v1/plugins/hello/disable", "", 200, &off)
	if off.State != "disabled" || off.Enabled {
		t.Fatalf("disable = %+v", off)
	}
	e.json(t, "GET", "/api/v1/plugins/nope", "", 404, nil)
	e.json(t, "GET", "/api/v1/plugins/nope/log", "", 404, nil)

	// Without a manager the API says so.
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, Intake: e.api.intake})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	e.json(t, "GET", "/api/v1/plugins", "", 501, nil)
}
