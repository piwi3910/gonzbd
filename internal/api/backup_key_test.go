package api

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/auth"
	"github.com/piwi3910/gonzo/internal/backup"
)

// TestBackupKeyWhileSignedIn: the backup key is shown to an admin for as long
// as the session is signed in, with no password asked again; without the
// session's CSRF token, as a viewer, with a bearer token or API key, or with
// no session, the answer is a refusal that holds no key. A backup made with
// it names its id, the key id is in the settings, the key is in no log line,
// and a pasted key restores a backup of another instance.
// Fails if the key is refused to a signed-in admin (also one who signed in
// hours ago) or returned without the CSRF token, to a viewer or to a token,
// the key or id is logged, the settings carry the key itself, or the restore
// refuses the right key or accepts a wrong one.
func TestBackupKeyWhileSignedIn(t *testing.T) {
	var logs bytes.Buffer
	var authSvc *auth.Service
	var skew time.Duration
	e, _, _ := newPanesEnv(t, func(o *Options) {
		o.Logger = slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
		authSvc = auth.New(o.Store, auth.Options{Now: func() time.Time { return time.Now().Add(skew) }})
		o.RevealGuard = authSvc.RequireSession
	})
	key, err := backup.LoadOrCreateKey(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "backups")
	svc, err := backup.NewService(backup.ServiceOptions{Store: e.st, Dir: dir, DefaultDir: dir, TempDir: t.TempDir(), Key: key})
	if err != nil {
		t.Fatal(err)
	}
	e.api.backups = svc
	authSvc.Routes(e.mux)
	h := authSvc.Middleware(e.mux)

	var bearer string
	do := func(method, path, body string, ck *http.Cookie, csrf string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Host, r.RemoteAddr = "gonzo.test", "192.0.2.1:5555"
		r.Header.Set("Origin", "http://gonzo.test")
		if bearer != "" {
			r.Header.Set("Authorization", "Bearer "+bearer)
		} else if ck != nil {
			r.AddCookie(ck)
			if csrf != "" {
				r.Header.Set(auth.CSRFHeader, csrf)
			}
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
	const pw = "fake correct horse battery"
	ck, csrf := session(do("POST", "/api/v1/auth/setup", `{"username":"root","password":"`+pw+`"}`, nil, ""))
	if w := do("POST", "/api/v1/users", `{"username":"guest","password":"`+pw+`","role":"viewer"}`, ck, csrf); w.Code != 201 {
		t.Fatalf("create viewer = %d %s", w.Code, w.Body)
	}
	vck, vcsrf := session(do("POST", "/api/v1/auth/login", `{"username":"guest","password":"`+pw+`"}`, nil, ""))

	hexKey := backup.FormatKey(key)
	const path = "/api/v1/backups/key"
	for name, c := range map[string]struct {
		body string
		ck   *http.Cookie
		csrf string
		want int
	}{
		"no csrf token":    {``, ck, "", 403},
		"wrong csrf token": {``, ck, "wrong", 403},
		"viewer":           {``, vck, vcsrf, 403},
		"no session":       {``, nil, "", 401},
		"signed in":        {``, ck, csrf, 200},
		"old body ignored": {`{"password":"fake wrong password","totp":"000000"}`, ck, csrf, 200},
	} {
		w := do("POST", path, c.body, c.ck, c.csrf)
		if w.Code != c.want {
			t.Errorf("%s: %d %s, want %d", name, w.Code, w.Body, c.want)
		}
		if c.want != 200 && strings.Contains(w.Body.String(), hexKey) {
			t.Errorf("%s: the refusal holds the key", name)
		}
	}
	// A bearer token, whatever its scope, never gets the key.
	var tok struct {
		Token string `json:"token"`
	}
	w := do("POST", "/api/v1/me/tokens", `{"name":"ops","scope":"admin"}`, ck, csrf)
	if w.Code != 201 || json.Unmarshal(w.Body.Bytes(), &tok) != nil || tok.Token == "" {
		t.Fatalf("create token = %d %s", w.Code, w.Body)
	}
	bearer = tok.Token
	if w := do("POST", path, ``, nil, ""); w.Code < 400 || strings.Contains(w.Body.String(), hexKey) {
		t.Errorf("admin token = %d %s, want a refusal without the key", w.Code, w.Body)
	}
	bearer = ""
	// Signed in hours ago: the key is still shown.
	skew = 3 * time.Hour
	var got struct {
		KeyID string `json:"key_id"`
		Key   string `json:"key"`
	}
	w = do("POST", path, ``, ck, csrf)
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	if w.Code != 200 || got.Key != hexKey || got.KeyID != backup.KeyID(key) || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("key answer after 3 h = %d %+v, cache %q", w.Code, got, w.Header().Get("Cache-Control"))
	}
	skew = 0

	// The settings name the key, never carry it; a backup on request names it too.
	w = do("GET", "/api/v1/settings/backup", "", ck, csrf)
	if !strings.Contains(w.Body.String(), `"key_id":"`+backup.KeyID(key)+`"`) || strings.Contains(w.Body.String(), hexKey) || strings.Contains(w.Body.String(), "include_secrets") {
		t.Errorf("settings = %s", w.Body)
	}
	var made struct {
		Name, Secrets, Sealing string
		KeyID                  string `json:"key_id"`
	}
	w = do("POST", "/api/v1/backups", "", ck, csrf)
	_ = json.Unmarshal(w.Body.Bytes(), &made)
	if w.Code != 201 || made.Secrets != "encrypted" || made.Sealing != "key" || made.KeyID != backup.KeyID(key) {
		t.Fatalf("backup on request = %d %s", w.Code, w.Body)
	}
	// A passphrase on request: sealed with it, and it must be long enough.
	if w := do("POST", "/api/v1/backups", `{"passphrase":"short"}`, ck, csrf); w.Code != 400 {
		t.Errorf("short passphrase = %d", w.Code)
	}
	w = do("POST", "/api/v1/backups", `{"passphrase":"fake api passphrase"}`, ck, csrf)
	var byPhrase struct{ Name, Sealing string }
	_ = json.Unmarshal(w.Body.Bytes(), &byPhrase)
	if w.Code != 201 || byPhrase.Sealing != "passphrase" {
		t.Fatalf("passphrase backup = %d %s", w.Code, w.Body)
	}

	// A restore: a malformed or wrong key is a field error, a backup made by
	// this instance opens with none.
	if w := do("POST", "/api/v1/backups/"+made.Name+"/restore", `{"dry_run":true,"key":"nonsense"}`, ck, csrf); w.Code != 400 || !strings.Contains(w.Body.String(), `"key"`) {
		t.Errorf("malformed key = %d %s", w.Code, w.Body)
	}
	if w := do("POST", "/api/v1/backups/"+made.Name+"/restore", `{"dry_run":true,"key":"`+strings.Repeat("ab", 32)+`"}`, ck, csrf); w.Code != 400 || !strings.Contains(w.Body.String(), "wrong backup key") {
		t.Errorf("wrong key = %d %s", w.Code, w.Body)
	}
	w = do("POST", "/api/v1/backups/"+made.Name+"/restore", `{"dry_run":true}`, ck, csrf)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"secrets_open":true`) {
		t.Errorf("dry run on the same instance = %d %s", w.Code, w.Body)
	}
	if w := do("POST", "/api/v1/backups/"+made.Name+"/restore", `{"dry_run":true,"key":" `+strings.ToUpper(hexKey)+` "}`, ck, csrf); w.Code != 200 {
		t.Errorf("the right key, pasted in capitals = %d %s", w.Code, w.Body)
	}

	if strings.Contains(logs.String(), hexKey) || strings.Contains(logs.String(), "fake api passphrase") {
		t.Error("the key or a passphrase was logged")
	}
}
