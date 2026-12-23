package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/debrid"
	"github.com/piwi3910/gonzbd/internal/debrid/debridtest"
	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/outbound"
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
		Intake: intake.New(intake.Options{Jobs: e.jobs, Categories: cats, DebridAccounts: acc}),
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
