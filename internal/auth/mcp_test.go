package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/apikeys"
)

// TestMCPAuthorization fails when the MCP endpoint takes a credential it should refuse (a cookie,
// the query string, X-Api-Key, a key that cannot read, a plugin's key), refuses one it should
// take (a personal token of any scope, a key with the mcp, read_only or full scope), or lets a
// scope that exists for MCP call the native API or the other way round.
func TestMCPAuthorization(t *testing.T) {
	e, repo := newKeyEnv(t, Options{RatePerSecond: 2, RateBurst: 3, PluginKeys: fakePluginKeys{"gzp_reader": "read"}})
	ck, csrf := e.setup()
	admin := actor{ck, csrf}
	ctx := t.Context()
	mk := func(name string, sc apikeys.Scope) string {
		_, key, err := repo.CreateClient(ctx, name, sc)
		if err != nil {
			t.Fatal(err)
		}
		return key
	}
	mcpKey, readKey, fullKey := mk("assistant", apikeys.ScopeMCP), mk("viewer", apikeys.ScopeReadOnly), mk("everything", apikeys.ScopeFull)
	addKey, metricsKey, ownKey := mk("adder", apikeys.ScopeAddOnly), mk("scraper", apikeys.ScopeMetrics), mk("own", apikeys.ScopeOwnJobs)
	streamKey, widgetKey := mk("player", apikeys.ScopeStream), mk("tile", apikeys.ScopeWidget)
	nzbKey, _ := repo.Get(ctx, apikeys.ScopeNZB)
	mainKey, _ := repo.Get(ctx, apikeys.ScopeMain)
	tok := e.makeToken(admin, "read token", "read").Token
	streamTok := e.makeToken(admin, "stream token", "stream").Token

	call := func(opts ...reqOpt) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/mcp", http.NoBody)
		r.Host, r.RemoteAddr = "gonzbd.test", "192.0.2.1:5555"
		for _, o := range opts {
			o(r)
		}
		w := httptest.NewRecorder()
		if _, ok := e.svc.AuthorizeMCP(w, r); ok {
			w.WriteHeader(http.StatusOK)
		}
		return w
	}
	for _, c := range []struct {
		name string
		key  string
		want int
	}{
		{"mcp key", mcpKey, 200}, {"read_only key", readKey, 200}, {"full key", fullKey, 200}, {"main SABnzbd key", mainKey, 200},
		{"personal read token", tok, 200},
		{"add_only key", addKey, 403}, {"NZB key", nzbKey, 403}, {"metrics key", metricsKey, 403}, {"own_jobs_only key", ownKey, 403},
		{"stream key", streamKey, 403}, {"widget key", widgetKey, 403}, {"personal stream token", streamTok, 403},
		{"plugin key", "gzp_reader", 401}, {"unknown key", "unknown-key", 401}, {"unknown token", TokenPrefix + "guess", 401},
	} {
		e.now = e.now.Add(10 * time.Second) // refill the bucket
		if got := call(withBearer(c.key)).Code; got != c.want {
			t.Errorf("%s = %d, want %d", c.name, got, c.want)
		}
	}
	// Bearer only: not X-Api-Key, not the query string, not a session cookie.
	e.now = e.now.Add(10 * time.Second)
	if got := call(withAPIKey(mcpKey)).Code; got != 401 {
		t.Errorf("X-Api-Key = %d, want 401", got)
	}
	r := httptest.NewRequest(http.MethodPost, "/mcp?apikey="+mcpKey+"&token="+tok, http.NoBody)
	r.Host, r.RemoteAddr = "gonzbd.test", "192.0.2.1:5555"
	w := httptest.NewRecorder()
	if _, ok := e.svc.AuthorizeMCP(w, r); ok || w.Code != 401 {
		t.Errorf("query string = %d ok=%v, want 401", w.Code, ok)
	}
	if got := call(withCookie(ck), withCSRF(csrf)).Code; got != 401 {
		t.Errorf("a session cookie = %d, want 401", got)
	}
	if got := call(withBearer(mcpKey)).Header().Get("WWW-Authenticate"); got != "" {
		t.Errorf("a good key got WWW-Authenticate %q", got)
	}
	if got := call().Header().Get("WWW-Authenticate"); got == "" {
		t.Error("a request without a credential gets no WWW-Authenticate")
	}

	// The scope belongs to MCP: the native API refuses it, and the rate limit covers it.
	if got := e.do("GET", "/api/v1/queue", "", withBearer(mcpKey)).Code; got != 403 {
		t.Errorf("an mcp key on the native API = %d, want 403", got)
	}
	e.now = e.now.Add(time.Minute)
	for i := range 3 {
		if got := call(withBearer(mcpKey)).Code; got != 200 {
			t.Fatalf("request %d = %d", i, got)
		}
	}
	if w := call(withBearer(mcpKey)); w.Code != 429 || w.Header().Get("Retry-After") == "" {
		t.Errorf("over the limit = %d retry-after %q", w.Code, w.Header().Get("Retry-After"))
	}
}

// TestMCPOriginAllowed fails when a request with a foreign Origin passes (DNS rebinding), one with
// no Origin is refused (an MCP client sends none), or a trusted origin is not honoured.
func TestMCPOriginAllowed(t *testing.T) {
	svc := New(nil, Options{TrustedOrigins: []string{"https://proxy.example"}})
	for _, c := range []struct {
		origin string
		want   bool
	}{
		{"", true}, {"http://gonzbd.test", true}, {"https://GONZBD.test", true}, {"https://proxy.example", true},
		{"http://evil.example", false}, {"null", false}, {"http://gonzbd.test.evil.example", false}, {"file:///x", false},
		{"http://127.0.0.1:8080", false}, {"https://proxy.example.evil", false},
	} {
		r := httptest.NewRequest(http.MethodPost, "/mcp", http.NoBody)
		r.Host = "gonzbd.test"
		if c.origin != "" {
			r.Header.Set("Origin", c.origin)
		}
		if got := svc.OriginAllowed(r); got != c.want {
			t.Errorf("Origin %q: allowed = %v, want %v", c.origin, got, c.want)
		}
	}
}
