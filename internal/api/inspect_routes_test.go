package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/debrid/debridtest"
	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/outbound"
	"github.com/piwi3910/gonzo/internal/settings"
)

const (
	routeHashCached   = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	routeHashUncached = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

func routeMagnet(hash string) string { return "magnet:?xt=urn:btih:" + hash + "&dn=Show.S01E01" }

type routeItem struct {
	Status string `json:"status"`
	Kind   string `json:"kind"`
	Routes []struct {
		Route     string `json:"route"`
		Available bool   `json:"available"`
		Selected  bool   `json:"selected"`
		Cached    string `json:"cached"`
		Reason    struct {
			Code   string            `json:"code"`
			Params map[string]string `json:"params"`
		} `json:"reason"`
	} `json:"routes"`
}

// routeSummary renders the routes of an item as "route:available:cached:code", with a "*" on the
// selected one, so a test can compare a whole list.
func (it routeItem) summary() []string {
	var out []string
	for _, r := range it.Routes {
		s := r.Route + ":" + map[bool]string{true: "yes", false: "no"}[r.Available] + ":" + r.Cached + ":" + r.Reason.Code
		if r.Selected {
			s += "*"
		}
		out = append(out, s)
	}
	return out
}

type routesEnv struct {
	*env
	fake *debridtest.Fake
	acct debrid.Account
	cats *categories.Repo
	down atomic.Bool
}

// newRoutesEnv is an API whose intake has a TorBox account at a fake service (it has a cache check
// and a Usenet downloader), the BitTorrent client on, and the routing rules.
func newRoutesEnv(t *testing.T, cache intake.DebridCache) *routesEnv {
	t.Helper()
	re := &routesEnv{env: newEnv(t, 0), fake: debridtest.New(t, debrid.TorBox)}
	re.fake.SetCached(routeHashCached)
	accts := debrid.NewAccounts(re.st)
	mgr := debrid.NewManager(debrid.Options{
		Accounts: accts,
		HTTP:     debrid.NewHTTPClient(outbound.Guard{AllowPrivate: func(context.Context) bool { return true }}, nil),
		BaseURL:  func(debrid.Service) string { return re.fake.BaseURL() },
	})
	if cache == nil {
		cache = mgr
	}
	var err error
	if re.acct, err = accts.Create(context.Background(), debrid.Account{Name: "main", Service: debrid.TorBox, Token: debridtest.Token}); err != nil {
		t.Fatal(err)
	}
	re.cats = categories.NewRepo(re.st)
	rules := debrid.NewRules(settings.New(re.st))
	re.api = New(Options{
		Jobs: re.jobs, Control: re.ctl, Settings: re.set, Debrid: mgr, DebridRules: rules,
		Intake: intake.New(intake.Options{
			Jobs: re.jobs, Categories: re.cats, DebridAccounts: accts, DebridPicker: mgr, DebridRules: rules,
			DebridCache: cache, Torrents: true,
			TorrentPathDown: func() (string, bool) { return "the VPN is down", re.down.Load() },
		}),
	})
	re.mux = http.NewServeMux()
	re.api.Routes(re.mux)
	return re
}

func (re *routesEnv) category(t *testing.T, c categories.Category) {
	t.Helper()
	c.PostProcess = 3
	if c.Dir == "" {
		c.Dir = c.Name
	}
	if err := re.cats.Put(context.Background(), c); err != nil {
		t.Fatal(err)
	}
}

// inspectRoutes inspects the links under category and returns the items.
func (re *routesEnv) inspectRoutes(t *testing.T, category string, links ...string) []routeItem {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"links": links, "category": category})
	var out struct {
		Items []routeItem `json:"items"`
	}
	re.json(t, http.MethodPost, "/api/v1/jobs/inspect", string(body), http.StatusOK, &out)
	if len(out.Items) != len(links) {
		t.Fatalf("%d items for %d links", len(out.Items), len(links))
	}
	return out.Items
}

func equalList(a, b []string) bool { return strings.Join(a, "|") == strings.Join(b, "|") }

// TestInspectRoutesFollowPolicy (GONZBD-315): the routes of a torrent are the steps of the route list
// of its category, in that order, each with whether it is available and why; a list is honoured
// exactly (no torrent step, no torrent; a refuse step refuses; a used-up list refuses); a routing
// rule that sends a download to no account leaves the BitTorrent client alone; with no debrid account
// set the client takes it. The route marked selected is the one a submission takes.
// Fails if the order or the availability differ from the list, a torrent step appears that the list
// does not have, or a refusal is not the selected route.
func TestInspectRoutesFollowPolicy(t *testing.T) {
	re := newRoutesEnv(t, nil)
	re.category(t, categories.Category{Name: "tv", DebridAccount: re.acct.ID, DebridRoutes: []string{"debrid_cached", "torrent", "debrid_uncached"}})
	re.category(t, categories.Category{Name: "movies", DebridAccount: re.acct.ID, DebridRoutes: []string{"debrid_cached", "refuse"}})
	re.category(t, categories.Category{Name: "strict", DebridAccount: re.acct.ID, DebridRoutes: []string{"debrid_cached"}})
	re.category(t, categories.Category{Name: "plain"})

	for _, c := range []struct {
		category string
		hash     string
		want     []string
	}{
		{"tv", routeHashCached, []string{"debrid_cached:yes:cached:cached*", "torrent:yes::available", "debrid_uncached:no:cached:already_cached"}},
		{"tv", routeHashUncached, []string{"debrid_cached:no:not_cached:not_cached", "torrent:yes::available*", "debrid_uncached:yes:not_cached:not_cached"}},
		{"movies", routeHashUncached, []string{"debrid_cached:no:not_cached:not_cached", "refuse:yes::refuse*"}},
		{"strict", routeHashUncached, []string{"debrid_cached:no:not_cached:not_cached", "refuse:yes::list_used_up*"}},
		{"plain", routeHashUncached, []string{"torrent:yes::no_debrid_account*"}},
	} {
		it := re.inspectRoutes(t, c.category, routeMagnet(c.hash))[0]
		if !equalList(it.summary(), c.want) {
			t.Errorf("%s / %s.. :\n got %v\nwant %v", c.category, c.hash[:1], it.summary(), c.want)
		}
	}
	for _, r := range re.inspectRoutes(t, "strict", routeMagnet(routeHashUncached))[0].Routes {
		if r.Route == "torrent" {
			t.Errorf("a list without a torrent step lists the torrent route: %+v", r)
		}
	}

	// A rule that sends the download to no account: the BitTorrent client, with the rule's name.
	rules := `{"rules":[{"name":"Own client","enabled":true,"direct":true,"match":{"categories":["tv"]}}]}`
	re.json(t, http.MethodPut, "/api/v1/settings/debrid-rules", rules, http.StatusOK, nil)
	it := re.inspectRoutes(t, "tv", routeMagnet(routeHashCached))[0]
	if want := []string{"torrent:yes::rule_direct*"}; !equalList(it.summary(), want) {
		t.Errorf("a direct rule: got %v, want %v", it.summary(), want)
	}
	if it.Routes[0].Reason.Params["rule"] != "Own client" {
		t.Errorf("the rule is not named: %+v", it.Routes[0].Reason)
	}
}

// slowCache never answers until its context ends.
type slowCache struct{ calls atomic.Int32 }

func (c *slowCache) Cached(ctx context.Context, _ string, _ []string) (map[string]debrid.CacheState, error) {
	c.calls.Add(1)
	<-ctx.Done()
	return nil, ctx.Err()
}

// TestInspectRoutesCachedCheckBounded (GONZBD-315): a route that needs the cache check says cached,
// not_cached or unknown, and a cache check that does not answer never holds the response: it comes
// back within the wait with unknown and the reason check_failed, for every torrent of the call (one
// request per account, not one per torrent).
// Fails if the response waits for the check, the answer is not unknown, or the service is asked once
// per torrent.
func TestInspectRoutesCachedCheckBounded(t *testing.T) {
	slow := &slowCache{}
	re := newRoutesEnv(t, slow)
	re.category(t, categories.Category{Name: "tv", DebridAccount: re.acct.ID, DebridRoutes: []string{"debrid_cached", "debrid_uncached"}})
	re.api.inspectCache = 150 * time.Millisecond
	start := time.Now()
	items := re.inspectRoutes(t, "tv", routeMagnet(routeHashCached), routeMagnet(routeHashUncached))
	if d := time.Since(start); d > 3*time.Second {
		t.Fatalf("the response took %v: it waited for the cache check", d)
	}
	for i, it := range items {
		want := []string{"debrid_cached:no:unknown:check_failed", "debrid_uncached:yes:unknown:check_failed*"}
		if !equalList(it.summary(), want) {
			t.Errorf("item %d: got %v, want %v", i, it.summary(), want)
		}
	}
	if n := slow.calls.Load(); n != 1 {
		t.Errorf("the service was asked %d times for two torrents, want once", n)
	}
}

// TestInspectRoutesKillSwitch (GONZBD-315): while the torrent network path is down (the kill switch
// holds torrents back) the BitTorrent route is unavailable with the reason torrent_path_down, and the
// route a submission takes moves to the next one.
// Fails if the torrent route stays available or is selected while the path is down.
func TestInspectRoutesKillSwitch(t *testing.T) {
	re := newRoutesEnv(t, nil)
	re.category(t, categories.Category{Name: "tv", DebridAccount: re.acct.ID, DebridRoutes: []string{"debrid_cached", "torrent", "debrid_uncached"}})
	re.down.Store(true)
	it := re.inspectRoutes(t, "tv", routeMagnet(routeHashUncached))[0]
	want := []string{"debrid_cached:no:not_cached:not_cached", "torrent:no::torrent_path_down", "debrid_uncached:yes:not_cached:not_cached*"}
	if !equalList(it.summary(), want) {
		t.Errorf("path down: got %v, want %v", it.summary(), want)
	}
	re.down.Store(false)
	it = re.inspectRoutes(t, "tv", routeMagnet(routeHashUncached))[0]
	if !strings.Contains(strings.Join(it.summary(), " "), "torrent:yes::available*") {
		t.Errorf("path up: %v", it.summary())
	}
}

// TestInspectRoutesTorBoxUsenet (GONZBD-315): an NZB lists the TorBox Usenet route when its category
// uses it (as a fallback or always) and a TorBox account exists, and lists none otherwise.
// Fails if the route shows with the mode off, without a TorBox account, or for a torrent.
func TestInspectRoutesTorBoxUsenet(t *testing.T) {
	re := newRoutesEnv(t, nil)
	nzb := func(category string) routeItem {
		t.Helper()
		body, _ := json.Marshal(map[string]any{"text": sampleNZB, "category": category})
		var out struct {
			Items []routeItem `json:"items"`
		}
		re.json(t, http.MethodPost, "/api/v1/jobs/inspect", string(body), http.StatusOK, &out)
		return out.Items[0]
	}
	re.category(t, categories.Category{Name: "off"})
	re.category(t, categories.Category{Name: "fb", TorboxUsenet: "fallback"})
	re.category(t, categories.Category{Name: "all", TorboxUsenet: "always"})
	for category, want := range map[string][]string{
		"off": {"usenet:yes::own_servers*"},
		"fb":  {"usenet:yes::own_servers*", "torbox_usenet:yes::torbox_fallback"},
		"all": {"torbox_usenet:yes::torbox_always*"},
	} {
		if it := nzb(category); !equalList(it.summary(), want) {
			t.Errorf("%s: got %v, want %v", category, it.summary(), want)
		}
	}
	// Without a TorBox account the route is absent, whatever the category says.
	if _, err := debrid.NewAccounts(re.st).Delete(context.Background(), re.acct.ID); err != nil {
		t.Fatal(err)
	}
	if it, want := nzb("fb"), []string{"usenet:yes::own_servers*"}; !equalList(it.summary(), want) {
		t.Errorf("no account: got %v, want %v", it.summary(), want)
	}
}
