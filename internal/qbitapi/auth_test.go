package qbitapi

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/apikeys"
)

// TestQbitAuth fails when the login of the qBittorrent-compatible API takes a credential it should
// refuse or refuses one it should take: a main key or per-app key as the password, and a Bearer key; when a scope reaches more than it may; or when the
// limits and the audit are missing: failed logins ban an address, every credential is rate limited, and
// the log names the credential (never the secret) of every login and of every call that changes
// something.
func TestQbitAuth(t *testing.T) {
	ctx := context.Background()

	t.Run("without a session", func(t *testing.T) {
		h := newHarness(t)
		c := h.client()
		// Sonarr's IsApiSupported sends webapiVersion unauthenticated and reads 403 as "supported".
		for _, p := range []string{"/api/v2/app/webapiVersion", "/api/v2/app/version", "/api/v2/app/preferences", "/api/v2/torrents/info", "/api/v2/torrents/categories"} {
			if r := c.get(p); r.Status != http.StatusForbidden {
				t.Errorf("GET %s without a session: HTTP %d, want 403", p, r.Status)
			}
		}
		if r := c.post("/api/v2/torrents/delete", "hashes", "all"); r.Status != http.StatusForbidden {
			t.Errorf("delete without a session: HTTP %d, want 403", r.Status)
		}
		if r := c.do(http.MethodGet, "/api/v2/app/version", nil, map[string]string{"Cookie": "SID=0123456789abcdef"}); r.Status != http.StatusForbidden {
			t.Errorf("an unknown SID: HTTP %d, want 403", r.Status)
		}
		// The API is only for what it names: another path is not there.
		c.login()
		if r := c.get("/api/v2/torrents/export", "hash", "x"); r.Status != http.StatusNotFound {
			t.Errorf("an endpoint the applications do not use: HTTP %d, want 404", r.Status)
		}
	})

	t.Run("keys", func(t *testing.T) {
		h := newHarness(t)
		full, fullKey, _ := h.keys.CreateClient(ctx, "sonarr", apikeys.ScopeFull)
		_, readKey, _ := h.keys.CreateClient(ctx, "dashboard", apikeys.ScopeReadOnly)
		_, addKey, _ := h.keys.CreateClient(ctx, "prowlarr", apikeys.ScopeAddOnly)
		_, widgetKey, _ := h.keys.CreateClient(ctx, "widget", apikeys.ScopeWidget)
		nzb, _ := h.keys.Get(ctx, apikeys.ScopeNZB)
		h.scenario()

		login := func(pw string) *client {
			c := h.client()
			if r := c.post("/api/v2/auth/login", "username", "anything", "password", pw); r.Body != "Ok." {
				return nil
			}
			return c
		}
		if login(widgetKey) != nil || login(nzb) != nil || login("not-a-key") != nil {
			t.Error("a widget key, the NZB key or a made-up key signed in")
		}
		if c := login(fullKey); c == nil || c.get("/api/v2/torrents/info").Status != 200 || c.post("/api/v2/torrents/createCategory", "category", "x").Status != 200 {
			t.Error("a full key may not use the API")
		}
		if c := login(h.main); c == nil || c.post("/api/v2/torrents/delete", "hashes", hFail).Status != 200 {
			t.Error("the main key may not use the API")
		}
		ro := login(readKey)
		if ro == nil || ro.get("/api/v2/torrents/info").Status != 200 {
			t.Fatal("a read-only key cannot read")
		}
		for _, p := range []string{"torrents/delete", "torrents/pause", "torrents/setCategory", "torrents/addTags", "torrents/createCategory", "torrents/add"} {
			if r := ro.post("/api/v2/"+p, "hashes", hSeed, "category", "tv", "urls", "magnet:?xt=urn:btih:"+strings.Repeat("c", 40)); r.Status != http.StatusForbidden {
				t.Errorf("a read-only key: POST %s is HTTP %d, want 403", p, r.Status)
			}
		}
		ad := login(addKey)
		if ad == nil || ad.post("/api/v2/torrents/add", "urls", "magnet:?xt=urn:btih:"+strings.Repeat("c", 40)).Body != "Ok." {
			t.Fatal("an add-only key cannot add")
		}
		if r := ad.post("/api/v2/torrents/delete", "hashes", hSeed); r.Status != http.StatusForbidden {
			t.Errorf("an add-only key deleted: HTTP %d", r.Status)
		}
		if r := ad.post("/api/v2/torrents/createCategory", "category", "y"); r.Status != http.StatusForbidden {
			t.Errorf("an add-only key created a category: HTTP %d", r.Status)
		}
		// A Bearer key works without a session: Sonarr's "API key" field.
		b := h.client()
		if r := b.do(http.MethodGet, "/api/v2/app/version", nil, map[string]string{"Authorization": "Bearer " + fullKey}); r.Status != 200 || r.Body != AppVersion {
			t.Errorf("Bearer key: %d %q", r.Status, r.Body)
		}
		if r := b.do(http.MethodGet, "/api/v2/app/version", nil, map[string]string{"Authorization": "Bearer " + widgetKey}); r.Status != http.StatusForbidden {
			t.Errorf("Bearer widget key: HTTP %d, want 403", r.Status)
		}
		// A revoked key stops working at once, also in a session it opened.
		fc := login(fullKey)
		if err := h.keys.RevokeClient(ctx, full.ID); err != nil {
			t.Fatal(err)
		}
		if r := b.do(http.MethodGet, "/api/v2/app/version", nil, map[string]string{"Authorization": "Bearer " + fullKey}); r.Status != http.StatusForbidden {
			t.Errorf("a revoked key: HTTP %d, want 403", r.Status)
		}
		if login(fullKey) != nil {
			t.Error("a revoked key signed in")
		}
		if r := fc.get("/api/v2/app/version"); r.Status != http.StatusForbidden {
			t.Errorf("the session of a revoked key: HTTP %d, want 403", r.Status)
		}
		// The main key, once replaced, ends its sessions as well.
		mc := login(h.main)
		if err := h.keys.Set(ctx, apikeys.ScopeMain, apikeys.Generate()); err != nil {
			t.Fatal(err)
		}
		if r := mc.get("/api/v2/app/version"); r.Status != http.StatusForbidden {
			t.Errorf("the session of a replaced main key: HTTP %d, want 403", r.Status)
		}
	})

	t.Run("own jobs only", func(t *testing.T) {
		h := newHarness(t)
		js := h.scenario()
		k, key, err := h.keys.CreateClient(ctx, "scripts", apikeys.ScopeOwnJobs)
		if err != nil {
			t.Fatal(err)
		}
		if err := h.keys.RecordJobs(ctx, k.ID, []string{js["queued"].ID}); err != nil {
			t.Fatal(err)
		}
		c := h.client()
		if r := c.post("/api/v2/auth/login", "username", "x", "password", key); r.Body != "Ok." {
			t.Fatal("no login")
		}
		got := jsonOf[[]map[string]any](t, c.get("/api/v2/torrents/info"))
		if len(got) != 1 || got[0]["hash"] != hQueued {
			t.Errorf("an own-jobs key lists %d torrents, want only its own", len(got))
		}
		c.post("/api/v2/torrents/delete", "hashes", hSeed+"|"+hQueued)
		if j, err := h.jobs.Get(ctx, js["seed"].ID); err != nil || j.Archived {
			t.Errorf("an own-jobs key deleted another key's torrent: %+v %v", j.Archived, err)
		}
		if got := h.ctl.calls(); len(got) != 1 || got[0].ID != js["queued"].ID {
			t.Errorf("cancels: %+v, want its own torrent only", got)
		}
		if r := c.get("/api/v2/torrents/properties", "hash", hSeed); r.Status != http.StatusNotFound {
			t.Errorf("properties of another key's torrent: HTTP %d, want 404", r.Status)
		}
		// What it adds is recorded as its own.
		c.post("/api/v2/torrents/add", "urls", "magnet:?xt=urn:btih:"+strings.Repeat("c", 40))
		own, _ := h.keys.Owned(ctx, k.ID)
		if len(own) != 2 {
			t.Errorf("the key owns %d jobs after an add, want 2", len(own))
		}
	})

	t.Run("failed logins ban the address", func(t *testing.T) {
		h := newHarness(t)
		c := h.client()
		for i := 0; i < maxFails-1; i++ {
			if r := c.post("/api/v2/auth/login", "username", "a", "password", "wrong"); r.Body != "Fails." || r.Status != 200 {
				t.Fatalf("failure %d: %d %q", i+1, r.Status, r.Body)
			}
		}
		if r := c.post("/api/v2/auth/login", "username", "a", "password", "wrong"); r.Status != http.StatusForbidden || !strings.Contains(r.Body, "banned") {
			t.Fatalf("the failure that bans: %d %q", r.Status, r.Body)
		}
		// Even the right password is refused while banned.
		if r := c.post("/api/v2/auth/login", "username", "x", "password", h.main); r.Status != http.StatusForbidden || r.Header.Get("Retry-After") == "" {
			t.Errorf("login while banned: %d %q", r.Status, r.Body)
		}
		h.clk.advance(banFor + time.Second)
		if r := c.post("/api/v2/auth/login", "username", "x", "password", h.main); r.Body != "Ok." {
			t.Errorf("login after the ban: %q", r.Body)
		}
	})

	t.Run("a good login clears the failures", func(t *testing.T) {
		h := newHarness(t)
		c := h.client()
		for round := 0; round < 3; round++ {
			for i := 0; i < maxFails-1; i++ {
				c.post("/api/v2/auth/login", "username", "a", "password", "wrong")
			}
			if r := c.post("/api/v2/auth/login", "username", "x", "password", h.main); r.Body != "Ok." {
				t.Fatalf("round %d: %q", round, r.Body)
			}
		}
	})

	t.Run("rate limit", func(t *testing.T) {
		h := newHarness(t, func(o *Options) { o.Rate, o.Burst = 1, 3 })
		c := h.client()
		c.login()
		codes := []int{}
		for i := 0; i < 5; i++ {
			codes = append(codes, c.get("/api/v2/app/version").Status)
		}
		if codes[0] != 200 || codes[1] != 200 || codes[2] != 200 || codes[3] != http.StatusTooManyRequests || codes[4] != http.StatusTooManyRequests {
			t.Errorf("a burst of 3: statuses %v, want three 200 then 429", codes)
		}
		if r := c.get("/api/v2/app/version"); r.Header.Get("Retry-After") == "" {
			t.Error("a 429 without Retry-After")
		}
		h.clk.advance(2 * time.Second)
		if r := c.get("/api/v2/app/version"); r.Status != 200 {
			t.Errorf("after the bucket refilled: HTTP %d", r.Status)
		}
		// Another credential has its own bucket.
		_, key, _ := h.keys.CreateClient(ctx, "other", apikeys.ScopeReadOnly)
		o := h.client()
		if r := o.post("/api/v2/auth/login", "username", "x", "password", key); r.Body != "Ok." || o.get("/api/v2/app/version").Status != 200 {
			t.Error("a second credential shares the first one's limit")
		}
	})

	t.Run("sessions expire", func(t *testing.T) {
		h := newHarness(t)
		c := h.client()
		c.login()
		h.clk.advance(50 * time.Minute)
		if r := c.get("/api/v2/app/version"); r.Status != 200 {
			t.Fatalf("a session used within the hour: HTTP %d", r.Status)
		}
		h.clk.advance(50 * time.Minute) // used 50 minutes ago: kept alive
		if r := c.get("/api/v2/app/version"); r.Status != 200 {
			t.Fatalf("a session that is used stays: HTTP %d", r.Status)
		}
		h.clk.advance(61 * time.Minute)
		if r := c.get("/api/v2/app/version"); r.Status != http.StatusForbidden {
			t.Errorf("a session idle for over an hour: HTTP %d, want 403", r.Status)
		}
	})

	t.Run("switch and origin", func(t *testing.T) {
		h := newHarness(t, func(o *Options) {
			o.OriginAllowed = func(r *http.Request) bool {
				u, err := url.Parse(r.Header.Get("Origin"))
				return r.Header.Get("Origin") == "" || (err == nil && u.Host == r.Host)
			}
		})
		c := h.client()
		c.login()
		if r := c.do(http.MethodGet, "/api/v2/app/version", nil, map[string]string{"Origin": "https://evil.example"}); r.Status != http.StatusUnauthorized {
			t.Errorf("a request from another site: HTTP %d, want 401", r.Status)
		}
		if r := c.do(http.MethodGet, "/api/v2/app/version", nil, map[string]string{"Origin": h.srv.URL}); r.Status != 200 {
			t.Errorf("a request from this host: HTTP %d", r.Status)
		}
		if _, err := h.access.Apply(ctx, update{Enabled: ptr(false)}); err != nil {
			t.Fatal(err)
		}
		if r := c.get("/api/v2/app/version"); r.Status != http.StatusNotFound {
			t.Errorf("a switched-off API: HTTP %d, want 404", r.Status)
		}
		if r := h.client().post("/api/v2/auth/login", "username", "x", "password", h.main); r.Status != http.StatusNotFound {
			t.Errorf("login to a switched-off API: HTTP %d, want 404", r.Status)
		}
		if _, err := h.access.Apply(ctx, update{Enabled: ptr(true)}); err != nil {
			t.Fatal(err)
		}
		if r := c.get("/api/v2/app/version"); r.Status != 200 {
			t.Errorf("a switched-on API: HTTP %d", r.Status)
		}
	})

	t.Run("audit", func(t *testing.T) {
		h := newHarness(t)
		ck, key, _ := h.keys.CreateClient(ctx, "radarr", apikeys.ScopeFull)
		c := h.client()
		c.post("/api/v2/auth/login", "username", "radarr", "password", "not-the-key")
		c.post("/api/v2/auth/login", "username", "radarr", "password", key)
		c.get("/api/v2/torrents/info") // a read is not recorded
		c.post("/api/v2/torrents/createCategory", "category", "movies-radarr")
		_, readKey, _ := h.keys.CreateClient(ctx, "viewer", apikeys.ScopeReadOnly)
		r := h.client()
		r.post("/api/v2/auth/login", "username", "x", "password", readKey)
		r.post("/api/v2/torrents/delete", "hashes", "all")

		ev := h.audit.events()
		var kinds []string
		for _, e := range ev {
			kinds = append(kinds, e.Action)
			for _, secret := range []string{key, readKey, "not-the-key", h.main} {
				if strings.Contains(e.Credential+e.Path+e.Client, secret) {
					t.Errorf("the audit event %+v holds a secret", e)
				}
			}
		}
		want := []string{"login_failed", "login", "call", "login", "call"}
		if strings.Join(kinds, " ") != strings.Join(want, " ") {
			t.Fatalf("audit events %v, want %v", kinds, want)
		}
		if ev[1].Credential != `API key "radarr" (`+ck.Prefix+`)` {
			t.Errorf("a login is worded %q, want the key's name and prefix", ev[1].Credential)
		}
		if !ev[0].Denied || ev[1].Denied || ev[2].Status != 200 || ev[2].Path != "/api/v2/torrents/createCategory" || ev[2].Denied {
			t.Errorf("audit events: %+v", ev)
		}
		if !ev[4].Denied || ev[4].Status != http.StatusForbidden {
			t.Errorf("a refused call: %+v", ev[4])
		}
	})
}

// TestQbitLoginWithAPIKeysOnly: GONZBD-290. The API signs in with the API keys and nothing else: any
// user name with the main key is a full session, with a per-app key a session of that key's scope, and
// a made-up key, a password stored by an earlier version, a Basic header and the settings endpoint's
// old fields are refused; no setting or endpoint for a separate sign-in is left.
// Fails if: a user name matters, the main key or a per-app key is refused or gets more than its
// scope, a former user name and password still signs in, or PUT settings/qbittorrent takes a
// username or password again.
func TestQbitLoginWithAPIKeysOnly(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	h.scenario()
	_, readKey, _ := h.keys.CreateClient(ctx, "dashboard", apikeys.ScopeReadOnly)
	_, fullKey, _ := h.keys.CreateClient(ctx, "sonarr", apikeys.ScopeFull)

	login := func(user, pw string) *client {
		c := h.client()
		if r := c.post("/api/v2/auth/login", "username", user, "password", pw); r.Body != "Ok." || r.Status != 200 {
			return nil
		}
		return c
	}
	for _, user := range []string{"", "sonarr", "admin", "any name at all"} {
		c := login(user, h.main)
		if c == nil {
			t.Fatalf("the main key with the user name %q was refused", user)
		}
		if c.get("/api/v2/torrents/info").Status != 200 || c.post("/api/v2/torrents/createCategory", "category", "n"+user).Status != 200 {
			t.Errorf("the main key (user name %q) does not have the full scope", user)
		}
	}
	if c := login("whoever", fullKey); c == nil || c.post("/api/v2/torrents/createCategory", "category", "f").Status != 200 {
		t.Error("a full per-app key does not get its scope")
	}
	ro := login("whoever", readKey)
	if ro == nil || ro.get("/api/v2/torrents/info").Status != 200 {
		t.Fatal("a read-only key cannot read")
	}
	if r := ro.post("/api/v2/torrents/delete", "hashes", hSeed); r.Status != http.StatusForbidden {
		t.Errorf("a read-only key deleted: HTTP %d, want 403", r.Status)
	}

	// What an earlier version took is refused: its user name and password (the old settings are not
	// even read), a wrong key, the user name given as the password, and Basic credentials.
	if err := h.set.Set(ctx, "qbit.username", "arr"); err != nil {
		t.Fatal(err)
	}
	if err := h.set.Set(ctx, "qbit.password_hash", "argon2id$5$7168$1$c2FsdHNhbHRzYWx0$a2V5a2V5a2V5a2V5a2V5a2V5a2V5a2V5a2V5a2V5a2U"); err != nil {
		t.Fatal(err)
	}
	a2, err := NewAccess(ctx, h.set, "")
	if err != nil || !a2.Enabled() {
		t.Fatalf("a new Access: %v", err)
	}
	for _, bad := range [][2]string{{"arr", "hunter2hunter2"}, {"arr", "arr"}, {"arr", "wrong-key"}, {h.main, ""}, {"", ""}} {
		if c := login(bad[0], bad[1]); c != nil {
			t.Errorf("login %q / %q signed in", bad[0], bad[1])
		}
	}
	if r := h.client().do(http.MethodGet, "/api/v2/app/version", nil, map[string]string{"Authorization": "Basic YXJyOmh1bnRlcjJodW50ZXIy"}); r.Status != http.StatusForbidden {
		t.Errorf("a Basic header without a session: HTTP %d, want 403", r.Status)
	}

	// The settings endpoint has the switch and the address only.
	put := func(body string) reply {
		req, _ := http.NewRequestWithContext(ctx, http.MethodPut, h.srv.URL+"/api/v1/settings/qbittorrent", strings.NewReader(body))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		b, _ := io.ReadAll(resp.Body)
		return reply{Status: resp.StatusCode, Body: string(b)}
	}
	for _, body := range []string{`{"username":"arr"}`, `{"password":"hunter2hunter2"}`} {
		if r := put(body); r.Status != http.StatusBadRequest {
			t.Errorf("PUT %s: HTTP %d, want 400", body, r.Status)
		}
	}
	r := put(`{"enabled":true}`)
	if r.Status != 200 || strings.Contains(r.Body, "username") || strings.Contains(r.Body, "password") {
		t.Errorf("PUT enabled: %d %s", r.Status, r.Body)
	}
}
