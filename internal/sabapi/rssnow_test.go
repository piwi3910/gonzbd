package sabapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/piwi3910/gonzbd/internal/apikeys"
)

// TestSabRssNow covers GONZBD-190: mode=rss_now starts a fetch of every RSS
// feed and answers status true, as SABnzbd does.
// Fails if the mode does not call the fetch, answers an error to a key that may
// change things, lets the NZB-only key trigger it, or claims success when no
// feed service is wired.
func TestSabRssNow(t *testing.T) {
	h := newHarness(t)
	keys := apikeys.NewRepo(h.st)
	var fetches atomic.Int32
	build := func(now func()) *httptest.Server {
		api := New(Options{
			Keys: keys, Categories: h.cats, Jobs: h.jobs, Control: h.ctl, Settings: h.set,
			Submitter: &BasicSubmitter{Jobs: h.jobs, Categories: h.cats, Fetch: func(context.Context, string) ([]byte, string, error) {
				return nil, "", io.ErrUnexpectedEOF
			}},
			RSSNow: now,
		})
		mux := http.NewServeMux()
		api.Routes(muxAdapter{mux})
		srv := httptest.NewServer(mux)
		t.Cleanup(srv.Close)
		return srv
	}
	call := func(srv *httptest.Server, key string) map[string]any {
		t.Helper()
		q := url.Values{"mode": {"rss_now"}, "apikey": {key}, "output": {"json"}}
		resp, err := http.Get(srv.URL + "/api?" + q.Encode())
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		var out map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	srv := build(func() { fetches.Add(1) })
	if got := call(srv, h.main); got["status"] != true || fetches.Load() != 1 {
		t.Fatalf("main key: %v, %d fetches, want status true and one fetch", got, fetches.Load())
	}
	if got := call(srv, h.nzb); got["status"] == true || fetches.Load() != 1 {
		t.Fatalf("NZB key: %v, %d fetches, want a refusal and no fetch", got, fetches.Load())
	}
	if got := call(srv, "wrong"); got["status"] == true || fetches.Load() != 1 {
		t.Fatalf("wrong key: %v, %d fetches", got, fetches.Load())
	}
	if got := call(build(nil), h.main); got["status"] == true || got["error"] != "not implemented" {
		t.Fatalf("without feeds: %v, want not implemented", got)
	}
}
