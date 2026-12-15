package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/piwi3910/gonzbd/internal/indexers"
)

// TestLinkListTrustsSavedIndexerHost covers the interaction of GONZBD-254 (link
// lists) and GONZBD-201/245 (saved indexers and Prowlarr): with the global
// "allow private addresses" switch off, a link list may hold a download link of
// a saved indexer's host:port, while a link to another private host is refused
// and a redirect from the trusted host to another private host is refused.
// Fails if a link of a saved indexer host is blocked in a list, a private host
// that is not saved is reached, or the trust follows a redirect.
func TestLinkListTrustsSavedIndexerHost(t *testing.T) {
	nzb := nzbOf(nzbSpec{"a.r00", 200}, nzbSpec{"a.vol0+100.par2", 5})
	var otherHits atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		otherHits.Add(1)
		_, _ = w.Write([]byte(nzb))
	}))
	defer other.Close()
	mux := http.NewServeMux()
	mux.HandleFunc("/api", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(apiCaps)) })
	mux.HandleFunc("/1/download", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(nzb)) })
	mux.HandleFunc("/1/jump", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+"/x.nzb", http.StatusFound)
	})
	idx := httptest.NewServer(mux)
	defer idx.Close()

	d := healthURLEnv(t, nil, false, 0) // the global switch is off
	d.api.indexers = indexers.New(indexers.Options{Repo: indexers.NewRepo(d.st), Fetcher: d.api.intake})
	d.json(t, "POST", "/api/v1/indexers", `{"name":"LAN","url":"`+idx.URL+`/api","api_key":"K"}`, 201, nil)

	body, _ := json.Marshal(map[string]any{"links": []string{
		idx.URL + "/1/download?apikey=K&link=abc", // a link of the saved host
		idx.URL + "/1/jump",                       // redirects to a private host that is not saved
		other.URL + "/y.nzb",                      // a private host that is not saved
	}})
	rec := d.do("POST", "/api/v1/jobs/links", strings.NewReader(string(body)), "application/json")
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var got struct {
		Items []struct{ Status, Reason string }
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || len(got.Items) != 3 {
		t.Fatalf("%v %s", err, rec.Body)
	}
	if got.Items[0].Status != "added" {
		t.Errorf("a link of a saved indexer host: %+v", got.Items[0])
	}
	for _, i := range []int{1, 2} {
		if got.Items[i].Status != "invalid" || !strings.Contains(got.Items[i].Reason, "blocked") {
			t.Errorf("link %d must be blocked: %+v", i, got.Items[i])
		}
	}
	if otherHits.Load() != 0 {
		t.Errorf("a host that is not saved was reached %d times", otherHits.Load())
	}
}
