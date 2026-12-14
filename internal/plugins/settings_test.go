package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

const settingsForm = `{"fields":[
 {"key":"name","type":"text","label":{"en":"Name","nl":"Naam"},"help":{"en":"Shown in chat"},"default":"gonzbd","max_length":20,"pattern":"[a-z]+"},
 {"key":"token","type":"secret","label":{"en":"Token"},"required":true},
 {"key":"retries","type":"number","label":{"en":"Retries"},"integer":true,"min":0,"max":5,"default":2},
 {"key":"loud","type":"boolean","label":{"en":"Loud"}},
 {"key":"mode","type":"select","label":{"en":"Mode"},"default":"a","options":[{"value":"a","label":{"en":"A"}},{"value":"b","label":{"en":"B"}}]},
 {"key":"tags","type":"list","label":{"en":"Tags"},"max_items":3}
]}`

func settingsPlugin(t *testing.T, e *testEnv) {
	t.Helper()
	e.write("form", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapKV, CapLog},
		Settings: json.RawMessage(settingsForm)}, map[string][]byte{"index.js": []byte(`function onEvent(){}`)})
	e.enable("form")
}

func upd(t *testing.T, s string) SettingsUpdate {
	t.Helper()
	var u SettingsUpdate
	if err := json.Unmarshal([]byte(s), &u); err != nil {
		t.Fatal(err)
	}
	return u
}

// TestPluginSettings: a settings form is validated by its schema and saved to the plugin's
// storage; a secret is stored apart, never shown again, and read by the plugin itself.
// Fails if a value outside its field's rules is saved, an update that is partly wrong saves
// any of it, a secret value is returned, a required secret can be cleared, or the plugin does
// not read what was saved (defaults included).
func TestPluginSettings(t *testing.T) {
	e := newEnv(t)
	settingsPlugin(t, e)
	ctx := context.Background()

	v, err := e.mgr.Settings(ctx, "form")
	if err != nil || v.Values["name"] != "gonzbd" || v.Values["retries"] != float64(2) || v.Values["mode"] != "a" || len(v.SecretsSet) != 0 {
		t.Fatalf("defaults = %+v, %v", v, err)
	}

	// Refusals: each names its field, and nothing of a refused update is saved.
	for _, c := range []struct{ body, field string }{
		{`{"nope":1}`, "nope"},
		{`{"name":"UPPER"}`, "name"},
		{`{"name":"abcdefghijklmnopqrstuvwxyz"}`, "name"},
		{`{"name":5}`, "name"},
		{`{"retries":2.5}`, "retries"},
		{`{"retries":9}`, "retries"},
		{`{"loud":"yes"}`, "loud"},
		{`{"mode":"c"}`, "mode"},
		{`{"tags":["a","b","c","d"]}`, "tags"},
		{`{"tags":["a",""]}`, "tags"},
		{`{"token":""}`, "token"},
		{`{"token":null}`, "token"},              // required: clearing it is refused
		{`{"loud":true,"name":"fine"}`, "token"}, // the required secret is not set yet
	} {
		_, err := e.mgr.SaveSettings(ctx, "form", upd(t, c.body))
		var se *SettingsError
		if !errors.As(err, &se) || se.Field != c.field {
			t.Errorf("%s: err = %v, want a refusal of %s", c.body, err, c.field)
		}
	}
	if v, _ := e.mgr.Settings(ctx, "form"); v.Values["loud"] != nil || v.Values["name"] != "gonzbd" {
		t.Fatalf("a refused update saved something: %+v", v)
	}

	v, err = e.mgr.SaveSettings(ctx, "form", upd(t, `{"token":"s3cret-value","name":"hello","retries":3,"loud":true,"mode":"b","tags":["x"," y "]}`))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(v)
	if strings.Contains(string(b), "s3cret-value") || len(v.SecretsSet) != 1 || v.SecretsSet[0] != "token" {
		t.Fatalf("the view of the settings: %s", b)
	}
	if v.Values["name"] != "hello" || v.Values["retries"] != float64(3) || v.Values["loud"] != true || v.Values["mode"] != "b" {
		t.Errorf("values = %+v", v.Values)
	}
	if tags, _ := v.Values["tags"].([]any); len(tags) != 2 || tags[1] != "y" {
		t.Errorf("tags = %+v", v.Values["tags"])
	}
	// The secret is not among the plugin's kv entries and not in the clear in the plugin's storage.
	var n int
	if err := e.st.Read().QueryRow(`SELECT COUNT(*) FROM plugin_kv WHERE plugin_id = 'form' AND value LIKE '%s3cret-value%'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("the secret is in plugin_kv: %d, %v", n, err)
	}
	if err := e.st.Read().QueryRow(`SELECT COUNT(*) FROM plugin_secrets WHERE ref = 'form/token'`).Scan(&n); err != nil || n != 1 {
		t.Errorf("the secret is not in plugin_secrets: %d, %v", n, err)
	}

	// A partial update leaves the rest; null returns a field to its default.
	if v, err = e.mgr.SaveSettings(ctx, "form", upd(t, `{"name":null,"loud":false}`)); err != nil || v.Values["name"] != "gonzbd" || v.Values["loud"] != false || v.Values["retries"] != float64(3) {
		t.Errorf("partial update = %+v, %v", v, err)
	}
	// Replacing a secret works; the old one is gone.
	if _, err = e.mgr.SaveSettings(ctx, "form", upd(t, `{"token":"second"}`)); err != nil {
		t.Fatal(err)
	}

	// The plugin reads its settings, secrets included, with settings.get.
	p := e.mgr.get("form")
	h := &Host{m: e.mgr, p: p, hook: HookJobAdded}
	out, err := h.Call(ctx, "settings.get", []byte(`{"key":"token"}`))
	if err != nil || !strings.Contains(string(out), `"second"`) {
		t.Errorf("settings.get(token) = %s, %v", out, err)
	}
	out, err = h.Call(ctx, "settings.get", nil)
	if err != nil || !strings.Contains(string(out), `"retries":3`) || !strings.Contains(string(out), `"token":"second"`) {
		t.Errorf("settings.get() = %s, %v", out, err)
	}
	// The bridge of a page cannot read them.
	if _, err := e.mgr.UICall(ctx, "form", "settings.get", nil); err == nil {
		t.Errorf("the bridge reads settings")
	}

	// Without the kv capability a plugin cannot read its settings.
	e.write("nokv", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapLog}}, map[string][]byte{"index.js": []byte(`function onEvent(){}`)})
	e.enable("nokv")
	h2 := &Host{m: e.mgr, p: e.mgr.get("nokv"), hook: HookJobAdded}
	if _, err := h2.Call(ctx, "settings.get", nil); err == nil || !strings.Contains(err.Error(), CodeDenied) {
		t.Errorf("settings.get without kv: %v", err)
	}

	// A JavaScript plugin reads them through the gonzbd object.
	e.write("jsread", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapKV, CapJobWrite, CapEvents}, Hooks: []string{HookJobAdded},
		Settings: json.RawMessage(`{"fields":[{"key":"greeting","type":"text","label":{"en":"G"},"default":"hi"}]}`)},
		map[string][]byte{"index.js": []byte(`function onEvent(){ return {change:{name: gonzbd.settings.get("greeting") + "/" + gonzbd.settings.get().greeting + "/" + gonzbd.settings.get("zzz")}}; }`)})
	e.enable("jsread")
	r, err := e.invoke("jsread", addedEvent(e.job()))
	if err != nil || r == nil || r.Change == nil || *r.Change.Name != "hi/hi/null" {
		t.Errorf("a script reading settings: %+v, %v", r, err)
	}
}
