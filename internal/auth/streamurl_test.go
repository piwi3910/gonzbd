package auth

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/apikeys"
)

// streamEnv is an environment whose mux has the stream endpoints of a job.
func streamEnv(t *testing.T) (*env, *apikeys.Repo) {
	t.Helper()
	e, repo := newKeyEnv(t, Options{})
	mux := http.NewServeMux()
	e.svc.Routes(mux)
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	for _, p := range []string{"/api/v1/queue", "/api/v1/jobs/{id}/stream", "/api/v1/jobs/{id}/stream/file",
		"/api/v1/jobs/{id}/stream-link", "/api/v1/jobs/{id}/stream-playlist", "/api/v1/jobs/{id}/files"} {
		mux.Handle("GET "+p, ok)
	}
	mux.Handle("POST /api/v1/jobs/{id}/retry", ok)
	e.h = e.svc.Middleware(mux)
	return e, repo
}

func link(e *env, id, name string, mod func(url.Values)) string {
	exp, sig := e.svc.StreamSigner().Sign(id, name, time.Hour)
	v := url.Values{"name": {name}, "exp": {strconv.FormatInt(exp, 10)}, "sig": {sig}}
	if mod != nil {
		mod(v)
	}
	return "/api/v1/jobs/" + id + "/stream/file?" + v.Encode()
}

// TestStreamSignedURL: GONZBD-205. A signed link opens exactly its file of its job until it
// expires, with no cookie, key or header.
// Fails if: an expired, tampered or foreign link is accepted, a link opens another file, job
// or endpoint, a link allows a write, or a good link is refused.
func TestStreamSignedURL(t *testing.T) {
	e, _ := streamEnv(t)
	e.setup()
	get := func(target string) int { return e.do("GET", target, "").Code }

	if c := get(link(e, "j1", "a.mkv", nil)); c != 200 {
		t.Fatalf("a good link = %d", c)
	}
	if c := e.do("HEAD", link(e, "j1", "a.mkv", nil), "").Code; c != 200 {
		t.Fatalf("HEAD on a good link = %d", c)
	}
	// Tampered: the file, the expiry, the signature.
	good := link(e, "j1", "a.mkv", nil)
	if c := get(strings.Replace(good, "a.mkv", "b.mkv", 1)); c != 403 {
		t.Errorf("a link for another file = %d, want 403", c)
	}
	if c := get(link(e, "j1", "a.mkv", func(v url.Values) { v.Set("exp", strconv.FormatInt(time.Now().Add(24*365*time.Hour).Unix(), 10)) })); c != 403 {
		t.Errorf("a link with a later expiry = %d, want 403", c)
	}
	if c := get(link(e, "j1", "a.mkv", func(v url.Values) { v.Set("sig", v.Get("sig")[:len(v.Get("sig"))-2]+"AA") })); c != 403 {
		t.Errorf("a link with a changed signature = %d, want 403", c)
	}
	if c := get(link(e, "j1", "a.mkv", func(v url.Values) { v.Del("exp") })); c != 403 {
		t.Errorf("a link without expiry = %d, want 403", c)
	}
	// Wrong job: the same proof on another job's path.
	if c := get(strings.Replace(good, "/jobs/j1/", "/jobs/j2/", 1)); c != 403 {
		t.Errorf("a link used on another job = %d, want 403", c)
	}
	// Expired.
	e.now = e.now.Add(2 * time.Hour)
	w := e.do("GET", good, "")
	if w.Code != 403 || !strings.Contains(w.Body.String(), "expired") {
		t.Errorf("an expired link = %d %s, want 403 expired", w.Code, w.Body)
	}
	e.now = e.now.Add(-2 * time.Hour)
	// A link opens the file endpoint only, and only to read.
	for _, other := range []string{"/api/v1/jobs/j1/stream", "/api/v1/jobs/j1/files", "/api/v1/queue", "/api/v1/jobs/j1/stream-link"} {
		_, query, _ := strings.Cut(good, "?")
		if c := get(other + "?" + query); c != 401 {
			t.Errorf("the proof on %s = %d, want 401: it only opens the file", other, c)
		}
	}
	if c := e.do("POST", good, "").Code; c != 405 {
		t.Errorf("a link with POST = %d, want 405", c)
	}
	// Another instance's key does not verify ours.
	other := NewStreamSigner([]byte("another secret of 32 bytes......"), nil)
	exp, sig := other.Sign("j1", "a.mkv", time.Hour)
	if c := get("/api/v1/jobs/j1/stream/file?name=a.mkv&exp=" + strconv.FormatInt(exp, 10) + "&sig=" + sig); c != 403 {
		t.Errorf("a link signed with another secret = %d, want 403", c)
	}
	// The secret survives a restart: links stay valid.
	again := New(e.st, Options{Now: func() time.Time { return e.now }})
	if err := again.StreamSigner().Verify("j1", "a.mkv", exp0(good), sig0(good)); err != nil {
		t.Errorf("after a restart the link is %v", err)
	}
}

func exp0(l string) int64 {
	u, _ := url.Parse(l)
	n, _ := strconv.ParseInt(u.Query().Get("exp"), 10, 64)
	return n
}

func sig0(l string) string {
	u, _ := url.Parse(l)
	return u.Query().Get("sig")
}

// TestStreamScope: GONZBD-205. The stream scope of a token and of a key reaches the stream
// endpoints and nothing else.
// Fails if: a stream credential reads the queue, the files, makes a change or mints a token,
// or one is refused its own endpoints; or a viewer's or read credential cannot stream.
func TestStreamScope(t *testing.T) {
	e, repo := streamEnv(t)
	ck, csrf := e.setup()
	admin := actor{ck, csrf}
	st := e.makeToken(admin, "player", "stream")
	if st.Scope != "stream" || st.Effective != "stream" {
		t.Fatalf("a stream token is %+v", st.TokenInfo)
	}
	rd := e.makeToken(admin, "reader", "read")
	_, key, err := repo.CreateClient(t.Context(), "tv", apikeys.ScopeStream)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"/stream", "/stream/file?name=a.mkv", "/stream-link?name=a.mkv", "/stream-playlist?name=a.mkv"} {
		target := "/api/v1/jobs/j1" + p
		if c := e.bearerCall(st.Token, "GET", target); c != 200 {
			t.Errorf("stream token on %s = %d", p, c)
		}
		if c := e.do("GET", target, "", withBearer(key)).Code; c != 200 {
			t.Errorf("stream key on %s = %d", p, c)
		}
		if c := e.do("GET", target, "", withAPIKey(key)).Code; c != 200 {
			t.Errorf("stream key in X-Api-Key on %s = %d", p, c)
		}
		if c := e.bearerCall(rd.Token, "GET", target); c != 200 {
			t.Errorf("read token on %s = %d", p, c)
		}
	}
	for _, target := range []string{"/api/v1/queue", "/api/v1/jobs/j1/files", "/api/v1/jobs/j1/streamx", "/api/v1/users", "/api/v1/jobs/j1/stream/other"} {
		if c := e.bearerCall(st.Token, "GET", target); c != 403 {
			t.Errorf("stream token on %s = %d, want 403", target, c)
		}
		if c := e.do("GET", target, "", withBearer(key)).Code; c != 403 {
			t.Errorf("stream key on %s = %d, want 403", target, c)
		}
	}
	for _, m := range [][2]string{{"POST", "/api/v1/jobs/j1/retry"}, {"POST", "/api/v1/jobs"}, {"POST", "/api/v1/me/tokens"}, {"DELETE", "/api/v1/jobs/j1"}} {
		if c := e.bearerCall(st.Token, m[0], m[1]); c != 403 {
			t.Errorf("stream token %s %s = %d, want 403", m[0], m[1], c)
		}
		if c := e.do(m[0], m[1], "", withBearer(key)).Code; c != 403 {
			t.Errorf("stream key %s %s = %d, want 403", m[0], m[1], c)
		}
	}
	// A stream token of a viewer is fine too; a viewer may only make read tokens or lower.
	if RequiredScope("GET", "/api/v1/jobs/x/stream/file") != "stream" || RequiredScope("GET", "/api/v1/jobs/x/files") != "read" {
		t.Errorf("required scope: stream %q, files %q", RequiredScope("GET", "/api/v1/jobs/x/stream/file"), RequiredScope("GET", "/api/v1/jobs/x/files"))
	}
	if !KeysMayCall("GET", "/api/v1/jobs/x/stream/file") {
		t.Error("a key may not call the stream endpoint")
	}
}
