package api

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/auth"
	"github.com/piwi3910/gonzo/internal/plugins"
)

// TestPluginSettingsAPI: the settings form of a plugin is read and saved through the API; a
// secret is accepted but never returned, a refusal names the field, nothing of a refused update
// is saved, and the bridge answers only for a plugin that is on and holds the capability.
// Fails if a secret appears in any response or in the plugin's description, a bad value is
// accepted, a field's refusal is not a 400 with its name, or the bridge runs an operation the
// manifest did not grant.
func TestPluginSettingsAPI(t *testing.T) {
	e := sorterEnv(t)
	dir := filepath.Join(t.TempDir(), "plugins")
	if err := os.MkdirAll(filepath.Join(dir, "form", "ui"), 0o750); err != nil {
		t.Fatal(err)
	}
	manifest := `{"id":"form","name":"Form","version":"1.0.0","kind":"js","entry":"index.js","capabilities":["kv","ui"],
"ui":{"pages":[{"id":"main","title":{"en":"Main"},"entry":"index.html"}]},
"settings":{"fields":[
 {"key":"token","type":"secret","label":{"en":"Token"},"required":true},
 {"key":"retries","type":"number","label":{"en":"Retries"},"integer":true,"min":0,"max":5,"default":2}]}}`
	for name, body := range map[string]string{"gonzo-plugin.json": manifest, "index.js": "function onEvent(){}", "ui/index.html": "<p>x</p>"} {
		if err := os.WriteFile(filepath.Join(dir, "form", filepath.FromSlash(name)), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	m := plugins.NewManager(plugins.Options{Store: e.st, Dir: dir, Jobs: apiJobs{}, Version: "1.0.0", AllowUnsigned: func(context.Context) bool { return true }})
	t.Cleanup(m.Close)
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, Intake: e.api.intake, Plugins: m})
	e.mux = http.NewServeMux()
	e.api.Routes(levelMux{e.mux, auth.LevelAdmin})
	e.json(t, "POST", "/api/v1/plugins/rescan", "", 200, nil)

	var v plugins.SettingsView
	e.json(t, "GET", "/api/v1/plugins/form/settings", "", 200, &v)
	if v.Values["retries"] != float64(2) || len(v.SecretsSet) != 0 {
		t.Fatalf("defaults = %+v", v)
	}
	var ref struct {
		Error string `json:"error"`
		Field string `json:"field"`
	}
	e.json(t, "PUT", "/api/v1/plugins/form/settings", `{"values":{"retries":9}}`, 400, &ref)
	if ref.Field != "retries" {
		t.Errorf("refusal = %+v", ref)
	}
	e.json(t, "PUT", "/api/v1/plugins/form/settings", `{"values":{"retries":4}}`, 400, &ref) // the required secret is not set
	if ref.Field != "token" {
		t.Errorf("refusal = %+v", ref)
	}
	e.json(t, "PUT", "/api/v1/plugins/form/settings", `{"values":{"unknown":1}}`, 400, nil)
	e.json(t, "PUT", "/api/v1/plugins/form/settings", `{"nope":{}}`, 400, nil)
	e.json(t, "PUT", "/api/v1/plugins/form/settings", `not json`, 400, nil)
	e.json(t, "PUT", "/api/v1/plugins/none/settings", `{"values":{}}`, 404, nil)
	e.json(t, "GET", "/api/v1/plugins/none/settings", "", 404, nil)

	secret := strings.Repeat("sentinel", 2) + "-value"
	e.json(t, "PUT", "/api/v1/plugins/form/settings", `{"values":{"token":"`+secret+`","retries":4}}`, 200, &v)
	if v.Values["retries"] != float64(4) || len(v.SecretsSet) != 1 || v.SecretsSet[0] != "token" {
		t.Fatalf("saved = %+v", v)
	}
	for _, path := range []string{"/api/v1/plugins/form/settings", "/api/v1/plugins/form", "/api/v1/plugins", "/api/v1/plugins/form/log"} {
		if body := e.get(path).Body.String(); strings.Contains(body, secret) {
			t.Errorf("GET %s returns the secret: %s", path, body)
		}
	}
	if body := e.get("/api/v1/plugins/form/settings").Header().Get("Cache-Control"); body != "no-store" {
		t.Errorf("Cache-Control = %q", body)
	}
	// The info carries the ui section and the form for the interface.
	var one plugins.Info
	e.json(t, "GET", "/api/v1/plugins/form", "", 200, &one)
	if one.UI == nil || len(one.UI.Pages) != 1 || !strings.Contains(string(one.Settings), `"retries"`) {
		t.Errorf("info = %+v", one)
	}

	// The bridge: not before the plugin is on.
	e.json(t, "POST", "/api/v1/plugins/form/bridge", `{"op":"kv.set","args":{"key":"a","value":"b"}}`, 404, nil)
	e.json(t, "POST", "/api/v1/plugins/form/enable", "", 200, nil)
	var br struct {
		Result struct {
			Stored bool `json:"stored"`
			Found  bool `json:"found"`
		} `json:"result"`
	}
	e.json(t, "POST", "/api/v1/plugins/form/bridge", `{"op":"kv.set","args":{"key":"a","value":"b"}}`, 200, &br)
	if !br.Result.Stored {
		t.Errorf("kv.set through the bridge = %+v", br)
	}
	var denied struct {
		Reason string `json:"reason"`
	}
	e.json(t, "POST", "/api/v1/plugins/form/bridge", `{"op":"job.get","args":{"id":"x"}}`, 403, &denied)
	if denied.Reason != plugins.CodeDenied {
		t.Errorf("a call without the capability: %+v", denied)
	}
	e.json(t, "POST", "/api/v1/plugins/form/bridge", `{"op":"settings.get","args":{}}`, 400, nil)
	e.json(t, "POST", "/api/v1/plugins/form/bridge", `{"args":{}}`, 400, nil)
	e.json(t, "POST", "/api/v1/plugins/none/bridge", `{"op":"kv.get","args":{"key":"a"}}`, 404, nil)
}
