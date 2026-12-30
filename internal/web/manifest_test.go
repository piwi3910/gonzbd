package web

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

// TestManifestServed fails if the web app manifest is not served as
// application/manifest+json, if it lacks what a browser needs to offer the
// install (name, standalone display, colours, 192 and 512 icons, a maskable
// icon, start_url and scope), if any of its addresses is absolute (that would
// break installs below a base URL), if it names an icon the build does not
// ship, or if it has no Downloads, History and Add download shortcut.
func TestManifestServed(t *testing.T) {
	// Read the file the frontend build ships, not a copy of it.
	pub := os.DirFS("../../web/public")
	manifest, err := fs.ReadFile(pub, Manifest)
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Name      string `json:"name"`
		ShortName string `json:"short_name"`
		StartURL  string `json:"start_url"`
		Scope     string `json:"scope"`
		Display   string `json:"display"`
		BG        string `json:"background_color"`
		Theme     string `json:"theme_color"`
		Icons     []struct {
			Src     string `json:"src"`
			Sizes   string `json:"sizes"`
			Purpose string `json:"purpose"`
		} `json:"icons"`
		Shortcuts []struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"shortcuts"`
	}
	if err := json.Unmarshal(manifest, &m); err != nil {
		t.Fatalf("manifest is not JSON: %v", err)
	}
	h := handler(fstest.MapFS{
		"index.html": {Data: []byte("<html></html>")},
		Manifest:     {Data: manifest},
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/"+Manifest, nil))
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/manifest+json" {
		t.Fatalf("manifest: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if m.Name == "" || m.ShortName == "" || m.Display != "standalone" || m.BG == "" || m.Theme == "" {
		t.Errorf("manifest lacks name, short_name, display standalone or colours: %+v", m)
	}
	relative := func(what, a string) {
		if a == "" || strings.HasPrefix(a, "/") || strings.Contains(a, "://") {
			t.Errorf("%s %q must be relative so the app installs below a base URL", what, a)
		}
	}
	relative("start_url", m.StartURL)
	relative("scope", m.Scope)
	plain, maskable := map[string]bool{}, false
	for _, ic := range m.Icons {
		relative("icon", ic.Src)
		if ic.Purpose == "maskable" {
			maskable = true
		} else {
			plain[ic.Sizes] = true
		}
		if _, err := fs.Stat(pub, ic.Src); err != nil {
			t.Errorf("icon %s is not in web/public: %v", ic.Src, err)
		}
	}
	if !plain["192x192"] || !plain["512x512"] || !maskable {
		t.Errorf("icons need 192, 512 and a maskable one: %+v", m.Icons)
	}
	names := map[string]string{}
	for _, s := range m.Shortcuts {
		relative("shortcut", s.URL)
		names[s.Name] = s.URL
	}
	for _, want := range []string{"Downloads", "History", "Add download"} {
		if names[want] == "" {
			t.Errorf("no %q shortcut", want)
		}
	}
}
