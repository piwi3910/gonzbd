package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/indexers"
	"github.com/piwi3910/gonzbd/internal/integrations"
	"github.com/piwi3910/gonzbd/internal/job"
)

func prowlarrFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "indexers", "testdata", "prowlarr", name)) //nolint:gosec // a fixture of this repository
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// fakeProwlarrServer serves the answers recorded from a real Prowlarr (see
// internal/indexers/testdata/prowlarr), with the download links of the search
// pointing at itself, and refuses a wrong key like Prowlarr does. down makes it
// answer every request with an error of Prowlarr's shape.
func fakeProwlarrServer(t *testing.T, nzb string, down *atomic.Bool) *httptest.Server {
	t.Helper()
	var srv *httptest.Server
	mux := http.NewServeMux()
	keyed := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Api-Key") != "PROWLARRKEY" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			if down != nil && down.Load() {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"message":"Search failed due to all selected indexers being unavailable","description":"stack"}`))
				return
			}
			h(w, r)
		}
	}
	mux.HandleFunc("/api/v1/system/status", keyed(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(prowlarrFixture(t, "system_status.json")))
	}))
	mux.HandleFunc("/api/v1/indexer", keyed(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(prowlarrFixture(t, "indexers.json")))
	}))
	mux.HandleFunc("/api/v1/search", keyed(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(strings.ReplaceAll(prowlarrFixture(t, "search_tv.json"), "http://prowlarr:9696", srv.URL)))
	}))
	mux.HandleFunc("/1/download", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("apikey") != "PROWLARRKEY" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Disposition", `attachment; filename="`+r.URL.Query().Get("file")+`.nzb"`)
		_, _ = w.Write([]byte(nzb))
	})
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// prowlarrEnv is an API with the indexer service reading the saved Prowlarr
// integrations, and the integration's connection test wired like the application does.
func prowlarrEnv(t *testing.T, private bool) *detailEnv {
	t.Helper()
	d := healthURLEnv(t, nil, private, 0)
	repo := integrations.NewRepo(d.st)
	svc := indexers.New(indexers.Options{Repo: indexers.NewRepo(d.st), Fetcher: d.api.intake,
		Prowlarrs: ProwlarrConfigs(repo), OnProwlarrSync: RecordProwlarrSync(repo, nil)})
	d.api.indexers = svc
	d.api.runner = integrations.NewRunner(integrations.Options{Repo: repo})
	d.api.runner.SetProbe(integrations.KindProwlarr, func(ctx context.Context, i integrations.Integration) (string, error) {
		return svc.ProbeProwlarr(ctx, i.Fields["url"], i.Fields["api_key"])
	})
	if err := d.cats.Put(t.Context(), categories.Category{Name: "tv", PostProcess: categories.PPUnpackDelete, Aliases: []string{"TV/HD"}}); err != nil {
		t.Fatal(err)
	}
	return d
}

type apiIndexer struct {
	ID, Name, URL   string
	APIKey          string `json:"api_key"`
	Enabled         bool
	Managed         bool
	ManagedBy       string `json:"managed_by"`
	DisabledReason  string `json:"disabled_reason"`
	Categories      []int
	LimitHour       int `json:"limit_hour"`
	LastError       string
	Source          string
	ProwlarrManaged bool
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 200 {
		if ok() {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// TestProwlarrIntegration drives the Prowlarr integration through the native
// API: it is offered in the list of apps with its fields, its API key is masked in
// every answer and kept when the form is saved back, the test reads Prowlarr's
// system status and indexer list and names what it found, saving starts a sync that
// adds the usenet indexers as managed ones (the recorded answer of a real Prowlarr),
// "Sync now" repeats it, a managed indexer's address cannot be edited or deleted
// while its categories and limits can, the mode "Search through Prowlarr" is
// reported by the indexer list and answers a search, a Prowlarr that is down is
// reported with its own message in the search and on the integration, and deleting
// the integration makes its indexers the user's own.
// Fails if the key is in an answer, the test changes an indexer, a managed indexer
// is edited or deleted, the mode is not honoured, or the indexers stay managed.
func TestProwlarrIntegration(t *testing.T) {
	var down atomic.Bool
	srv := fakeProwlarrServer(t, "", &down)
	d := prowlarrEnv(t, false)
	leak := func(rec *httptest.ResponseRecorder, what string) {
		t.Helper()
		if strings.Contains(rec.Body.String(), "PROWLARRKEY") {
			t.Fatalf("%s leaks the key: %s", what, rec.Body)
		}
	}

	var list struct {
		Apps []integrations.AppInfo
	}
	d.json(t, "GET", "/api/v1/integrations", "", 200, &list)
	var app *integrations.AppInfo
	for i := range list.Apps {
		if list.Apps[i].Kind == "prowlarr" {
			app = &list.Apps[i]
		}
	}
	if app == nil || app.Group != "Indexers" || len(app.Actions) != 0 || len(app.Fields) != 4 || !app.Fields[1].Secret {
		t.Fatalf("the app list: %+v", app)
	}

	var bad struct{ Field string }
	d.json(t, "POST", "/api/v1/integrations", `{"kind":"prowlarr","name":"P","fields":{"url":"`+srv.URL+`"}}`, 400, &bad)
	if bad.Field != "fields.api_key" {
		t.Errorf("missing key: %q", bad.Field)
	}
	d.json(t, "POST", "/api/v1/integrations", `{"kind":"prowlarr","name":"P","fields":{"url":"`+srv.URL+`","api_key":"PROWLARRKEY","mode":"both"}}`, 400, &bad)
	if bad.Field != "fields.mode" {
		t.Errorf("bad mode: %q", bad.Field)
	}
	d.json(t, "POST", "/api/v1/integrations", `{"kind":"prowlarr","name":"P","fields":{"url":"ftp://x","api_key":"PROWLARRKEY"}}`, 400, &bad)
	if bad.Field != "fields.url" {
		t.Errorf("bad address: %q", bad.Field)
	}

	// The test works before anything is saved, and changes no indexer.
	var tr integrations.TestResult
	d.json(t, "POST", "/api/v1/integrations/test", `{"kind":"prowlarr","name":"P","fields":{"url":"`+srv.URL+`","api_key":"PROWLARRKEY"}}`, 200, &tr)
	if !tr.OK || !tr.Read || tr.Info != "Prowlarr 3.1.0.5799, 1 usenet indexer" {
		t.Errorf("test before saving: %+v", tr)
	}
	d.json(t, "POST", "/api/v1/integrations/test", `{"kind":"prowlarr","name":"P","fields":{"url":"`+srv.URL+`","api_key":"WRONG"}}`, 200, &tr)
	if tr.OK || tr.Run.Error != "Prowlarr refused the API key" {
		t.Errorf("a wrong key: %+v", tr)
	}
	if all, _ := d.api.indexers.Repo().List(t.Context()); len(all) != 0 {
		t.Fatalf("a test stored %d indexers", len(all))
	}

	// Saving: the key is masked, and a sync starts.
	var made integrations.Integration
	rec := d.do("POST", "/api/v1/integrations", strings.NewReader(`{"kind":"prowlarr","name":"Prowlarr","fields":{"url":"`+srv.URL+`","api_key":"PROWLARRKEY","mode":"sync"}}`), "application/json")
	if rec.Code != 201 {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	leak(rec, "create")
	_ = json.Unmarshal(rec.Body.Bytes(), &made)
	if made.Fields["api_key"] != "********" || made.Fields["mode"] != "sync" || len(made.Rules) != 0 {
		t.Fatalf("created: %+v", made)
	}
	leak(d.do("GET", "/api/v1/integrations", nil, ""), "list")
	leak(d.do("GET", "/api/v1/integrations/"+made.ID, nil, ""), "get")
	waitFor(t, "the sync that saving starts", func() bool {
		all, _ := d.api.indexers.Repo().List(t.Context())
		return len(all) == 1
	})

	var lst struct {
		Indexers []apiIndexer
		Search   struct{ Mode, Name string }
	}
	rec = d.do("GET", "/api/v1/indexers", nil, "")
	leak(rec, "indexers")
	_ = json.Unmarshal(rec.Body.Bytes(), &lst)
	if len(lst.Indexers) != 1 || !lst.Indexers[0].Managed || lst.Indexers[0].ManagedBy != made.ID || lst.Indexers[0].Name != "Fake Usenet" ||
		lst.Indexers[0].URL != srv.URL+"/1/api" || lst.Indexers[0].APIKey != "********" || lst.Search.Mode != "own" {
		t.Fatalf("indexers: %s", rec.Body)
	}
	ix := lst.Indexers[0]

	// Sync now.
	var sy struct {
		OK             bool
		Mode           string
		At             time.Time
		Added          int
		Unchanged      int
		SkippedTorrent int `json:"skipped_torrent"`
		Error          string
		Result         struct{ Added, Updated, Unchanged int }
	}
	rec = d.do("POST", "/api/v1/integrations/"+made.ID+"/sync", nil, "")
	leak(rec, "sync")
	_ = json.Unmarshal(rec.Body.Bytes(), &sy)
	if rec.Code != 200 || !sy.OK || sy.Mode != "sync" || sy.Result.Unchanged != 1 || sy.Result.Added != 0 || sy.At.IsZero() {
		t.Fatalf("sync now: %d %s", rec.Code, rec.Body)
	}
	d.json(t, "GET", "/api/v1/integrations/"+made.ID+"/sync", "", 200, &sy)
	if !sy.OK || sy.Unchanged != 1 {
		t.Errorf("the last sync: %+v", sy)
	}
	d.json(t, "GET", "/api/v1/integrations/nope/sync", "", 404, nil)
	var got integrations.Integration
	d.json(t, "GET", "/api/v1/integrations/"+made.ID, "", 200, &got)
	if got.Last == nil || got.Last.Status != "ok" {
		t.Errorf("the integration shows its last sync: %+v", got.Last)
	}

	// A managed indexer: categories and limits are the user's, the rest is Prowlarr's.
	var bad2 struct{ Field string }
	d.json(t, "PUT", "/api/v1/indexers/"+ix.ID, `{"name":"Fake Usenet","url":"http://elsewhere.test/api","api_key":"********"}`, 400, &bad2)
	if bad2.Field != "url" {
		t.Errorf("the address of a managed indexer: %q", bad2.Field)
	}
	d.json(t, "PUT", "/api/v1/indexers/"+ix.ID, `{"name":"Renamed","url":"`+ix.URL+`","api_key":"********"}`, 400, &bad2)
	if bad2.Field != "name" {
		t.Errorf("the name of a managed indexer: %q", bad2.Field)
	}
	d.json(t, "PUT", "/api/v1/indexers/"+ix.ID, `{"name":"Fake Usenet","url":"`+ix.URL+`","api_key":"WRONG"}`, 400, &bad2)
	if bad2.Field != "api_key" {
		t.Errorf("the key of a managed indexer: %q", bad2.Field)
	}
	d.json(t, "PUT", "/api/v1/indexers/"+ix.ID, `{"name":"Fake Usenet","api_key":"********","categories":[5040],"limit_hour":10,"enabled":true}`, 200, &ix)
	if len(ix.Categories) != 1 || ix.LimitHour != 10 || !ix.Managed {
		t.Errorf("categories and limits: %+v", ix)
	}
	rec = d.do("DELETE", "/api/v1/indexers/"+ix.ID, nil, "")
	if rec.Code != 409 {
		t.Errorf("delete of a managed indexer: %d", rec.Code)
	}

	// Mode: search through Prowlarr.
	d.json(t, "PUT", "/api/v1/integrations/"+made.ID, `{"name":"Prowlarr","fields":{"url":"`+srv.URL+`","api_key":"********","mode":"search"}}`, 200, &made)
	d.json(t, "POST", "/api/v1/integrations/"+made.ID+"/sync", "", 409, nil)
	rec = d.do("GET", "/api/v1/indexers", nil, "")
	_ = json.Unmarshal(rec.Body.Bytes(), &lst)
	if lst.Search.Mode != "prowlarr" || lst.Search.Name != "Prowlarr" {
		t.Errorf("search source: %s", rec.Body)
	}
	var sr struct {
		Results  []struct{ Title string }
		Indexers []struct{ ID, Name, Status, Error string }
	}
	rec = d.do("GET", "/api/v1/indexers/search?q=show&offset=5", nil, "")
	leak(rec, "search")
	_ = json.Unmarshal(rec.Body.Bytes(), &sr)
	if rec.Code != 200 || len(sr.Results) != 2 || len(sr.Indexers) != 1 || sr.Indexers[0].Status != "ok" {
		t.Fatalf("search: %d %s", rec.Code, rec.Body)
	}

	// Prowlarr down: its message, in the search and on the integration.
	down.Store(true)
	rec = d.do("GET", "/api/v1/indexers/search?q=show", nil, "")
	leak(rec, "search while down")
	sr.Indexers = nil
	_ = json.Unmarshal(rec.Body.Bytes(), &sr)
	if rec.Code != 200 || len(sr.Results) != 0 || sr.Indexers[0].Status != "error" ||
		sr.Indexers[0].Error != "Prowlarr answered 400 Bad Request: Search failed due to all selected indexers being unavailable" {
		t.Errorf("search while down: %d %s", rec.Code, rec.Body)
	}
	d.json(t, "POST", "/api/v1/integrations/"+made.ID+"/test", "", 200, &tr)
	if tr.OK || !strings.Contains(tr.Run.Error, "Search failed due to all selected indexers") {
		t.Errorf("test while down: %+v", tr)
	}
	d.json(t, "GET", "/api/v1/integrations/"+made.ID, "", 200, &got)
	if got.Last == nil || got.Last.OK || !strings.Contains(got.Last.Error, "Search failed") {
		t.Errorf("the integration shows the failure: %+v", got.Last)
	}
	down.Store(false)

	// Deleting the integration releases the indexers.
	d.json(t, "DELETE", "/api/v1/integrations/"+made.ID, "", 204, nil)
	id := ix.ID
	ix = apiIndexer{}
	d.json(t, "GET", "/api/v1/indexers/"+id, "", 200, &ix)
	if ix.Managed || ix.ManagedBy != "" || ix.LimitHour != 10 {
		t.Errorf("released: %+v", ix)
	}
	d.json(t, "DELETE", "/api/v1/indexers/"+id, "", 204, nil)
}

// TestProwlarrResultAdd adds a result found through Prowlarr to the queue: the
// NZB is fetched from Prowlarr's download link through the URL submission (the
// loopback address of the test Prowlarr is allowed because it is the saved
// Prowlarr's own host, with the global switch off), the category comes from the
// aliases and the result's category, the health check runs first, a second add is
// a duplicate (409) unless allowed, and no answer or job holds Prowlarr's key.
// Fails if the download is refused, the category is not guessed, the duplicate
// action is skipped, or the key or the download address reaches an answer.
func TestProwlarrResultAdd(t *testing.T) {
	nzb := nzbOf(nzbSpec{"a.r00", 200}, nzbSpec{"a.vol0+100.par2", 5})
	srv := fakeProwlarrServer(t, nzb, nil)
	d := prowlarrEnv(t, false)
	d.json(t, "POST", "/api/v1/integrations", `{"kind":"prowlarr","name":"Prowlarr","fields":{"url":"`+srv.URL+`","api_key":"PROWLARRKEY","mode":"search"}}`, 201, nil)

	var sr struct {
		Results []struct {
			ID, Title string
			Indexers  []struct{ ID, Name string }
		}
	}
	rec := d.do("GET", "/api/v1/indexers/search?q=show&type=tv&season=1&episode=1", nil, "")
	if rec.Code != 200 {
		t.Fatalf("search: %d %s", rec.Code, rec.Body)
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &sr)
	if len(sr.Results) != 2 || sr.Results[0].Indexers[0].Name != "Fake Usenet" {
		t.Fatalf("results: %s", rec.Body)
	}
	var first string
	var title string
	for _, r := range sr.Results {
		if strings.HasSuffix(r.Title, "S01E01.1080p.WEB.H264-GRP") {
			first, title = r.ID, r.Title
		}
	}
	noLeak := func(rec *httptest.ResponseRecorder, what string) {
		t.Helper()
		if strings.Contains(rec.Body.String(), "PROWLARRKEY") || strings.Contains(rec.Body.String(), "/download?") {
			t.Fatalf("%s leaks the key or the download address: %s", what, rec.Body)
		}
	}
	noLeak(rec, "search")

	rec = d.do("POST", "/api/v1/indexers/results/"+first+"/health", nil, "")
	noLeak(rec, "health")
	var hc struct {
		Checked bool
		Error   string
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &hc)
	if rec.Code != 200 || !hc.Checked || hc.Error != "" {
		t.Errorf("health: %d %s", rec.Code, rec.Body)
	}
	if js, _ := d.jobs.List(t.Context(), job.ListFilter{}); len(js) != 0 {
		t.Fatalf("the check stored %d jobs", len(js))
	}

	var added struct {
		ID, Name, Category string
		Paused             bool
	}
	rec = d.do("POST", "/api/v1/indexers/results/"+first+"/add", strings.NewReader(`{"paused":true}`), "application/json")
	noLeak(rec, "add")
	if rec.Code != 201 {
		t.Fatalf("add: %d %s", rec.Code, rec.Body)
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &added)
	if added.Category != "tv" || !added.Paused || added.Name != title {
		t.Errorf("added: %+v", added)
	}
	d.api.intake.Wait()
	j, err := d.jobs.Get(t.Context(), added.ID)
	if err != nil || j.State != job.Paused {
		t.Fatalf("job: %+v %v", j, err)
	}
	if raw := fmt.Sprintf("%+v", j); strings.Contains(raw, "PROWLARRKEY") {
		t.Errorf("the key is in the job: %s", raw)
	}

	// The same release again goes through the duplicate action of its category: the NZB is only known
	// after the fetch, so the second job fails as a duplicate, unless the duplicate is allowed.
	rec = d.do("POST", "/api/v1/indexers/results/"+first+"/add", strings.NewReader(`{"paused":true}`), "application/json")
	if rec.Code != 409 && rec.Code != 201 {
		t.Fatalf("second add: %d %s", rec.Code, rec.Body)
	}
	if rec.Code == 201 {
		var dup struct{ ID string }
		_ = json.Unmarshal(rec.Body.Bytes(), &dup)
		d.api.intake.Wait()
		if j, err := d.jobs.Get(t.Context(), dup.ID); err != nil || j.State != job.Failed {
			t.Errorf("a duplicate must not be queued: %+v %v", j, err)
		}
	}
	rec = d.do("POST", "/api/v1/indexers/results/"+first+"/add", strings.NewReader(`{"allow_duplicate":true,"paused":true}`), "application/json")
	if rec.Code != 201 {
		t.Fatalf("allowed duplicate: %d %s", rec.Code, rec.Body)
	}
	var again struct{ ID string }
	_ = json.Unmarshal(rec.Body.Bytes(), &again)
	d.api.intake.Wait()
	if j, err := d.jobs.Get(t.Context(), again.ID); err != nil || j.State != job.Paused {
		t.Errorf("an allowed duplicate is queued: %+v %v", j, err)
	}

	// A normal submission to the same private host keeps the global rule.
	body, ct := form(t, nil, []string{srv.URL + "/1/download?apikey=PROWLARRKEY&file=x"})
	rec = d.do("POST", "/api/v1/jobs/check-health", body, ct)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "blocked") {
		t.Errorf("a plain URL to the private host was fetched: %d %s", rec.Code, rec.Body)
	}
}
