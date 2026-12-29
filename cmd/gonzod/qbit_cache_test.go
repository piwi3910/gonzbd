package main

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/apikeys"
	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/debrid/debridtest"
	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/outbound"
	"github.com/piwi3910/gonzo/internal/qbitapi"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/store"
)

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// TestQbitAddFollowsCachePolicy (GONZBD-293): Sonarr and Radarr add torrents through the
// qBittorrent-compatible API, and the cache policy of the category decides the route: a cached torrent
// goes to the debrid service, an uncached one to the BitTorrent client, to the service anyway, or is
// refused. Every route but "refuse" is accepted ("Ok."); a refused torrent answers "Fails." and the
// reason is in the log.
// Fails if a route other than refuse is not accepted, a refusal answers "Ok." or makes a job, or the
// reason of a refusal is not logged.
func TestQbitAddFollowsCachePolicy(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "g.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	jobs, cats, keys := job.NewRepo(st), categories.NewRepo(st), apikeys.NewRepo(st)
	fake := debridtest.New(t, debrid.TorBox)
	const cached, uncached = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	const cached2 = "9999999999999999999999999999999999999999"
	fake.SetCached(cached, cached2)
	accts := debrid.NewAccounts(st)
	mgr := debrid.NewManager(debrid.Options{
		Accounts: accts,
		HTTP:     debrid.NewHTTPClient(outbound.Guard{AllowPrivate: func(context.Context) bool { return true }}, nil),
		BaseURL:  func(debrid.Service) string { return fake.BaseURL() },
	})
	acct, err := accts.Create(ctx, debrid.Account{Name: "main", Service: debrid.TorBox, Token: debridtest.Token})
	if err != nil {
		t.Fatal(err)
	}
	svc := intake.New(intake.Options{
		Jobs: jobs, Categories: cats, CompleteDir: t.TempDir(), DebridAccounts: accts, DebridCache: mgr, Torrents: true,
	})
	t.Cleanup(svc.Wait)
	set := settings.New(st)
	access, err := qbitapi.NewAccess(ctx, set, "")
	if err != nil {
		t.Fatal(err)
	}
	mainKey, err := keys.Get(ctx, apikeys.ScopeMain)
	if err != nil {
		t.Fatal(err)
	}
	logs := &syncBuf{}
	mux := http.NewServeMux()
	qbitapi.New(qbitapi.Options{
		Keys: keys, Categories: cats, Jobs: jobs, Submitter: qbitSubmitter{svc}, Access: access,
		Logger: slog.New(slog.NewTextHandler(logs, nil)),
	}).Routes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	jar, _ := cookiejar.New(nil)
	hc := &http.Client{Jar: jar, Timeout: 20 * time.Second}
	if code, body := qbitCall(t, hc, srv.URL, http.MethodPost, "/api/v2/auth/login", url.Values{"username": {"sonarr"}, "password": {mainKey}}); code != 200 || body != "Ok." {
		t.Fatalf("login: %d %q", code, body)
	}

	policy := func(uncachedPolicy, unknownPolicy string) {
		t.Helper()
		routes, unknownRoutes := debridtest.Routes(uncachedPolicy, unknownPolicy)
		c := categories.Category{Name: "tv-sonarr", Dir: "tv", PostProcess: 3, DebridAccount: acct.ID, DebridRoutes: routes, DebridUnknownRoutes: unknownRoutes}
		if err := cats.Put(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	add := func(hash string) (string, job.Job) {
		t.Helper()
		before, _ := jobs.List(ctx, job.ListFilter{})
		_, body := qbitCall(t, hc, srv.URL, http.MethodPost, "/api/v2/torrents/add", url.Values{
			"urls": {"magnet:?xt=urn:btih:" + hash + "&dn=Show.S01E01"}, "category": {"tv-sonarr"},
		})
		after, _ := jobs.List(ctx, job.ListFilter{})
		if len(after) > len(before) {
			return body, after[len(after)-1]
		}
		return body, job.Job{}
	}

	policy("torrent", "")
	if body, j := add(cached); body != "Ok." || j.Kind != job.KindDebrid {
		t.Errorf("a cached torrent: %q, kind %q", body, j.Kind)
	}
	if body, j := add(uncached); body != "Ok." || j.Kind != job.KindTorrent {
		t.Errorf("an uncached torrent, policy torrent: %q, kind %q", body, j.Kind)
	}
	policy("debrid", "refuse")
	if body, j := add(strings.Repeat("c", 40)); body != "Ok." || j.Kind != job.KindDebrid {
		t.Errorf("an uncached torrent, policy debrid: %q, kind %q", body, j.Kind)
	}
	policy("refuse", "")
	if body, j := add(strings.Repeat("d", 40)); body != "Fails." || j.ID != "" {
		t.Errorf("an uncached torrent, policy refuse: %q, job %+v", body, j)
	}
	if out := logs.String(); !strings.Contains(out, "not cached at TorBox") || !strings.Contains(out, "refused") {
		t.Errorf("the log does not say why: %s", out)
	}
	if body, j := add(cached2); body != "Ok." || j.Kind != job.KindDebrid {
		t.Errorf("a cached torrent, policy refuse: %q, kind %q", body, j.Kind)
	}
	// A service that cannot say: the unknown policy decides, and it never blocks.
	fake.SetCacheFail(true)
	policy("refuse", "torrent")
	if body, j := add(strings.Repeat("e", 40)); body != "Ok." || j.Kind != job.KindTorrent {
		t.Errorf("a failed check, unknown torrent: %q, kind %q", body, j.Kind)
	}
	policy("torrent", "refuse")
	if body, _ := add(strings.Repeat("f", 40)); body != "Fails." {
		t.Errorf("a failed check, unknown refuse: %q", body)
	}
}
