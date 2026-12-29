package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/debrid/debridtest"
	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/outbound"
)

var debridSeq int

const debridTorrent = "d8:announce20:http://tracker.test/a4:infod6:lengthi3e4:name1:xee"

func debridEnv(t *testing.T) (*env, *debridtest.Fake) {
	t.Helper()
	e := newEnv(t, 0)
	fake := debridtest.New(t, debrid.RealDebrid)
	acc := debrid.NewAccounts(e.st)
	mgr := debrid.NewManager(debrid.Options{
		Accounts: acc,
		HTTP:     debrid.NewHTTPClient(outbound.Guard{AllowPrivate: func(context.Context) bool { return true }}, nil),
		BaseURL:  func(debrid.Service) string { return fake.BaseURL() },
	})
	cats := categories.NewRepo(e.st)
	e.api = New(Options{
		Jobs: e.jobs, Control: e.ctl, Settings: e.set, Debrid: mgr,
		Intake: intake.New(intake.Options{Jobs: e.jobs, Categories: cats, DebridAccounts: acc, DebridPicker: mgr}),
	})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	return e, fake
}

func (e *env) createAccount(t *testing.T, name string) string {
	t.Helper()
	var out struct{ ID, Token string }
	e.json(t, http.MethodPost, "/api/v1/settings/debrid-accounts", `{"name":"`+name+`","service":"realdebrid","token":"`+debridtest.Token+`"}`, http.StatusCreated, &out)
	if out.Token == debridtest.Token || out.ID == "" {
		t.Fatalf("the token is shown or the id is missing: %+v", out)
	}
	return out.ID
}

func (e *env) category(t *testing.T, name, account string, want int) {
	t.Helper()
	e.json(t, http.MethodPut, "/api/v1/categories/"+name, `{"dir":"","priority":0,"debrid_account":"`+account+`"}`, want, nil)
}

func (e *env) addTorrent(t *testing.T, category string, magnet bool) *httpResult {
	t.Helper()
	fields := map[string]string{"category": category}
	var urls []string
	var files [][2]string
	if magnet {
		debridSeq++
		urls = []string{"magnet:?xt=urn:btih:0123456789abcd" + strconv.Itoa(10+debridSeq) + "&dn=Some+Show+S01E01&tr=http%3A%2F%2Ft.test%2Fa%3Fpasskey%3DPASSKEY"}
	} else {
		files = [][2]string{{"show.torrent", debridTorrent}}
	}
	body, ct := form(t, fields, urls, files...)
	rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	return &httpResult{code: rec.Code, body: rec.Body.String()}
}

type httpResult struct {
	code int
	body string
}

// TestDebridRouting: per category, torrents and magnet links go to a debrid account instead of being
// refused; a category that says nothing follows the default category; "none" opts a category out;
// without a route they stay refused. A hoster link goes to debrid when the request says so.
func TestDebridRouting(t *testing.T) {
	e, _ := debridEnv(t)
	ctx := context.Background()
	acct := e.createAccount(t, "main")

	// No route yet: refused as before.
	for _, magnet := range []bool{true, false} {
		r := e.addTorrent(t, "tv", magnet)
		if r.code != http.StatusUnprocessableEntity || !strings.Contains(r.body, "kind_not_supported") {
			t.Fatalf("without a route (magnet %v): %d %s", magnet, r.code, r.body)
		}
	}

	// A category that names an account that does not exist is refused.
	e.category(t, "tv", "deb_nope", http.StatusBadRequest)
	e.category(t, "tv", acct, http.StatusOK)
	e.category(t, "movies", "", http.StatusOK)
	e.category(t, "other", categories.DebridNone, http.StatusOK)

	var resp struct {
		IDs  []string `json:"ids"`
		Jobs []struct {
			SourceKind string `json:"source_kind"`
			Source     string `json:"source"`
			State      string `json:"state"`
			Category   string `json:"category"`
		} `json:"jobs"`
	}
	for _, magnet := range []bool{true, false} {
		r := e.addTorrent(t, "tv", magnet)
		if r.code != http.StatusCreated || json.Unmarshal([]byte(r.body), &resp) != nil || len(resp.IDs) != 1 {
			t.Fatalf("routed (magnet %v): %d %s", magnet, r.code, r.body)
		}
		if resp.Jobs[0].SourceKind != "debrid" || resp.Jobs[0].State != "queued" || resp.Jobs[0].Category != "tv" {
			t.Errorf("job %+v", resp.Jobs[0])
		}
		if strings.Contains(r.body, "PASSKEY") {
			t.Errorf("a tracker passkey shows in the answer: %s", r.body)
		}
		src, err := e.jobs.DebridSource(ctx, resp.IDs[0])
		if err != nil || src.AccountID != acct {
			t.Fatalf("source %+v: %v", src, err)
		}
		if magnet && (src.Input != job.DebridMagnet || !strings.Contains(src.Magnet, "PASSKEY")) {
			t.Errorf("the magnet link is not kept as given: %+v", src)
		}
		if !magnet && (src.Input != job.DebridTorrent || string(src.Torrent) != debridTorrent) {
			t.Errorf("the torrent file is not kept: %+v", src)
		}
	}

	// A category without a choice follows the default category; with none of its own it is refused,
	// and the default category's route reaches it.
	if r := e.addTorrent(t, "movies", true); r.code != http.StatusUnprocessableEntity {
		t.Errorf("no default route: %d %s", r.code, r.body)
	}
	e.category(t, "*", acct, http.StatusOK)
	if r := e.addTorrent(t, "movies", true); r.code != http.StatusCreated {
		t.Errorf("the default route does not reach a category that follows it: %d %s", r.code, r.body)
	}
	if r := e.addTorrent(t, "other", true); r.code != http.StatusUnprocessableEntity {
		t.Errorf("a category set to none still routes: %d %s", r.code, r.body)
	}

	// A hoster link is sent to debrid on request; an NZB never is.
	body, ct := form(t, map[string]string{"debrid": acct}, []string{"https://hoster.example/file/abc"})
	if rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct); rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), `"source_kind":"debrid"`) {
		t.Errorf("hoster link: %d %s", rec.Code, rec.Body)
	}
	body, ct = form(t, map[string]string{"items": `[{"debrid":"` + acct + `"}]`}, nil, [2]string{"a.nzb", sampleNZB})
	if rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct); rec.Code != http.StatusBadRequest {
		t.Errorf("an NZB sent to debrid: %d %s", rec.Code, rec.Body)
	}
	body, ct = form(t, map[string]string{"debrid": "deb_unknown"}, []string{"https://hoster.example/file/abc"})
	if rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct); rec.Code != http.StatusBadRequest {
		t.Errorf("an unknown account: %d %s", rec.Code, rec.Body)
	}

	// The list of links takes routed torrents too.
	var links struct{ Added, Unsupported int }
	e.json(t, http.MethodPost, "/api/v1/jobs/links", `{"links":["magnet:?xt=urn:btih:feedfacefeedface"],"category":"tv"}`, http.StatusOK, &links)
	if links.Added != 1 || links.Unsupported != 0 {
		t.Errorf("links: %+v", links)
	}

	// Removing the account removes the route: torrents are refused again.
	e.json(t, http.MethodDelete, "/api/v1/settings/debrid-accounts/"+acct, "", http.StatusNoContent, nil)
	if r := e.addTorrent(t, "tv", true); r.code != http.StatusUnprocessableEntity {
		t.Errorf("after the account was removed: %d %s", r.code, r.body)
	}
}

// The test button of an account: a good token, a refused one, and a form that is not saved yet.
func TestDebridAccountTest(t *testing.T) {
	e, _ := debridEnv(t)
	id := e.createAccount(t, "main")
	var out struct {
		OK       bool   `json:"ok"`
		Username string `json:"username"`
		Error    string `json:"error"`
	}
	e.json(t, http.MethodPost, "/api/v1/settings/debrid-accounts/test", `{"id":"`+id+`","token":"********"}`, http.StatusOK, &out)
	if !out.OK || out.Username != "alice" {
		t.Errorf("stored account: %+v", out)
	}
	e.json(t, http.MethodPost, "/api/v1/settings/debrid-accounts/test", `{"service":"realdebrid","token":"wrong"}`, http.StatusOK, &out)
	if out.OK || out.Error == "" || strings.Contains(out.Error, "wrong") {
		t.Errorf("refused token: %+v", out)
	}
	rec := e.do(http.MethodGet, "/api/v1/settings/debrid-accounts", nil, "")
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), debridtest.Token) || !strings.Contains(rec.Body.String(), "********") {
		t.Errorf("the list shows the token: %d %s", rec.Code, rec.Body)
	}
	e.json(t, http.MethodPost, "/api/v1/settings/debrid-accounts", `{"name":"x","service":"nope","token":"t"}`, http.StatusBadRequest, nil)
}

// TestDebridCachePolicyAPI (GONZBD-293): the category stores the policies for a torrent that is not
// cached and for one the service cannot say anything about, refuses a value that is none of the three,
// and keeps them when a later save leaves them out; the route a job took is in its detail and in the
// history, and the service list says which services can be asked.
func TestDebridCachePolicyAPI(t *testing.T) {
	e, _ := debridEnv(t)
	acct := e.createAccount(t, "main")
	e.json(t, http.MethodPut, "/api/v1/categories/tv", `{"dir":"","priority":0,"debrid_account":"`+acct+`","debrid_routes":["debrid_cached","torrent"],"debrid_unknown_routes":["refuse"]}`, http.StatusOK, nil)
	e.json(t, http.MethodPut, "/api/v1/categories/bad", `{"dir":"","priority":0,"debrid_routes":["always"]}`, http.StatusBadRequest, nil)
	e.json(t, http.MethodPut, "/api/v1/categories/tv", `{"dir":"","priority":1}`, http.StatusOK, nil)
	var cats struct {
		Categories []categories.Category `json:"categories"`
	}
	e.json(t, http.MethodGet, "/api/v1/categories", "", http.StatusOK, &cats)
	found := false
	for _, c := range cats.Categories {
		if c.Name == "tv" {
			found = true
			if strings.Join(c.DebridRoutes, ",") != "debrid_cached,torrent" || strings.Join(c.DebridUnknownRoutes, ",") != "refuse" {
				t.Errorf("the policies after a save that leaves them out: %+v", c)
			}
		}
	}
	if !found {
		t.Fatal("no category tv")
	}

	// Real-Debrid has no cache check: with "unknown" set to debrid the torrent goes there, says so, and
	// the route is in the job's detail and in the history.
	e.json(t, http.MethodPut, "/api/v1/categories/tv", `{"dir":"","priority":1,"debrid_unknown_routes":["debrid_uncached"]}`, http.StatusOK, nil)
	body, ct := form(t, map[string]string{"category": "tv"}, []string{"magnet:?xt=urn:btih:" + strings.Repeat("ab", 20) + "&dn=Some+Show"})
	rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	r := &httpResult{code: rec.Code, body: rec.Body.String()}
	var resp struct {
		IDs []string `json:"ids"`
	}
	if r.code != http.StatusCreated || json.Unmarshal([]byte(r.body), &resp) != nil || len(resp.IDs) != 1 {
		t.Fatalf("add: %d %s", r.code, r.body)
	}
	var got1 struct {
		Detail struct {
			Route *routeDTO `json:"route"`
		} `json:"detail"`
	}
	e.json(t, http.MethodGet, "/api/v1/jobs/"+resp.IDs[0], "", http.StatusOK, &got1)
	if rt := got1.Detail.Route; rt == nil || rt.Route != "debrid" || rt.Cache != "unknown" || rt.ReasonCode != "no_check" || rt.Service != "Real-Debrid" {
		t.Errorf("the detail: %+v", rt)
	}
	var svcs debridAccountsResponse
	e.json(t, http.MethodGet, "/api/v1/settings/debrid-accounts", "", http.StatusOK, &svcs)
	got := map[string]bool{}
	for _, s := range svcs.Services {
		got[s.ID] = s.CacheCheck
	}
	if got["realdebrid"] || got["alldebrid"] || !got["premiumize"] || !got["torbox"] {
		t.Errorf("which services can be asked: %v", got)
	}
	ctx := context.Background()
	if err := e.jobs.Transition(ctx, resp.IDs[0], job.Downloading, ""); err != nil {
		t.Fatal(err)
	}
	if err := e.jobs.Transition(ctx, resp.IDs[0], job.Failed, "test"); err != nil {
		t.Fatal(err)
	}
	var hist struct {
		Jobs []struct {
			Route *struct {
				Route      string `json:"route"`
				ReasonCode string `json:"reason_code"`
			} `json:"route"`
		} `json:"jobs"`
	}
	e.json(t, http.MethodGet, "/api/v1/history", "", http.StatusOK, &hist)
	if len(hist.Jobs) != 1 || hist.Jobs[0].Route == nil || hist.Jobs[0].Route.ReasonCode != "no_check" {
		t.Errorf("the history: %+v", hist)
	}
}

// TestRoutingSettings (GONZBD-293): the routing of torrents is an ordered list of routes, a global
// default and one per category; /settings/routing reads and sets the default, a list with a step that
// does not exist is refused, and the category's own list wins over the default.
func TestRoutingSettings(t *testing.T) {
	e, _ := debridEnv(t)
	acct := e.createAccount(t, "main")
	e.category(t, "tv", acct, http.StatusOK)
	var got routingDTO
	e.json(t, http.MethodGet, "/api/v1/settings/routing", "", http.StatusOK, &got)
	if len(got.Routes) != 0 || len(got.Steps) != 4 {
		t.Errorf("before: %+v", got)
	}
	e.json(t, http.MethodPut, "/api/v1/settings/routing", `{"routes":["debrid_cached","nope"]}`, http.StatusBadRequest, nil)
	e.json(t, http.MethodPut, "/api/v1/settings/routing", `{"routes":["debrid_cached","torrent","debrid_uncached"],"unknown_routes":["debrid_uncached"]}`, http.StatusOK, &got)
	if strings.Join(got.Routes, ",") != "debrid_cached,torrent,debrid_uncached" || strings.Join(got.UnknownRoutes, ",") != "debrid_uncached" {
		t.Errorf("after: %+v", got)
	}
	e.json(t, http.MethodPut, "/api/v1/categories/tv", `{"dir":"","priority":0,"debrid_routes":["debrid_cached"]}`, http.StatusOK, nil)
	e.json(t, http.MethodGet, "/api/v1/settings/routing", "", http.StatusOK, &got)
	own := ""
	for _, c := range got.Categories {
		if c.Name == "tv" {
			own = strings.Join(c.Routes, ",")
		}
	}
	if own != "debrid_cached" || strings.Join(got.Routes, ",") != "debrid_cached,torrent,debrid_uncached" {
		t.Errorf("a category's own list: %q, default %v", own, got.Routes)
	}
}

// TestDebridGroupRoute: a category names a group of accounts in priority order (GONZBD-295); a new
// torrent goes to the first account that is healthy, the job remembers the group for failover, an
// older client that sends a single account still works (a group of one), the list shows each
// account's health and slots, and removing an account takes it out of the groups.
func TestDebridGroupRoute(t *testing.T) {
	e, _ := debridEnv(t)
	ctx := context.Background()
	var bad struct{ ID string }
	e.json(t, http.MethodPost, "/api/v1/settings/debrid-accounts", `{"name":"bad","service":"realdebrid","token":"wrong-token","slots":3}`, http.StatusCreated, &bad)
	good := e.createAccount(t, "good")

	// The test of the bad account finds the token refused, which the group walk then skips.
	var test struct {
		OK bool `json:"ok"`
	}
	e.json(t, http.MethodPost, "/api/v1/settings/debrid-accounts/test", `{"id":"`+bad.ID+`"}`, http.StatusOK, &test)
	if test.OK {
		t.Fatal("the wrong token was accepted")
	}

	e.json(t, http.MethodPut, "/api/v1/categories/tv", `{"dir":"","priority":0,"debrid_accounts":["`+bad.ID+`","`+good+`"]}`, http.StatusOK, nil)
	var cat categories.Category
	e.json(t, http.MethodGet, "/api/v1/categories/tv", "", http.StatusOK, &cat)
	if len(cat.DebridAccounts) != 2 || cat.DebridAccounts[0] != bad.ID || cat.DebridAccount != bad.ID {
		t.Fatalf("the group of the category: %+v", cat)
	}
	e.json(t, http.MethodPut, "/api/v1/categories/tv", `{"dir":"","priority":0,"debrid_accounts":["`+good+`","deb_nope"]}`, http.StatusBadRequest, nil)
	e.json(t, http.MethodPut, "/api/v1/categories/tv", `{"dir":"","priority":0,"debrid_accounts":["`+bad.ID+`","`+good+`"]}`, http.StatusOK, nil)

	r := e.addTorrent(t, "tv", true)
	if r.code != http.StatusAccepted && r.code != http.StatusOK && r.code != http.StatusCreated {
		t.Fatalf("add: %d %s", r.code, r.body)
	}
	var out struct {
		IDs []string `json:"ids"`
	}
	if err := json.Unmarshal([]byte(r.body), &out); err != nil || len(out.IDs) != 1 {
		t.Fatalf("add answer %s: %v", r.body, err)
	}
	src, err := e.jobs.DebridSource(ctx, out.IDs[0])
	if err != nil {
		t.Fatal(err)
	}
	if src.AccountID != good || len(src.Group) != 2 || src.Group[0] != bad.ID {
		t.Errorf("the job went to %s with group %v, want %s with [%s %s]", src.AccountID, src.Group, good, bad.ID, good)
	}

	// A client that sends the single account of before gets a group of one.
	e.json(t, http.MethodPut, "/api/v1/categories/old", `{"dir":"","priority":0,"debrid_account":"`+good+`"}`, http.StatusOK, nil)
	e.json(t, http.MethodGet, "/api/v1/categories/old", "", http.StatusOK, &cat)
	if len(cat.DebridAccounts) != 1 || cat.DebridAccounts[0] != good {
		t.Errorf("a single account: %+v", cat)
	}

	// The list carries the health and the slots.
	var list struct {
		Accounts []struct {
			ID     string `json:"id"`
			Slots  int    `json:"slots"`
			Health *struct {
				State  string `json:"state"`
				Token  string `json:"token"`
				Errors []struct {
					Message string `json:"message"`
				} `json:"recent_errors"`
			} `json:"health"`
		} `json:"accounts"`
	}
	e.json(t, http.MethodGet, "/api/v1/settings/debrid-accounts", "", http.StatusOK, &list)
	seen := 0
	for _, a := range list.Accounts {
		if a.Health == nil {
			t.Fatalf("no health for %s", a.ID)
		}
		switch a.ID {
		case bad.ID:
			seen++
			if a.Slots != 3 || a.Health.State != "refused" || a.Health.Token != "refused" || len(a.Health.Errors) == 0 {
				t.Errorf("the refused account: %+v", a)
			}
			if strings.Contains(a.Health.Errors[0].Message, "wrong-token") {
				t.Errorf("an error shows the token: %s", a.Health.Errors[0].Message)
			}
		case good:
			seen++
		}
	}
	if seen != 2 {
		t.Errorf("accounts listed: %+v", list.Accounts)
	}

	// Removing an account takes it out of the groups; the first member follows.
	e.json(t, http.MethodDelete, "/api/v1/settings/debrid-accounts/"+bad.ID, "", http.StatusNoContent, nil)
	e.json(t, http.MethodGet, "/api/v1/categories/tv", "", http.StatusOK, &cat)
	if len(cat.DebridAccounts) != 1 || cat.DebridAccounts[0] != good || cat.DebridAccount != good {
		t.Errorf("after removing an account: %+v", cat)
	}
}

// TestDebridExpirySettingAPI (GONZBD-328): the warning period is 7 days until set, is stored, is refused
// outside 1 to 90, and decides the premium_expiring flag of an account's health.
func TestDebridExpirySettingAPI(t *testing.T) {
	e, fake := debridEnv(t)
	var got struct {
		Days int `json:"warning_days"`
	}
	e.json(t, http.MethodGet, "/api/v1/notifications/debrid-expiry", "", http.StatusOK, &got)
	if got.Days != 7 {
		t.Fatalf("default = %d", got.Days)
	}
	e.json(t, http.MethodPut, "/api/v1/notifications/debrid-expiry", `{"warning_days":0}`, http.StatusBadRequest, nil)
	e.json(t, http.MethodPut, "/api/v1/notifications/debrid-expiry", `{"warning_days":91}`, http.StatusBadRequest, nil)

	id := e.createAccount(t, "main")
	fake.SetPlan(time.Now().Add(20*24*time.Hour), false)
	e.json(t, http.MethodPost, "/api/v1/settings/debrid-accounts/test", `{"id":"`+id+`","token":"********"}`, http.StatusOK, nil)
	expiring := func() bool {
		var out struct {
			Accounts []struct {
				Health struct {
					Expiring bool `json:"premium_expiring"`
				} `json:"health"`
			} `json:"accounts"`
		}
		e.json(t, http.MethodGet, "/api/v1/settings/debrid-accounts", "", http.StatusOK, &out)
		if len(out.Accounts) != 1 {
			t.Fatalf("accounts = %+v", out)
		}
		return out.Accounts[0].Health.Expiring
	}
	if expiring() {
		t.Fatal("20 days left is expiring with the 7-day warning")
	}
	e.json(t, http.MethodPut, "/api/v1/notifications/debrid-expiry", `{"warning_days":30}`, http.StatusOK, &got)
	e.json(t, http.MethodGet, "/api/v1/notifications/debrid-expiry", "", http.StatusOK, &got)
	if got.Days != 30 || !expiring() {
		t.Fatalf("after setting 30: %+v, expiring %v", got, expiring())
	}
}
