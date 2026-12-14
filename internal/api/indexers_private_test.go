package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/piwi3910/gonzbd/internal/indexers"
	"github.com/piwi3910/gonzbd/internal/job"
)

// TestIndexerPrivateHostTrusted: a saved LAN indexer works with the global
// "allow private addresses" switch off, for its own host:port only. The test
// server here is on a loopback address, which the policy blocks like a LAN one.
// Fails if a saved indexer cannot be tested or searched, a redirect from the
// indexer (or from an NZB link) to another private host is followed, a URL of
// the same private host from a normal submission is fetched, or a result of
// that indexer cannot be checked and added.
func TestIndexerPrivateHostTrusted(t *testing.T) {
	nzb := nzbOf(nzbSpec{"a.r00", 200}, nzbSpec{"a.vol0+100.par2", 5})
	var otherHits atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		otherHits.Add(1)
		_, _ = w.Write([]byte(apiCaps))
	}))
	defer other.Close()
	var idx *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("t") == "caps" {
			_, _ = w.Write([]byte(apiCaps))
			return
		}
		fmt.Fprintf(w, `<rss><channel>`+
			`<item><title>Show.S01E01.1080p</title><guid>g1</guid><enclosure url="%[1]s/nzb/g1" length="%[2]d"/></item>`+
			`<item><title>Show.S01E02.1080p</title><guid>g2</guid><enclosure url="%[1]s/nzb/jump" length="%[2]d"/></item>`+
			`</channel></rss>`, idx.URL, len(nzb))
	})
	mux.HandleFunc("/jump-api", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, other.URL+"/api", http.StatusFound) })
	mux.HandleFunc("/nzb/g1", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(nzb)) })
	mux.HandleFunc("/nzb/jump", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+"/nzb/x", http.StatusFound)
	})
	idx = httptest.NewServer(mux)
	defer idx.Close()

	d := healthURLEnv(t, nil, false, 0) // the global switch is off
	d.api.indexers = indexers.New(indexers.Options{Repo: indexers.NewRepo(d.st), Fetcher: d.api.intake})

	var ix struct{ ID string }
	d.json(t, "POST", "/api/v1/indexers", `{"name":"LAN","url":"`+idx.URL+`/api","api_key":"K"}`, 201, &ix)
	var jump struct{ ID string }
	d.json(t, "POST", "/api/v1/indexers", `{"name":"Jumper","url":"`+idx.URL+`/jump-api","api_key":"K"}`, 201, &jump)

	type testOut struct {
		OK    bool
		Error string
	}
	var tr testOut
	d.json(t, "POST", "/api/v1/indexers/"+ix.ID+"/test", "", 200, &tr)
	if !tr.OK {
		t.Fatalf("a saved LAN indexer was refused with the switch off: %s", tr.Error)
	}
	// A redirect from the trusted host to another private host is refused.
	tr = testOut{OK: true}
	d.json(t, "POST", "/api/v1/indexers/"+jump.ID+"/test", "", 200, &tr)
	if tr.OK || !strings.Contains(tr.Error, "blocked") || otherHits.Load() != 0 {
		t.Errorf("a redirect to another private host: ok=%v error=%q, the other host was reached %d times", tr.OK, tr.Error, otherHits.Load())
	}

	// Search the trusted indexer, then check and add its first result.
	var sr struct{ Results []struct{ ID, Title string } }
	d.json(t, "GET", "/api/v1/indexers/search?q=show&indexer="+ix.ID, "", 200, &sr)
	if len(sr.Results) != 2 {
		t.Fatalf("search: %+v", sr)
	}
	ids := map[string]string{}
	for _, r := range sr.Results {
		ids[r.Title] = r.ID
	}
	var hc struct {
		Checked bool
		Error   string
	}
	rec := d.do("POST", "/api/v1/indexers/results/"+ids["Show.S01E01.1080p"]+"/health", nil, "")
	_ = json.Unmarshal(rec.Body.Bytes(), &hc)
	if rec.Code != 200 || !hc.Checked {
		t.Errorf("health check of a result on the trusted host: %d %s", rec.Code, rec.Body)
	}
	// An NZB link that redirects to another private host is refused.
	rec = d.do("POST", "/api/v1/indexers/results/"+ids["Show.S01E02.1080p"]+"/health", nil, "")
	hc.Error = ""
	_ = json.Unmarshal(rec.Body.Bytes(), &hc)
	if !strings.Contains(hc.Error, "blocked") || otherHits.Load() != 0 {
		t.Errorf("a redirecting NZB link: %q (other host reached %d times)", hc.Error, otherHits.Load())
	}
	var added struct{ ID string }
	d.json(t, "POST", "/api/v1/indexers/results/"+ids["Show.S01E01.1080p"]+"/add", `{"paused":true}`, 201, &added)
	d.api.intake.Wait()
	if j, err := d.jobs.Get(t.Context(), added.ID); err != nil || j.State != job.Paused {
		t.Errorf("the added result: %+v %v", j, err)
	}

	// A URL of the same private host from a normal submission keeps the global rule.
	body, ct := form(t, nil, []string{idx.URL + "/nzb/g1"})
	rec = d.do("POST", "/api/v1/jobs/check-health", body, ct)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "blocked") {
		t.Errorf("a plain URL to the private host was fetched: %d %s", rec.Code, rec.Body)
	}
	body, ct = form(t, nil, []string{idx.URL + "/nzb/g1"})
	rec = d.do("POST", "/api/v1/jobs", body, ct)
	if rec.Code != 201 {
		t.Fatalf("submit: %d %s", rec.Code, rec.Body)
	}
	var sub struct{ IDs []string }
	_ = json.Unmarshal(rec.Body.Bytes(), &sub)
	d.api.intake.Wait()
	if j, err := d.jobs.Get(t.Context(), sub.IDs[0]); err != nil || j.State != job.Failed {
		t.Errorf("a submitted URL on the private host must fail: %+v %v", j, err)
	}
}
