package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// recorder is an http.RoundTripper that keeps every response body (except
// those of explicit secret-reveal endpoints) so a test can scan them.
type recorder struct {
	mu   sync.Mutex
	seen bytes.Buffer
}

func (r *recorder) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	if strings.HasSuffix(req.URL.Path, "/reveal") || strings.HasSuffix(req.URL.Path, "/api/v1/backup") ||
		strings.Contains(resp.Header.Get("Content-Type"), "event-stream") {
		return resp, nil
	}
	b, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	r.seen.WriteString(req.Method + " " + req.URL.Path + "\n")
	r.seen.Write(b)
	r.seen.WriteString("\n")
	for k, vs := range resp.Header {
		for _, v := range vs {
			r.seen.WriteString(k + ": " + v + "\n")
		}
	}
	r.mu.Unlock()
	resp.Body = io.NopCloser(bytes.NewReader(b))
	return resp, nil
}

func (r *recorder) String() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.seen.String()
}

// TestSecretRedactionAndAuth (GONZBD-86.1, 86.2 API side): secrets injected
// through serve (server password, API keys from the environment, URL tokens
// in submissions, SAB API keys in query and form) never appear in the logs or
// in any API response, except the explicit reveal endpoint, which needs a
// fresh session and the CSRF token. The keys API is masked by default.
// Fails if: a code path logs or returns a credential, the masked key shows
// more than its last four characters, or reveal works without CSRF.
func TestSecretRedactionAndAuth(t *testing.T) {
	const (
		nntpPassword = "fake-secret-for-tests-nntp-01"
		wrongPW      = "fake-secret-for-tests-wrong-02"
		mainKey      = "fake-secret-main-apikey-0003"
		nzbKey       = "fake-secret-nzb-apikey-0004"
		wrongKey     = "fake-secret-wrong-apikey-0005"
		urlKey       = "fake-secret-url-apikey-0006"
		urlToken     = "fake-secret-url-token-0007"  //nolint:gosec // fake test secret
		urlUserPW    = "fake-secret-url-userpw-0008" //nolint:gosec // fake test secret
	)
	secrets := []string{nntpPassword, wrongPW, mainKey, nzbKey, wrongKey, urlKey, urlToken, urlUserPW}

	rel := nntptest.GenerateRelease(86, nntptest.ReleaseSpec{
		Name: "Redact.Release", Files: []nntptest.FileSpec{{Name: "a.bin", Size: 200_000}}, ArticleSize: 100_000,
	})
	news := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Username: "u", Password: nntpPassword})
	// An indexer that fails: its URL (with credentials) lands in log lines
	// and job records.
	indexer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer indexer.Close()

	r := startServe(t, "GONZBD_API_KEY="+mainKey, "GONZBD_NZB_KEY="+nzbKey, "GONZBD_URL_FETCH_ALLOW_PRIVATE=true", "GONZBD_LOG_LEVEL=debug")
	waitFor(t, "ready", 10*time.Second, func() bool { return probe(r.addr, "ready") == http.StatusOK })
	rec := &recorder{}
	jar, _ := cookiejar.New(nil)
	c := &client{t: t, base: "http://" + r.addr, hc: &http.Client{Jar: jar, Timeout: 15 * time.Second, Transport: rec}}
	if code := c.json("POST", "/api/v1/auth/setup", map[string]string{"username": "admin", "password": "correct horse"}, nil); code >= 300 {
		t.Fatalf("setup = %d", code)
	}
	c.refreshCSRF()

	host, portStr, _ := net.SplitHostPort(news.Addr())
	port, _ := strconv.Atoi(portStr)
	body := map[string]any{"name": "redact", "host": host, "port": port, "username": "u", "password": nntpPassword,
		"max_conns": 1, "pipeline_depth": 1, "enabled": true, "role": "primary"}
	if code := c.json("POST", "/api/v1/servers", body, nil); code >= 300 {
		t.Fatalf("create server = %d", code)
	}
	// Server tests with a wrong password and with an unreachable host: the
	// error text is returned and logged.
	body["password"] = wrongPW
	c.json("POST", "/api/v1/servers/test", body, nil)
	body["port"], body["password"] = 1, wrongPW
	c.json("POST", "/api/v1/servers/test", body, nil)
	// The servers API never returns the stored password.
	var list []map[string]any
	c.do("GET", "/api/v1/servers", "", nil, &list)
	if len(list) != 1 || list[0]["password"] == nntpPassword || list[0]["password"] == "" {
		t.Errorf("servers API password field = %v, want a mask", list)
	}

	// URL submissions with credentials: by upload API and by the SAB API.
	fetch := indexer.URL + "/getnzb?apikey=" + urlKey + "&token=" + urlToken
	userinfo := strings.Replace(indexer.URL, "http://", "http://indexer:"+urlUserPW+"@", 1) + "/x.nzb?id=1"
	for _, u := range []string{fetch, userinfo} {
		var mp bytes.Buffer
		w := multipart.NewWriter(&mp)
		_ = w.WriteField("url", u)
		_ = w.Close()
		c.do("POST", "/api/v1/jobs", w.FormDataContentType(), &mp, nil)
	}
	q := url.Values{"mode": {"addurl"}, "name": {indexer.URL + "/sab?apikey=" + urlKey + "&token=" + urlToken}, "apikey": {nzbKey}, "output": {"json"}}
	mustGet(t, c, "/sabnzbd/api?"+q.Encode())

	// SAB API with the key in the query, in a form, and a wrong key.
	mustGet(t, c, "/sabnzbd/api?mode=queue&output=json&apikey="+mainKey)
	mustGet(t, c, "/sabnzbd/api?mode=queue&output=json&apikey="+wrongKey)
	form := url.Values{"mode": {"history"}, "output": {"json"}, "apikey": {mainKey}}
	resp, err := c.hc.PostForm(c.base+"/sabnzbd/api", form)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	form.Set("apikey", wrongKey)
	if resp, err = c.hc.PostForm(c.base+"/api", form); err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	// The NZB-only key cannot read the queue (an error that mentions keys).
	mustGet(t, c, "/sabnzbd/api?mode=queue&output=json&apikey="+nzbKey)
	// Real downloads and the status APIs.
	id := submitNZB(c, "Redact.Release", rel.NZB)
	waitTerminal(t, c, id)
	c.do("GET", "/api/v1/status", "", nil, nil)
	c.do("GET", "/api/v1/history", "", nil, nil)

	// Keys API: masked by default.
	var keys struct {
		Keys []struct {
			Scope, Masked string
		} `json:"keys"`
	}
	if code := c.do("GET", "/api/v1/apikeys", "", nil, &keys); code != http.StatusOK || len(keys.Keys) != 2 {
		t.Fatalf("GET /api/v1/apikeys = %d %+v", code, keys)
	}
	for _, k := range keys.Keys {
		want := map[string]string{"main": mainKey, "nzb": nzbKey}[k.Scope]
		if want == "" || k.Masked != "****"+want[len(want)-4:] {
			t.Errorf("key %q masked as %q", k.Scope, k.Masked)
		}
	}
	// Reveal needs the CSRF token even though it is a GET.
	c.csrf = ""
	if code := c.do("GET", "/api/v1/apikeys/main/reveal", "", nil, nil); code != http.StatusForbidden {
		t.Errorf("reveal without CSRF = %d, want 403", code)
	}
	c.refreshCSRF() // the session endpoint hands the token out
	var rev struct {
		Key string `json:"key"`
	}
	if code := c.do("GET", "/api/v1/apikeys/main/reveal", "", nil, &rev); code != http.StatusOK || rev.Key != mainKey {
		t.Errorf("reveal = %d %q, want the main key", code, rev.Key)
	}
	if code := c.do("GET", "/api/v1/apikeys/other/reveal", "", nil, nil); code != http.StatusNotFound {
		t.Errorf("reveal of an unknown scope = %d, want 404", code)
	}
	// Regenerate replaces the key and answers masked.
	var regen struct {
		Masked string `json:"masked"`
	}
	if code := c.json("POST", "/api/v1/apikeys/nzb/regenerate", nil, &regen); code != http.StatusOK || !strings.HasPrefix(regen.Masked, "****") || len(regen.Masked) != 8 {
		t.Errorf("regenerate = %d %+v", code, regen)
	}
	if got := sabGet(t, r.addr, url.Values{"mode": {"queue"}, "apikey": {nzbKey}, "output": {"json"}}); got["status"] != false {
		t.Errorf("the replaced NZB key still works: %v", got)
	}

	// Every backup carries its secrets, sealed with the backup key, and says so.
	var m struct {
		ContainsSecrets bool `json:"contains_secrets"`
	}
	resp, err = c.hc.Do(mustReq(t, c, "POST", "/api/v1/backup"))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || resp.Header.Get("X-Gonzbd-Backup-Contains-Secrets") != "false" || resp.Header.Get("X-Gonzbd-Backup-Secrets") != "encrypted" {
		t.Errorf("backup = %d, secrets header %q", resp.StatusCode, resp.Header.Get("X-Gonzbd-Backup-Contains-Secrets"))
	}
	_ = resp.Body.Close()
	_ = m

	time.Sleep(300 * time.Millisecond) // let the fetch failures be logged
	logs := r.logs.String()
	seen := rec.String()
	for _, s := range secrets {
		if strings.Contains(logs, s) {
			t.Errorf("secret %q appears in the logs: %s", s, lineWith(logs, s))
		}
		if strings.Contains(seen, s) {
			t.Errorf("secret %q appears in an API response", s)
		}
	}
	if !strings.Contains(logs, "fetching NZB failed") {
		t.Errorf("the failing fetch was never logged; the scan proved little:\n%s", logs)
	}
	if !strings.Contains(logs, "REDACTED") {
		t.Error("logs show no REDACTED marker: the request log or the URL redaction did not run")
	}
}

func mustGet(t *testing.T, c *client, path string) {
	t.Helper()
	resp, err := c.hc.Get(c.base + path)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
}

func mustReq(t *testing.T, c *client, method, path string) *http.Request {
	t.Helper()
	req, err := http.NewRequest(method, c.base+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", c.base)
	req.Header.Set("X-CSRF-Token", c.csrf)
	return req
}

// loginAs posts a login with forwarded headers and returns the response.
func loginAs(t *testing.T, addr, xff, proto, password string) *http.Response {
	t.Helper()
	return loginUser(t, addr, "admin", xff, proto, password)
}

func loginUser(t *testing.T, addr, user, xff, proto, password string) *http.Response {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"username": user, "password": password})
	req, err := http.NewRequest("POST", "http://"+addr+"/api/v1/auth/login", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://"+addr)
	if xff != "" {
		req.Header.Set("X-Forwarded-For", xff)
	}
	if proto != "" {
		req.Header.Set("X-Forwarded-Proto", proto)
	}
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	return resp
}

func sessionCookieSecure(resp *http.Response) (found, secure bool) {
	for _, c := range resp.Cookies() {
		if c.Name == "gonzbd_session" && c.Value != "" {
			return true, c.Secure
		}
	}
	return false, false
}

// TestTrustedProxies (GONZBD-87.1): X-Forwarded-For and X-Forwarded-Proto are
// believed only from peers in trusted_proxies. The client address feeds the
// request log and the login rate limit; the forwarded scheme decides whether
// the session cookie is Secure.
// Fails if: a client can dodge the login limit or forge its logged address by
// sending X-Forwarded-For to an untrusted server, or if a trusted proxy's
// headers are ignored, or a forged left-most entry is believed.
func TestTrustedProxies(t *testing.T) {
	setup := func(t *testing.T, r *running) {
		t.Helper()
		waitFor(t, "ready", 10*time.Second, func() bool { return probe(r.addr, "ready") == http.StatusOK })
		c := &client{t: t, base: "http://" + r.addr, hc: &http.Client{Timeout: 10 * time.Second}}
		if code := c.json("POST", "/api/v1/auth/setup", map[string]string{"username": "admin", "password": "correct horse"}, nil); code >= 300 {
			t.Fatalf("setup = %d", code)
		}
	}

	t.Run("untrusted", func(t *testing.T) {
		r := startServe(t)
		setup(t, r)
		resp := loginAs(t, r.addr, "203.0.113.50", "https", "correct horse")
		if found, secure := sessionCookieSecure(resp); !found || secure {
			t.Errorf("untrusted X-Forwarded-Proto: cookie found=%v secure=%v, want a non-Secure cookie", found, secure)
		}
		for i := 0; i < 5; i++ {
			if code := loginAs(t, r.addr, "203.0.113."+strconv.Itoa(i+1), "", "wrong password").StatusCode; code != http.StatusUnauthorized {
				t.Fatalf("failed login %d = %d, want 401", i, code)
			}
		}
		// A new forwarded address does not give a fresh allowance.
		if code := loginAs(t, r.addr, "198.51.100.77", "", "wrong password").StatusCode; code != http.StatusTooManyRequests {
			t.Errorf("login with a spoofed X-Forwarded-For after 5 failures = %d, want 429", code)
		}
		logs := r.logs.String()
		if strings.Contains(logs, `"client":"203.0.113.`) || strings.Contains(logs, `"client":"198.51.100.`) {
			t.Errorf("an untrusted X-Forwarded-For reached the request log:\n%s", logs)
		}
		if !strings.Contains(logs, `"client":"127.0.0.1"`) {
			t.Errorf("request log lacks the peer address:\n%s", logs)
		}
	})

	t.Run("trusted", func(t *testing.T) {
		r := startServe(t, "GONZBD_TRUSTED_PROXIES=127.0.0.0/8, ::1")
		setup(t, r)
		resp := loginAs(t, r.addr, "203.0.113.50", "https", "correct horse")
		if found, secure := sessionCookieSecure(resp); !found || !secure {
			t.Errorf("trusted X-Forwarded-Proto https: cookie found=%v secure=%v, want a Secure cookie", found, secure)
		}
		resp = loginAs(t, r.addr, "203.0.113.50", "http", "correct horse")
		if found, secure := sessionCookieSecure(resp); !found || secure {
			t.Errorf("trusted X-Forwarded-Proto http: cookie found=%v secure=%v, want a non-Secure cookie", found, secure)
		}
		// The limit is per forwarded client. A forged left-most entry is
		// not believed: the proxy appended the real client on the right.
		for i := 0; i < 5; i++ {
			// Another name than the account tested below: the address limit alone is under test.
			if code := loginUser(t, r.addr, "nobody", "198.51.100.99, 203.0.113.1", "", "wrong password").StatusCode; code != http.StatusUnauthorized {
				t.Fatalf("failed login %d = %d, want 401", i, code)
			}
		}
		if code := loginAs(t, r.addr, "198.51.100.1, 203.0.113.1", "", "correct horse").StatusCode; code != http.StatusTooManyRequests {
			t.Errorf("blocked client 203.0.113.1 behind a forged entry = %d, want 429", code)
		}
		if code := loginAs(t, r.addr, "203.0.113.2", "", "correct horse").StatusCode; code != http.StatusOK {
			t.Errorf("another client behind the proxy = %d, want 200", code)
		}
		logs := r.logs.String()
		if !strings.Contains(logs, `"client":"203.0.113.1"`) || strings.Contains(logs, `"client":"198.51.100.99"`) {
			t.Errorf("request log client addresses wrong:\n%s", logs)
		}
	})
}

// TestServeUnderBasePath (GONZBD-87.2): with base_url=/gonzbd the UI, the
// session API, the SABnzbd API and the event stream are all served below the
// prefix, the session cookie is scoped to it, and the probes answer both
// below and at the root.
// Fails if: any of them 404s under the prefix, or answers without it.
func TestServeUnderBasePath(t *testing.T) {
	r := startServe(t, "GONZBD_BASE_URL=/gonzbd", "GONZBD_API_KEY="+testMainKey)
	waitFor(t, "ready", 10*time.Second, func() bool { return probe(r.addr, "ready") == http.StatusOK })
	root := "http://" + r.addr
	get := func(c *http.Client, path string) (int, string) {
		t.Helper()
		resp, err := c.Get(root + path)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
		return resp.StatusCode, string(b)
	}
	plain := &http.Client{Timeout: 10 * time.Second}
	if code, _ := get(plain, "/gonzbd/healthz/ready"); code != http.StatusOK {
		t.Errorf("/gonzbd/healthz/ready = %d", code)
	}
	// The embedded UI (a not-built notice in a bare checkout, 503) answers
	// at the prefix and its client-side routes.
	for _, p := range []string{"/gonzbd/", "/gonzbd/queue/1", "/gonzbd/index.html"} {
		if code, _ := get(plain, p); code != http.StatusOK && code != http.StatusServiceUnavailable {
			t.Errorf("UI path %s = %d, want 200 (or 503 when the frontend is not built)", p, code)
		}
	}
	if code, _ := get(plain, "/gonzbd/api/v1/auth/session"); code != http.StatusOK {
		t.Errorf("session API under the prefix = %d", code)
	}
	if code, _ := get(plain, "/api/v1/auth/session"); code == http.StatusOK {
		t.Error("the session API also answers without the prefix")
	}

	jar, _ := cookiejar.New(nil)
	c := &client{t: t, base: root + "/gonzbd", hc: &http.Client{Jar: jar, Timeout: 10 * time.Second}}
	c.base = root // Origin must be the bare origin
	post := func(path string, in any, out any) int {
		return c.json("POST", "/gonzbd"+path, in, out)
	}
	if code := post("/api/v1/auth/setup", map[string]string{"username": "admin", "password": "correct horse"}, nil); code >= 300 {
		t.Fatalf("setup under the prefix = %d", code)
	}
	u, _ := url.Parse(root + "/gonzbd/")
	var cookiePath string
	for _, ck := range jar.Cookies(u) {
		if ck.Name == "gonzbd_session" {
			cookiePath = "ok"
		}
	}
	if cookiePath == "" {
		t.Error("the session cookie is not sent under the prefix")
	}
	if other, _ := url.Parse(root + "/other/"); len(jar.Cookies(other)) != 0 {
		t.Error("the session cookie is sent outside the base path")
	}
	var sess struct {
		CSRFToken string `json:"csrfToken"`
	}
	c.do("GET", "/gonzbd/api/v1/auth/session", "", nil, &sess)
	c.csrf = sess.CSRFToken
	if code := c.do("GET", "/gonzbd/api/v1/queue", "", nil, nil); code != http.StatusOK {
		t.Errorf("queue under the prefix = %d", code)
	}
	if code := c.do("GET", "/api/v1/queue", "", nil, nil); code == http.StatusOK {
		t.Error("the queue API also answers without the prefix")
	}
	// SABnzbd API under the prefix, both paths.
	for _, p := range []string{"/gonzbd/sabnzbd/api", "/gonzbd/api"} {
		code, body := get(plain, p+"?mode=version&output=json&apikey="+testMainKey)
		if code != http.StatusOK || !strings.Contains(body, "version") {
			t.Errorf("SAB %s = %d %q", p, code, body)
		}
	}
	// SSE under the prefix: the hello event arrives.
	req, _ := http.NewRequest("GET", root+"/gonzbd/api/v1/events", nil)
	resp, err := c.hc.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("events under the prefix = %d %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	line, err := bufio.NewReader(resp.Body).ReadString('\n')
	if err != nil || !strings.HasPrefix(line, "event: hello") {
		t.Errorf("first event line = %q, %v", line, err)
	}
}

// lineWith returns the first line of text containing sub.
func lineWith(text, sub string) string {
	for _, l := range strings.Split(text, "\n") {
		if strings.Contains(l, sub) {
			return l
		}
	}
	return ""
}
