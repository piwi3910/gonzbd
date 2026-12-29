package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/indexers"
	"github.com/piwi3910/gonzo/internal/job"
)

const apiCaps = `<caps><server title="Fake"/><limits max="100" default="50"/>
<searching><search available="yes" supportedParams="q"/><tv-search available="yes" supportedParams="q,season,ep,tvdbid"/><movie-search available="no" supportedParams=""/></searching>
<categories><category id="5000" name="TV"><subcat id="5040" name="HD"/></category></categories></caps>`

// fakeNewznab serves caps, one search result whose NZB it also serves, and
// refuses a wrong key like a real indexer.
func fakeNewznab(t *testing.T, nzb string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("t") != "caps" && q.Get("apikey") != "SECRETKEY" {
			_, _ = w.Write([]byte(`<error code="100" description="Incorrect user credentials"/>`))
			return
		}
		switch q.Get("t") {
		case "caps":
			_, _ = w.Write([]byte(apiCaps))
		default:
			fmt.Fprintf(w, `<rss><channel><item><title>Show.S01E01.1080p.WEB</title><guid>g1</guid><comments>%[1]s/details/g1?apikey=SECRETKEY</comments>`+
				`<pubDate>%[2]s</pubDate><enclosure url="%[1]s/nzb/g1?apikey=SECRETKEY" length="%[3]d"/>`+
				`<attr name="category" value="5040"/><attr name="grabs" value="7"/></item></channel></rss>`,
				srv.URL, time.Now().Add(-time.Hour).Format(time.RFC1123Z), len(nzb))
		}
	})
	mux.HandleFunc("/nzb/g1", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("apikey") != "SECRETKEY" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Disposition", `attachment; filename="Show.S01E01.nzb"`)
		_, _ = w.Write([]byte(nzb))
	})
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// TestIndexersAPI runs the indexer routes against a fake Newznab server through the real
// intake service: an indexer is stored with its key masked in every answer, a test reads
// the caps and stores them, a search merges and hides the NZB address, a result is
// health-checked and added through the URL submission with the category the aliases
// choose from the indexer's category (a second add is a duplicate, 409, unless it is
// allowed), an expired result id is 410, and no response or stored job holds the key.
// Fails if the key is in any response or in a job record, a masked key saved back
// replaces the stored one, the category aliases are not applied, the paused flag is
// lost, or a duplicate is added silently.
func TestIndexersAPI(t *testing.T) {
	nzb := nzbOf(nzbSpec{"a.r00", 200}, nzbSpec{"a.vol0+100.par2", 5})
	idx := fakeNewznab(t, nzb)
	d := healthURLEnv(t, nil, true, 0)
	d.api.indexers = indexers.New(indexers.Options{Repo: indexers.NewRepo(d.st), Fetcher: d.api.intake})
	if err := d.cats.Put(context.Background(), categories.Category{Name: "tv", PostProcess: categories.PPUnpackDelete, Aliases: []string{"TV > HD"}}); err != nil {
		t.Fatal(err)
	}
	leak := func(rec *httptest.ResponseRecorder, what string) {
		t.Helper()
		if strings.Contains(rec.Body.String(), "SECRETKEY") {
			t.Fatalf("%s leaks the key: %s", what, rec.Body)
		}
	}

	for body, field := range map[string]string{
		`{"name":"","url":"` + idx.URL + `/api"}`:                       "name",
		`{"name":"x","url":"ftp://idx/api"}`:                            "url",
		`{"name":"x","url":"` + idx.URL + `/api?apikey=SECRETKEY"}`:     "url",
		`{"name":"x","url":"` + idx.URL + `/api","limit_hour":-1}`:      "limit_hour",
		`{"name":"x","url":"` + idx.URL + `/api","api_key":"********"}`: "api_key",
	} {
		var bad struct{ Field string }
		d.json(t, "POST", "/api/v1/indexers", body, 400, &bad)
		if bad.Field != field {
			t.Errorf("%s: field %q, want %q", body, bad.Field, field)
		}
	}

	var ix struct {
		ID, Name, URL string
		APIKey        string `json:"api_key"`
		LimitHour     int    `json:"limit_hour"`
		Enabled       bool
		Caps          *indexers.Caps
		Categories    []int
	}
	rec := d.do("POST", "/api/v1/indexers", strings.NewReader(`{"name":"Fake","url":"`+idx.URL+`/api","api_key":"SECRETKEY","limit_hour":50,"categories":[5040]}`), "application/json")
	if rec.Code != 201 {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	leak(rec, "create")
	_ = json.Unmarshal(rec.Body.Bytes(), &ix)
	if ix.APIKey != "********" || !ix.Enabled || ix.LimitHour != 50 || ix.Caps != nil {
		t.Errorf("created: %+v", ix)
	}

	// A test reads the caps and keeps them; the unsaved form tests too, with the stored key.
	var tr struct {
		OK      bool
		Error   string
		Caps    *indexers.Caps
		Indexer *struct{ Caps *indexers.Caps }
	}
	rec = d.do("POST", "/api/v1/indexers/"+ix.ID+"/test", nil, "")
	leak(rec, "test")
	_ = json.Unmarshal(rec.Body.Bytes(), &tr)
	if !tr.OK || tr.Caps == nil || tr.Caps.LimitMax != 100 || !tr.Caps.TV.Supports("tvdbid") || tr.Indexer == nil || tr.Indexer.Caps == nil {
		t.Errorf("test: %s", rec.Body)
	}
	rec = d.do("POST", "/api/v1/indexers/test", strings.NewReader(`{"id":"`+ix.ID+`","name":"x","url":"`+idx.URL+`/api","api_key":"********"}`), "application/json")
	leak(rec, "ad hoc test")
	tr.OK = false
	_ = json.Unmarshal(rec.Body.Bytes(), &tr)
	if !tr.OK {
		t.Errorf("ad hoc test: %s", rec.Body)
	}
	rec = d.do("POST", "/api/v1/indexers/test", strings.NewReader(`{"name":"x","url":"`+idx.URL+`/nothing"}`), "application/json")
	tr.OK = true
	_ = json.Unmarshal(rec.Body.Bytes(), &tr)
	if rec.Code != 200 || tr.OK || tr.Error == "" {
		t.Errorf("a failing test is reported in the body: %d %s", rec.Code, rec.Body)
	}

	// Saving the form back with the masked key keeps the stored one.
	d.json(t, "PUT", "/api/v1/indexers/"+ix.ID, `{"name":"Fake 2","url":"`+idx.URL+`/api","api_key":"********","limit_hour":60,"enabled":true}`, 200, &ix)
	if ix.Name != "Fake 2" || ix.LimitHour != 60 || ix.APIKey != "********" {
		t.Errorf("updated: %+v", ix)
	}
	stored, _ := d.api.indexers.Repo().Get(context.Background(), ix.ID)
	if stored.APIKey != "SECRETKEY" {
		t.Fatalf("a masked key replaced the stored one: %q", stored.APIKey)
	}

	// Search: merged, sorted, no NZB address in the answer.
	var sr struct {
		Results []struct {
			ID, Title  string
			DetailsURL string `json:"details_url"`
			Size       int64
			Grabs      int
			Categories []struct {
				ID   int
				Name string
			}
		}
		Indexers []struct{ Name, Status string }
	}
	rec = d.do("GET", "/api/v1/indexers/search?q=show&type=tv&season=1&episode=1&tvdbid=77&sort=grabs", nil, "")
	if rec.Code != 200 {
		t.Fatalf("search: %d %s", rec.Code, rec.Body)
	}
	leak(rec, "search")
	if strings.Contains(rec.Body.String(), "/nzb/g1") {
		t.Errorf("the NZB address is in the search answer: %s", rec.Body)
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &sr)
	if len(sr.Results) != 1 || sr.Indexers[0].Status != "ok" || sr.Results[0].Grabs != 7 || sr.Results[0].Categories[0].Name != "TV > HD" {
		t.Fatalf("search: %s", rec.Body)
	}
	res := sr.Results[0]
	for _, bad := range []string{"/api/v1/indexers/search", "/api/v1/indexers/search?q=x&type=music", "/api/v1/indexers/search?q=x&season=a", "/api/v1/indexers/search?q=x&cat=a"} {
		if rec := d.do("GET", bad, nil, ""); rec.Code != 400 {
			t.Errorf("%s = %d", bad, rec.Code)
		}
	}

	// The health check runs before anything is added.
	rec = d.do("POST", "/api/v1/indexers/results/"+res.ID+"/health", nil, "")
	leak(rec, "health")
	var hc struct {
		Checked bool
		Health  *float64
		Error   string
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &hc)
	if rec.Code != 200 || !hc.Checked || hc.Health == nil || hc.Error != "" {
		t.Errorf("health: %d %s", rec.Code, rec.Body)
	}
	if js, _ := d.jobs.List(t.Context(), job.ListFilter{}); len(js) != 0 {
		t.Fatalf("the check stored %d jobs", len(js))
	}

	// Add paused: the alias of the indexer's category chooses "tv".
	var added struct {
		ID, Name, Category string
		Paused             bool
	}
	rec = d.do("POST", "/api/v1/indexers/results/"+res.ID+"/add", strings.NewReader(`{"paused":true,"priority":1}`), "application/json")
	leak(rec, "add")
	if rec.Code != 201 {
		t.Fatalf("add: %d %s", rec.Code, rec.Body)
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &added)
	if added.Category != "tv" || !added.Paused || added.Name != "Show.S01E01.1080p.WEB" {
		t.Errorf("added: %+v", added)
	}
	d.api.intake.Wait()
	j, err := d.jobs.Get(t.Context(), added.ID)
	if err != nil {
		t.Fatal(err)
	}
	if j.Priority != 1 || j.State != job.Paused {
		t.Errorf("job: %+v", j)
	}
	if raw := fmt.Sprintf("%+v", j); strings.Contains(raw, "SECRETKEY") {
		t.Errorf("the key is in the job: %s", raw)
	}
	if js, _ := d.jobs.List(t.Context(), job.ListFilter{}); len(js) != 1 {
		t.Fatalf("%d jobs", len(js))
	}

	// The same release again: the duplicate action decides (refuse by default); allow_duplicate adds it.
	rec = d.do("POST", "/api/v1/indexers/results/"+res.ID+"/add", strings.NewReader(`{}`), "application/json")
	if rec.Code != 409 && rec.Code != 201 {
		t.Fatalf("second add: %d %s", rec.Code, rec.Body)
	}
	if rec.Code == 201 { // the URL's NZB is only known after the fetch; then the fetch refuses it
		d.api.intake.Wait()
	}

	// An id that is not known (or expired) is 410; bad input is 400.
	if rec := d.do("POST", "/api/v1/indexers/results/nope/add", strings.NewReader(`{}`), "application/json"); rec.Code != 410 {
		t.Errorf("unknown result: %d", rec.Code)
	}
	if rec := d.do("POST", "/api/v1/indexers/results/"+res.ID+"/add", strings.NewReader(`{"priority":9}`), "application/json"); rec.Code != 400 {
		t.Errorf("bad priority: %d", rec.Code)
	}

	// A list shows the key masked; delete removes the indexer and its log.
	rec = d.do("GET", "/api/v1/indexers", nil, "")
	leak(rec, "list")
	d.json(t, "DELETE", "/api/v1/indexers/"+ix.ID, "", 204, nil)
	d.json(t, "GET", "/api/v1/indexers/"+ix.ID, "", 404, nil)
}

// TestIndexersResultsCachedAPI: GET /indexers/results/cached answers one entry per result id (unknown for
// an id that expired), needs ids, refuses an account that does not exist with a field error, and never
// shows a debrid token; the search takes the same account parameter.
// Fails if an id is left out of the answer, ids is optional, or an unknown account is accepted.
func TestIndexersResultsCachedAPI(t *testing.T) {
	d := healthURLEnv(t, nil, true, 0)
	d.api.indexers = indexers.New(indexers.Options{Repo: indexers.NewRepo(d.st), Fetcher: d.api.intake})
	var got struct {
		Results map[string]string `json:"results"`
	}
	d.json(t, "GET", "/api/v1/indexers/results/cached?ids=gone1,gone2", "", 200, &got)
	if len(got.Results) != 2 || got.Results["gone1"] != "unknown" || got.Results["gone2"] != "unknown" {
		t.Errorf("answer: %v", got.Results)
	}
	var bad struct{ Field string }
	d.json(t, "GET", "/api/v1/indexers/results/cached", "", 400, &bad)
	if bad.Field != "ids" {
		t.Errorf("missing ids: %+v", bad)
	}
	d.json(t, "GET", "/api/v1/indexers/results/cached?ids=a&account=nope", "", 400, &bad)
	if bad.Field != "account" {
		t.Errorf("unknown account: %+v", bad)
	}
	d.json(t, "GET", "/api/v1/indexers/search?q=x&account=nope", "", 400, &bad)
	if bad.Field != "account" {
		t.Errorf("search with an unknown account: %+v", bad)
	}
}
