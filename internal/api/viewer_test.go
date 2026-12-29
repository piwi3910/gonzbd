package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/apikeys"
	"github.com/piwi3910/gonzo/internal/auth"
	"github.com/piwi3910/gonzo/internal/backup"
	"github.com/piwi3910/gonzo/internal/clientimport"
	"github.com/piwi3910/gonzo/internal/diagnose"
	"github.com/piwi3910/gonzo/internal/events"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/metrics"
	"github.com/piwi3910/gonzo/internal/sabimport"
	"github.com/piwi3910/gonzo/internal/servers"
	"github.com/piwi3910/gonzo/internal/store"
)

// viewerSelfService are the mutating routes a viewer may call: ending its own
// session and managing its own sign-in. Everything else must refuse a viewer.
var viewerSelfService = map[string]bool{
	"POST /api/v1/auth/logout":                   true,
	"POST /api/v1/auth/password":                 true,
	"POST /api/v1/auth/totp/enrol":               true,
	"POST /api/v1/auth/totp/confirm":             true,
	"POST /api/v1/auth/totp/disable":             true,
	"POST /api/v1/auth/passkeys/register/begin":  true,
	"POST /api/v1/auth/passkeys/register/finish": true,
	"DELETE /api/v1/auth/passkeys/{id}":          true,
	"DELETE /api/v1/sessions/{id}":               true,
	// A viewer's own API tokens (read tokens only; the handler enforces that).
	"POST /api/v1/me/tokens":        true,
	"DELETE /api/v1/me/tokens/{id}": true,
	// A viewer's plugin page reads through the bridge; the handler refuses it the operations that
	// change something (TestPluginBridgeRoles).
	"POST /api/v1/plugins/{id}/bridge": true,
}

// beforeSession are the routes that run before anyone is signed in.
var beforeSession = map[string]bool{
	"POST /api/v1/auth/setup":                 true,
	"POST /api/v1/auth/login":                 true,
	"POST /api/v1/auth/token":                 true,
	"POST /api/v1/auth/passkeys/login/begin":  true,
	"POST /api/v1/auth/passkeys/login/finish": true,
	"POST /api/v1/push/actions":               true, // the token of a notification button is the credential (GONZBD-239)
}

// realRoute is a route of the auth service, which runs for real in the test below.
func realRoute(p string) bool {
	return strings.Contains(p, "/api/v1/auth/") || strings.Contains(p, "/api/v1/users") || strings.Contains(p, "/api/v1/sessions") ||
		strings.Contains(p, "/api/v1/me/tokens") || strings.Contains(p, "/api/v1/tokens")
}

var wildcard = regexp.MustCompile(`\{[^}]*\}`)

func TestViewerReadOnly(t *testing.T) {
	// Fails if any mutating route (method other than GET and HEAD) registered
	// by the app lets a viewer through, or one of the secret-bearing reads
	// does, or if the role check is bypassed for admins.
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "v.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	authSvc := auth.New(st, auth.Options{})

	// Every route the app registers, as the openapi test collects them.
	rm := &recordingMux{}
	New(Options{Jobs: job.NewRepo(nil), Bus: events.NewBus(time.Second)}).Routes(rm)
	sabimport.New(sabimport.Options{}).Routes(rm)
	clientimport.NewHub(nil).Routes(rm) // GONZBD-336
	diagnose.New(diagnose.Options{}).Routes(rm)
	(&diagnose.Service{}).Routes(rm)
	servers.NewManager(servers.NewRepo(nil), servers.ManagerOptions{}).Routes(rm)
	(&metrics.Sampler{}).Routes(rm)
	(&apikeys.Handlers{}).Routes(rm)
	(&backup.Handler{}).Routes(rm)
	authSvc.Routes(rm)

	// Behind the middleware every route answers 200, except the auth routes,
	// which run for real.
	mux := http.NewServeMux()
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	authSvc.Routes(mux)
	var mutating, reads []string
	for _, p := range rm.patterns {
		if !strings.Contains(p, " /api/v1/") {
			continue // the key-authenticated SABnzbd API and the probes are not session routes
		}
		if !strings.HasPrefix(p, "GET ") && !strings.HasPrefix(p, "HEAD ") {
			mutating = append(mutating, p)
		} else {
			reads = append(reads, p)
		}
		if !realRoute(p) {
			mux.Handle(p, ok)
		}
	}
	if len(mutating) < 30 {
		t.Fatalf("only %d mutating routes recorded", len(mutating))
	}
	h := authSvc.Middleware(mux)

	do := func(method, path, body string, ck *http.Cookie, csrf string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Host, r.RemoteAddr = "gonzo.test", "192.0.2.1:5555"
		r.Header.Set("Origin", "http://gonzo.test")
		if ck != nil {
			r.AddCookie(ck)
			r.Header.Set(auth.CSRFHeader, csrf)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	session := func(w *httptest.ResponseRecorder) (*http.Cookie, string) {
		t.Helper()
		var s struct{ CSRFToken string }
		if w.Code != 200 {
			t.Fatalf("sign-in = %d %s", w.Code, w.Body)
		}
		_ = json.Unmarshal(w.Body.Bytes(), &s)
		for _, c := range w.Result().Cookies() {
			if c.Name == auth.CookieName {
				return c, s.CSRFToken
			}
		}
		t.Fatal("no cookie")
		return nil, ""
	}
	const pw = "correct horse battery"
	adminCk, adminCSRF := session(do("POST", "/api/v1/auth/setup", `{"username":"root","password":"`+pw+`"}`, nil, ""))
	if w := do("POST", "/api/v1/users", `{"username":"guest","password":"`+pw+`","role":"viewer"}`, adminCk, adminCSRF); w.Code != 201 {
		t.Fatalf("create viewer = %d %s", w.Code, w.Body)
	}
	viewerSession := func() (*http.Cookie, string) {
		return session(do("POST", "/api/v1/auth/login", `{"username":"guest","password":"`+pw+`"}`, nil, ""))
	}
	viewerCk, viewerCSRF := viewerSession()

	for _, p := range mutating {
		method, pattern, _ := strings.Cut(p, " ")
		path := wildcard.ReplaceAllString(pattern, "x")
		if beforeSession[p] {
			continue
		}
		if viewerSelfService[p] {
			// A viewer passes the role check here: whatever the handler says, it is not the refusal.
			ck, csrf := viewerSession()
			if w := do(method, path, `{}`, ck, csrf); w.Code == 403 && strings.Contains(w.Body.String(), "read-only") {
				t.Errorf("%s refused a viewer: %s", p, w.Body)
			}
			continue
		}
		w := do(method, path, `{}`, viewerCk, viewerCSRF)
		if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), "read-only") {
			t.Errorf("viewer on %s = %d %s, want 403 read-only", p, w.Code, w.Body)
		}
		// An admin is not stopped by the role check.
		if !realRoute(p) {
			if w := do(method, path, `{}`, adminCk, adminCSRF); w.Code != http.StatusOK {
				t.Errorf("admin on %s = %d %s", p, w.Code, w.Body)
			}
		}
	}
	// A viewer reads the screens but not the secrets.
	for _, p := range reads {
		_, pattern, _ := strings.Cut(p, " ")
		path := wildcard.ReplaceAllString(pattern, "x")
		secret := strings.HasPrefix(path, "/api/v1/users") || path == "/api/v1/tokens" || strings.HasPrefix(path, "/api/v1/apikeys") ||
			strings.HasPrefix(path, "/api/v1/backup") || strings.HasPrefix(path, "/api/v1/remote-sources") || strings.HasPrefix(path, "/api/v1/import/") || strings.HasPrefix(path, "/api/v1/debug/") ||
			path == "/api/v1/fs/dirs" || path == "/api/v1/settings/postprocess/passwords" ||
			strings.HasPrefix(path, "/api/v1/settings/postprocess/password-sources") ||
			strings.HasSuffix(path, "/password/reveal") || strings.HasSuffix(path, "/url/reveal")
		w := do("GET", path, "", viewerCk, viewerCSRF)
		if secret && w.Code != http.StatusForbidden {
			t.Errorf("viewer read of %s = %d, want 403", p, w.Code)
		}
		if !secret && w.Code == http.StatusForbidden {
			t.Errorf("viewer read of %s refused: %s", p, w.Body)
		}
	}
}
