package plugins

import (
	"strings"
	"testing"
)

const goodManifest = `{"id":"my-plugin","name":"Mine","version":"1.2.3","kind":"js","entry":"index.js","capabilities":["events","http"],"hooks":["job.added"],"hosts":["api.example.com","*.example.org:8443"],"min_gonzbd":"0.2.0","limits":{"timeout_ms":500,"memory_mb":16},"settings":{"type":"object"}}`

// TestPluginManifest fails if the one manifest format accepts a mistake that
// would silently change what a plugin may do: a misspelt field or capability,
// hooks without the events capability, http without hosts, an entry outside the
// plugin's folder, or limits beyond the maximum.
func TestPluginManifest(t *testing.T) {
	m, err := ParseManifest([]byte(goodManifest))
	if err != nil {
		t.Fatal(err)
	}
	if m.ID != "my-plugin" || m.Kind != KindJS || !m.Has(CapHTTP) || m.Has(CapKV) || !m.Subscribed(HookJobAdded) || m.Timeout() != 500 || m.MemoryMB() != 16 {
		t.Fatalf("manifest = %+v", m)
	}
	for name, c := range map[string]struct{ from, to string }{
		"misspelt field":         {`"kind"`, `"knd"`},
		"unknown capability":     {`"events","http"`, `"events","https"`},
		"uppercase id":           {`my-plugin`, `My-Plugin`},
		"unknown kind":           {`"kind":"js"`, `"kind":"lua"`},
		"wrong extension":        {`index.js`, `index.py`},
		"entry escapes":          {`index.js`, `../index.js`},
		"absolute entry":         {`"entry":"index.js"`, `"entry":"/etc/index.js"`},
		"unknown hook":           {`"job.added"`, `"job.exploded"`},
		"hooks without events":   {`"events","http"`, `"http"`},
		"http without hosts":     {`"hosts":["api.example.com","*.example.org:8443"],`, ``},
		"host with a path":       {`api.example.com`, `api.example.com/x`},
		"memory beyond the max":  {`"memory_mb":16`, `"memory_mb":4096`},
		"timeout beyond the max": {`"timeout_ms":500`, `"timeout_ms":600000`},
		"version not a number":   {`1.2.3`, `latest`},
		"settings not an object": {`{"type":"object"}`, `[1]`},
	} {
		if _, err := ParseManifest([]byte(strings.Replace(goodManifest, c.from, c.to, 1))); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if _, err := ParseManifest([]byte(goodManifest + ` {}`)); err == nil {
		t.Error("data after the manifest was accepted")
	}
	// A capability listed twice.
	if _, err := ParseManifest([]byte(strings.Replace(goodManifest, `"events","http"`, `"events","events"`, 1))); err == nil {
		t.Error("a doubled capability was accepted")
	}
}

func TestPluginVersionAtLeast(t *testing.T) {
	for _, c := range []struct {
		have, want string
		ok         bool
	}{
		{"0.3.0", "0.2.9", true}, {"0.3.0", "0.3.0", true}, {"v0.3.0-rc1", "0.3.0", true}, {"0.3", "0.3.1", false},
		{"1.0.0", "0.9.9", true}, {"0.10.0", "0.9.0", true}, {"0.1.0", "0.2.0", false}, {"dev", "9.9.9", true},
	} {
		if got := VersionAtLeast(c.have, c.want); got != c.ok {
			t.Errorf("VersionAtLeast(%q, %q) = %v", c.have, c.want, got)
		}
	}
}

func TestPluginHostMatch(t *testing.T) {
	list := []string{"api.example.com", "*.example.org", "plex.lan:32400", "[::1]:9000", "192.168.1.5"}
	for host, want := range map[string]string{
		"api.example.com:443": "api.example.com", "API.example.com": "api.example.com", "x.example.org:80": "*.example.org",
		"a.b.example.org": "*.example.org", "example.org": "", "evilexample.org": "", "api.example.com.evil.net": "",
		"plex.lan:32400": "plex.lan:32400", "plex.lan:80": "", "[::1]:9000": "[::1]:9000", "192.168.1.5:80": "192.168.1.5", "192.168.1.6": "",
	} {
		if got := matchHost(list, host); got != want {
			t.Errorf("matchHost(%q) = %q, want %q", host, got, want)
		}
	}
}

// TestPluginScanReportsBadManifests fails if one broken plugin directory hides
// the others, is run, or is listed without its reason.
func TestPluginScanReportsBadManifests(t *testing.T) {
	e := newEnv(t)
	e.write("fine", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{CapLog}}, map[string][]byte{"index.js": []byte("function onEvent(){}")})
	e.write("broken", Manifest{Kind: KindJS, Entry: "index.js", Capabilities: []Capability{"teleport"}}, map[string][]byte{"index.js": nil})
	e.write("newer", Manifest{Kind: KindJS, Entry: "index.js", MinGonzbd: "9.0.0", Capabilities: []Capability{CapLog}}, map[string][]byte{"index.js": nil})
	if err := e.mgr.Scan(t.Context()); err != nil {
		t.Fatal(err)
	}
	by := map[string]Info{}
	for _, i := range e.mgr.List(t.Context()) {
		by[i.ID] = i
	}
	if len(by) != 3 || by["fine"].State != "disabled" || by["broken"].State != "unusable" || !strings.Contains(by["broken"].Error, "teleport") ||
		by["newer"].State != "unusable" || !strings.Contains(by["newer"].Error, "9.0.0") {
		t.Fatalf("plugins = %+v", by)
	}
	if _, _, err := e.mgr.Enable(t.Context(), "broken"); err == nil {
		t.Fatal("a plugin with an invalid manifest was enabled")
	}
	// Nothing runs until it is enabled.
	if by["fine"].Enabled {
		t.Fatal("a plugin ran without being enabled")
	}
}
