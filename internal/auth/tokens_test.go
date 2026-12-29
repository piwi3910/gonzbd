package auth

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/apikeys"
)

type tokenReply struct {
	TokenInfo
	Token string `json:"token"`
}

func (e *env) makeToken(a actor, name, scope string) tokenReply {
	e.t.Helper()
	c, out := e.call(a, "POST", "/api/v1/me/tokens", `{"name":"`+name+`","scope":"`+scope+`"}`)
	if c != http.StatusCreated {
		e.t.Fatalf("create token %s = %d %s", name, c, out)
	}
	var tr tokenReply
	if err := json.Unmarshal([]byte(out), &tr); err != nil {
		e.t.Fatal(err)
	}
	return tr
}

func withBearer(tok string) reqOpt {
	return func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+tok) }
}

func withAPIKey(k string) reqOpt { return func(r *http.Request) { r.Header.Set(APIKeyHeader, k) } }

// bearerCall sends a request with only a token: no cookie, no Origin, no CSRF header.
func (e *env) bearerCall(tok, method, target string) int {
	e.t.Helper()
	return e.do(method, target, "", withBearer(tok)).Code
}

func TestPersonalTokens(t *testing.T) {
	// Fails if a token is not shown once, is stored in the clear, skips the scope, still works
	// after revoking, needs CSRF, is accepted in the query string, or lists its secret.
	e := newEnv(t, Options{Keys: nil})
	ck, csrf := e.setup()
	admin := actor{ck, csrf}

	rw := e.makeToken(admin, "ci", "write")
	if !strings.HasPrefix(rw.Token, TokenPrefix) || len(rw.Token) < 40 || !strings.HasPrefix(rw.Token, rw.Prefix) || rw.Prefix == rw.Token {
		t.Fatalf("token %q prefix %q", rw.Token, rw.Prefix)
	}
	if rw.Scope != "write" || rw.Effective != "write" || rw.Username != "admin" || rw.LastUsedAt != nil {
		t.Fatalf("created = %+v", rw.TokenInfo)
	}
	// Only the hash is stored.
	var n int
	if err := e.st.Read().QueryRow(`SELECT COUNT(*) FROM api_tokens WHERE token_hash = ? OR prefix = ?`, rw.Token, rw.Token).Scan(&n); err != nil || n != 0 {
		t.Fatalf("secret stored in the clear: %d %v", n, err)
	}
	// The list never has the secret.
	c, out := e.call(admin, "GET", "/api/v1/me/tokens", "")
	if c != 200 || strings.Contains(out, rw.Token) || !strings.Contains(out, rw.Prefix) {
		t.Fatalf("list = %d %s", c, out)
	}
	// Names are unique per user.
	if c, _ := e.call(admin, "POST", "/api/v1/me/tokens", `{"name":"CI","scope":"read"}`); c != http.StatusConflict {
		t.Fatalf("duplicate name = %d", c)
	}
	for _, bad := range []string{`{"name":"","scope":"read"}`, `{"name":"x","scope":"root"}`, `{"name":"x","scope":"read","expiresAt":"2001-01-01T00:00:00Z"}`} {
		if c, _ := e.call(admin, "POST", "/api/v1/me/tokens", bad); c != http.StatusBadRequest {
			t.Fatalf("%s = %d", bad, c)
		}
	}

	// A bearer token needs no cookie, no Origin and no CSRF header.
	if c := e.bearerCall(rw.Token, "GET", "/api/v1/queue"); c != 200 {
		t.Fatalf("bearer read = %d", c)
	}
	if c := e.bearerCall(rw.Token, "POST", "/api/v1/jobs"); c != 200 {
		t.Fatalf("bearer write = %d", c)
	}
	// A cookie session still needs CSRF.
	if w := e.do("POST", "/api/v1/jobs", "", withCookie(ck), withOrigin(sameOrigin)); w.Code != 403 {
		t.Fatalf("cookie without CSRF = %d", w.Code)
	}
	// Never in the query string, and a wrong token is 401 with a challenge.
	if c := e.do("GET", "/api/v1/queue?token="+rw.Token, "").Code; c != 401 {
		t.Fatalf("token in the query = %d", c)
	}
	if c := e.do("GET", "/api/v1/queue?apikey="+rw.Token, "").Code; c != 401 {
		t.Fatalf("token as apikey = %d", c)
	}
	w := e.do("GET", "/api/v1/queue", "", withBearer(TokenPrefix+"nope"))
	if w.Code != 401 || w.Header().Get("WWW-Authenticate") == "" {
		t.Fatalf("wrong token = %d %v", w.Code, w.Header())
	}
	// A token is not accepted in X-Api-Key (that header is for per-app keys).
	if c := e.do("GET", "/api/v1/queue", "", withAPIKey(rw.Token)).Code; c != 401 {
		t.Fatalf("token in X-Api-Key = %d", c)
	}
	// A token cannot make tokens, with or without CSRF-looking headers.
	w = e.do("POST", "/api/v1/me/tokens", `{"name":"child","scope":"read"}`, withBearer(rw.Token))
	if w.Code != 403 || !strings.Contains(w.Body.String(), "session") {
		t.Fatalf("a token makes a token = %d %s", w.Code, w.Body)
	}
	// Its use is recorded once a minute: last used and the address.
	_, out = e.call(admin, "GET", "/api/v1/me/tokens", "")
	var list struct{ Tokens []TokenInfo }
	_ = json.Unmarshal([]byte(out), &list)
	if len(list.Tokens) != 1 || list.Tokens[0].LastUsedAt == nil || list.Tokens[0].LastIP != "192.0.2.1" {
		t.Fatalf("last use = %+v", list.Tokens)
	}

	// Revoking ends it at once.
	if c, _ := e.call(admin, "DELETE", "/api/v1/me/tokens/"+rw.ID, ""); c != 204 {
		t.Fatalf("revoke = %d", c)
	}
	if c := e.bearerCall(rw.Token, "GET", "/api/v1/queue"); c != 401 {
		t.Fatalf("revoked token = %d", c)
	}
	if c, _ := e.call(admin, "DELETE", "/api/v1/me/tokens/"+rw.ID, ""); c != 404 {
		t.Fatalf("revoke twice = %d", c)
	}
}

func TestTokenExpiryAndDeletedUser(t *testing.T) {
	// Fails if an expired token still works, or a token outlives its user.
	e := newEnv(t, Options{})
	ck, csrf := e.setup()
	admin := actor{ck, csrf}
	exp := e.now.Add(time.Hour).Format(time.RFC3339)
	c, out := e.call(admin, "POST", "/api/v1/me/tokens", `{"name":"short","scope":"read","expiresAt":"`+exp+`"}`)
	if c != 201 {
		t.Fatalf("create = %d %s", c, out)
	}
	var short tokenReply
	_ = json.Unmarshal([]byte(out), &short)
	if short.ExpiresAt == nil || short.Expired {
		t.Fatalf("created = %+v", short.TokenInfo)
	}
	if code := e.bearerCall(short.Token, "GET", "/api/v1/queue"); code != 200 {
		t.Fatalf("before expiry = %d", code)
	}
	e.now = e.now.Add(2 * time.Hour)
	w := e.do("GET", "/api/v1/queue", "", withBearer(short.Token))
	if w.Code != 401 || !strings.Contains(w.Body.String(), "expired") {
		t.Fatalf("after expiry = %d %s", w.Code, w.Body)
	}

	// A second admin's token stops with the user.
	e.now = e.now.Add(-2 * time.Hour)
	other := e.addUser(admin, "robot", "admin")
	tr := e.makeToken(other, "bot", "admin")
	if code := e.bearerCall(tr.Token, "GET", "/api/v1/queue"); code != 200 {
		t.Fatalf("other's token = %d", code)
	}
	_, out = e.call(admin, "GET", "/api/v1/users", "")
	var users struct{ Users []UserInfo }
	_ = json.Unmarshal([]byte(out), &users)
	for _, u := range users.Users {
		if u.Username == "robot" {
			if c, _ := e.call(admin, "DELETE", "/api/v1/users/"+itoa(u.ID), ""); c != 200 {
				t.Fatalf("delete user = %d", c)
			}
		}
	}
	if code := e.bearerCall(tr.Token, "GET", "/api/v1/queue"); code != 401 {
		t.Fatalf("deleted user's token = %d", code)
	}
}

func TestTokenScopeNeverExceedsRole(t *testing.T) {
	// Fails if a token can do more than its scope, or more than its user's role: the effective
	// permission is the lower of the two, looked up on every request.
	e := newEnv(t, Options{})
	ck, csrf := e.setup()
	admin := actor{ck, csrf}
	viewer := e.addUser(admin, "lhams", "viewer")

	// A viewer makes read tokens only, and sees only its own.
	for _, scope := range []string{"write", "admin"} {
		if c, _ := e.call(viewer, "POST", "/api/v1/me/tokens", `{"name":"x","scope":"`+scope+`"}`); c != 403 {
			t.Fatalf("viewer makes a %s token = %d", scope, c)
		}
	}
	vt := e.makeToken(viewer, "dash", "read")
	at := e.makeToken(admin, "root", "admin")
	wt := e.makeToken(admin, "ops", "write")
	rt := e.makeToken(admin, "look", "read")

	const anyAllowed = -1 // the handler's own answer to an empty body, not a refusal
	type call struct{ method, path string }
	read := call{"GET", "/api/v1/queue"}
	secretRead := call{"GET", "/api/v1/users"}
	opWrite := call{"POST", "/api/v1/jobs"}
	setWrite := call{"PUT", "/api/v1/settings/general"}
	accountWrite := call{"POST", "/api/v1/users"}
	cases := []struct {
		who  string
		tok  string
		call call
		want int
	}{
		{"read token reads", rt.Token, read, 200},
		{"read token cannot read secrets", rt.Token, secretRead, 403},
		{"read token cannot write", rt.Token, opWrite, 403},
		{"write token reads", wt.Token, read, 200},
		{"write token cannot read secrets", wt.Token, secretRead, 403},
		{"write token operates", wt.Token, opWrite, 200},
		{"write token cannot change settings", wt.Token, setWrite, 403},
		{"write token cannot manage users", wt.Token, accountWrite, 403},
		{"admin token reads secrets", at.Token, secretRead, 200},
		{"admin token changes settings", at.Token, setWrite, 200},
		{"admin token manages users", at.Token, accountWrite, anyAllowed},
		{"viewer's token reads", vt.Token, read, 200},
		{"viewer's token cannot read secrets", vt.Token, secretRead, 403},
		{"viewer's token cannot write", vt.Token, opWrite, 403},
		// Whatever the level, the sign-in settings of a person need the browser.
		{"admin token cannot change a password", at.Token, call{"POST", "/api/v1/auth/password"}, 403},
		{"admin token cannot list sessions", at.Token, call{"GET", "/api/v1/sessions"}, 403},
	}
	for _, c := range cases {
		got := e.bearerCall(c.tok, c.call.method, c.call.path)
		if c.want == anyAllowed && got != 401 && got != 403 {
			continue
		}
		if got != c.want {
			t.Errorf("%s: %s %s = %d, want %d", c.who, c.call.method, c.call.path, got, c.want)
		}
	}

	// The viewer cannot see or revoke other users' tokens; the admin sees all and can revoke any.
	if c, _ := e.call(viewer, "GET", "/api/v1/tokens", ""); c != 403 {
		t.Fatalf("viewer lists all tokens = %d", c)
	}
	if c, _ := e.call(viewer, "DELETE", "/api/v1/tokens/"+at.ID, ""); c != 403 {
		t.Fatalf("viewer revokes an admin token = %d", c)
	}
	if c, _ := e.call(viewer, "DELETE", "/api/v1/me/tokens/"+at.ID, ""); c != 404 {
		t.Fatalf("viewer revokes someone else's token as its own = %d", c)
	}
	c, out := e.call(admin, "GET", "/api/v1/tokens", "")
	var all struct{ Tokens []TokenInfo }
	_ = json.Unmarshal([]byte(out), &all)
	if c != 200 || len(all.Tokens) != 4 {
		t.Fatalf("admin lists all tokens = %d %s", c, out)
	}
	if c, _ := e.call(admin, "DELETE", "/api/v1/tokens/"+vt.ID, ""); c != 204 {
		t.Fatalf("admin revokes a viewer's token = %d", c)
	}
	if got := e.bearerCall(vt.Token, "GET", "/api/v1/queue"); got != 401 {
		t.Fatalf("revoked viewer token = %d", got)
	}

	// Demoting the admin demotes the admin's tokens at once.
	_, out = e.call(admin, "GET", "/api/v1/users", "")
	var users struct{ Users []UserInfo }
	_ = json.Unmarshal([]byte(out), &users)
	var adminID, viewerID int64
	for _, u := range users.Users {
		if u.Username == "admin" {
			adminID = u.ID
		} else {
			viewerID = u.ID
		}
	}
	if c, _ := e.call(admin, "PATCH", "/api/v1/users/"+itoa(viewerID), `{"role":"admin"}`); c != 200 {
		t.Fatalf("promote = %d", c)
	}
	if c, _ := e.call(admin, "PATCH", "/api/v1/users/"+itoa(adminID), `{"role":"viewer"}`); c != 200 {
		t.Fatalf("demote = %d", c)
	}
	if got := e.bearerCall(at.Token, "PUT", "/api/v1/settings/general"); got != 403 {
		t.Fatalf("a demoted admin's admin token changes settings = %d", got)
	}
	if got := e.bearerCall(at.Token, "GET", "/api/v1/queue"); got != 200 {
		t.Fatalf("a demoted admin's token reads = %d", got)
	}
	_, out = e.call(admin, "GET", "/api/v1/me/tokens", "")
	if !strings.Contains(out, `"scope":"admin"`) || !strings.Contains(out, `"effective":"read"`) {
		t.Fatalf("effective level not shown: %s", out)
	}
}

func newKeyEnv(t *testing.T, o Options) (*env, *apikeys.Repo) {
	t.Helper()
	// The store opens inside newEnv, so build the service once to get it, then hand the
	// repo over.
	e := newEnv(t, o)
	repo := apikeys.NewRepo(e.st)
	o.Now = func() time.Time { return e.now }
	o.Keys = repo
	e.svc = New(e.st, o)
	mux := http.NewServeMux()
	e.svc.Routes(mux)
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	for _, p := range []string{"/api/v1/queue", "/api/v1/events", "/api/v1/jobs", "/api/v1/status", "/api/v1/history", "/api/v1/settings/general", "/api/v1/jobs/check-duplicates", "/api/v1/jobs/inspect", "/api/v1/metrics"} {
		mux.Handle(p, ok)
	}
	e.h = e.svc.Middleware(mux)
	return e, repo
}

func TestAppKeysOnNativeAPI(t *testing.T) {
	// Fails if a per-app key is refused within its scope, allowed beyond it, accepted in the
	// query string, or reaches the account paths; the NZB-only key may only add.
	e, repo := newKeyEnv(t, Options{})
	e.setup()
	ctx := t.Context()
	mainKey, _ := repo.Get(ctx, apikeys.ScopeMain)
	nzbKey, _ := repo.Get(ctx, apikeys.ScopeNZB)
	mk := func(name string, sc apikeys.Scope) string {
		_, key, err := repo.CreateClient(ctx, name, sc)
		if err != nil {
			t.Fatal(err)
		}
		return key
	}
	read, add, own, metrics, full := mk("viewer", apikeys.ScopeReadOnly), mk("adder", apikeys.ScopeAddOnly), mk("own", apikeys.ScopeOwnJobs), mk("scraper", apikeys.ScopeMetrics), mk("everything", apikeys.ScopeFull)

	type call struct{ method, path string }
	get, post, set, users := call{"GET", "/api/v1/queue"}, call{"POST", "/api/v1/jobs"}, call{"PUT", "/api/v1/settings/general"}, call{"GET", "/api/v1/users"}
	pause := call{"PUT", "/api/v1/status"}
	cases := []struct {
		name string
		key  string
		call call
		want int
	}{
		{"NZB key adds", nzbKey, post, 200},
		{"NZB key checks duplicates", nzbKey, call{"POST", "/api/v1/jobs/check-duplicates"}, 200},
		{"NZB key cannot read", nzbKey, get, 403},
		{"NZB key cannot pause", nzbKey, pause, 403},
		{"add-only key adds", add, post, 200},
		{"add-only key reads", add, get, 200},
		{"add-only key cannot pause", add, pause, 403},
		{"own-jobs key adds", own, post, 200},
		{"own-jobs key does not read the queue", own, get, 403},
		{"read-only key reads", read, get, 200},
		{"read-only key cannot add", read, post, 403},
		{"metrics key has no native API", metrics, get, 403},
		{"main key reads", mainKey, get, 200},
		{"main key pauses", mainKey, pause, 200},
		{"main key changes settings", mainKey, set, 200},
		{"main key cannot reach users", mainKey, users, 403},
		{"main key cannot reach API keys", mainKey, call{"GET", "/api/v1/apikeys"}, 403},
		{"main key cannot make tokens", mainKey, call{"POST", "/api/v1/me/tokens"}, 403},
		{"full client key changes settings", full, set, 200},
		{"full client key cannot reach users", full, users, 403},
	}
	for _, c := range cases {
		for _, via := range []string{"Authorization", APIKeyHeader} {
			opt := withBearer(c.key)
			if via == APIKeyHeader {
				opt = withAPIKey(c.key)
			}
			if got := e.do(c.call.method, c.call.path, "", opt).Code; got != c.want {
				t.Errorf("%s via %s: %s %s = %d, want %d", c.name, via, c.call.method, c.call.path, got, c.want)
			}
		}
	}
	// Never in the query string, under either name SABnzbd clients use.
	for _, q := range []string{"apikey=", "api_key=", "key=", "token="} {
		if got := e.do("GET", "/api/v1/queue?"+q+mainKey, "").Code; got != 401 {
			t.Errorf("key in ?%s = %d", q, got)
		}
	}
	// A wrong key is 401, and a revoked client key stops at once.
	if got := e.do("GET", "/api/v1/queue", "", withAPIKey("not-a-key-at-all")).Code; got != 401 {
		t.Fatalf("wrong key = %d", got)
	}
	ks, _ := repo.ListClients(ctx)
	for _, k := range ks {
		if k.Name == "viewer" {
			if k.LastUsedAt == nil {
				t.Fatalf("the use of a client key is not recorded")
			}
			if err := repo.RevokeClient(ctx, k.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	if got := e.do("GET", "/api/v1/queue", "", withAPIKey(read)).Code; got != 401 {
		t.Fatalf("revoked key = %d", got)
	}
}

func TestTokenRateLimit(t *testing.T) {
	// Fails if one credential is not limited, the limit is shared between credentials, no
	// Retry-After is sent, the bucket does not refill, or the event stream costs more than one.
	e, repo := newKeyEnv(t, Options{RatePerSecond: 2, RateBurst: 3})
	ck, csrf := e.setup()
	admin := actor{ck, csrf}
	a := e.makeToken(admin, "a", "read")
	b := e.makeToken(admin, "b", "read")
	_ = repo
	for i := range 3 {
		if got := e.bearerCall(a.Token, "GET", "/api/v1/queue"); got != 200 {
			t.Fatalf("request %d = %d", i, got)
		}
	}
	w := e.do("GET", "/api/v1/queue", "", withBearer(a.Token))
	if w.Code != 429 || w.Header().Get("Retry-After") != "1" {
		t.Fatalf("over the limit = %d retry-after %q", w.Code, w.Header().Get("Retry-After"))
	}
	// Another credential has its own bucket, and so has a session.
	if got := e.bearerCall(b.Token, "GET", "/api/v1/queue"); got != 200 {
		t.Fatalf("other token = %d", got)
	}
	for range 10 {
		if c, _ := e.call(admin, "GET", "/api/v1/queue", ""); c != 200 {
			t.Fatalf("a session is rate limited = %d", c)
		}
	}
	// The bucket refills with time.
	e.now = e.now.Add(time.Second)
	if got := e.bearerCall(a.Token, "GET", "/api/v1/queue"); got != 200 {
		t.Fatalf("after a second = %d", got)
	}
	// A stream is one request: opening it costs one token however long it runs.
	e.now = e.now.Add(10 * time.Second)
	if got := e.bearerCall(a.Token, "GET", "/api/v1/events"); got != 200 {
		t.Fatalf("stream = %d", got)
	}
	if got := e.bearerCall(a.Token, "GET", "/api/v1/queue"); got != 200 {
		t.Fatalf("a request after the stream = %d (the stream cost more than one)", got)
	}
	// Wrong credentials are slowed by address.
	var limited bool
	for range 60 {
		if e.do("GET", "/api/v1/queue", "", withBearer(TokenPrefix+"guess")).Code == 429 {
			limited = true
			break
		}
	}
	if !limited {
		t.Fatal("guessing tokens is not slowed")
	}
}

func TestTokenAudit(t *testing.T) {
	// Fails if a state-changing call by a token or key is not recorded with the user and the
	// credential (name and prefix), if a read is recorded, or if the secret reaches the record.
	var mu sync.Mutex
	var calls []APICall
	var changes []TokenChange
	e, repo := newKeyEnv(t, Options{
		OnAPICall: func(c APICall) { mu.Lock(); calls = append(calls, c); mu.Unlock() },
		OnToken:   func(c TokenChange) { mu.Lock(); changes = append(changes, c); mu.Unlock() },
	})
	ck, csrf := e.setup()
	admin := actor{ck, csrf}
	wt := e.makeToken(admin, "ops", "write")
	rt := e.makeToken(admin, "look", "read")
	_, key, err := repo.CreateClient(t.Context(), "adder", apikeys.ScopeAddOnly)
	if err != nil {
		t.Fatal(err)
	}

	e.bearerCall(wt.Token, "GET", "/api/v1/queue") // a read: not recorded
	e.bearerCall(wt.Token, "PUT", "/api/v1/status")
	e.bearerCall(rt.Token, "POST", "/api/v1/jobs") // refused: recorded as denied
	e.do("POST", "/api/v1/jobs", "", withAPIKey(key))
	e.call(admin, "POST", "/api/v1/jobs", "") // a session: the handlers audit it, not this hook

	mu.Lock()
	defer mu.Unlock()
	if len(calls) != 3 {
		t.Fatalf("recorded %d calls: %+v", len(calls), calls)
	}
	if c := calls[0]; c.User != "admin" || c.Credential.Kind != "token" || c.Credential.Name != "ops" || c.Credential.Prefix != wt.Prefix ||
		c.Method != "PUT" || c.Path != "/api/v1/status" || c.Status != 200 || c.Denied || c.IP != "192.0.2.1" {
		t.Fatalf("token call = %+v", c)
	}
	if c := calls[1]; !c.Denied || c.Status != 403 || c.Credential.Name != "look" {
		t.Fatalf("refused call = %+v", c)
	}
	if c := calls[2]; c.User != "" || c.Credential.Kind != "key" || c.Credential.Name != "adder" || c.Credential.Prefix == "" || c.Status != 200 {
		t.Fatalf("key call = %+v", c)
	}
	for _, c := range calls {
		if strings.Contains(c.Credential.Describe(), wt.Token) || strings.Contains(c.Credential.Describe(), key) {
			t.Fatalf("the secret reached the record: %s", c.Credential.Describe())
		}
	}
	if len(changes) != 2 || !changes[0].Created || changes[0].Owner != "admin" || changes[0].Name != "ops" {
		t.Fatalf("token changes = %+v", changes)
	}
}

// TestInspectRequiresWriteScope covers GONZBD-314: inspecting items (POST /jobs/inspect) needs the
// scope that adds a job, no more and no less. Fails if a read-only or metrics key may call it, or if
// a key that may add a job is refused.
func TestInspectRequiresWriteScope(t *testing.T) {
	e, repo := newKeyEnv(t, Options{})
	e.setup()
	ctx := t.Context()
	nzbKey, _ := repo.Get(ctx, apikeys.ScopeNZB)
	mainKey, _ := repo.Get(ctx, apikeys.ScopeMain)
	mk := func(name string, sc apikeys.Scope) string {
		_, key, err := repo.CreateClient(ctx, name, sc)
		if err != nil {
			t.Fatal(err)
		}
		return key
	}
	read, add, own, metrics := mk("viewer", apikeys.ScopeReadOnly), mk("adder", apikeys.ScopeAddOnly), mk("own", apikeys.ScopeOwnJobs), mk("scraper", apikeys.ScopeMetrics)
	for _, c := range []struct {
		name string
		key  string
		want int
	}{
		{"NZB key", nzbKey, 200}, {"add-only key", add, 200}, {"own-jobs key", own, 200}, {"main key", mainKey, 200},
		{"read-only key", read, 403}, {"metrics key", metrics, 403},
	} {
		if got := e.do("POST", "/api/v1/jobs/inspect", "", withBearer(c.key)).Code; got != c.want {
			t.Errorf("%s: POST /jobs/inspect = %d, want %d", c.name, got, c.want)
		}
	}
	if got := e.do("POST", "/api/v1/jobs/inspect", "").Code; got != 401 {
		t.Errorf("without a key = %d, want 401", got)
	}
}
