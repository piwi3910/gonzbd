package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/jobview"
	"github.com/piwi3910/gonzbd/internal/outbound"
	"github.com/piwi3910/gonzbd/internal/servers"
)

// healthURLEnv is a detail env with one server that has every article and
// whose URL fetches use proxy; private lets them reach the loopback test
// servers.
func healthURLEnv(t *testing.T, proxy *outbound.Proxy, private bool, max int64) *detailEnv {
	t.Helper()
	d := newDetailEnv(t)
	o := intake.Options{Jobs: d.jobs, Categories: d.cats, CompleteDir: t.TempDir(), MaxNZBBytes: max}
	if proxy != nil {
		o.Proxy = proxy.Func(nil)
	}
	if private {
		o.AllowPrivate = func(context.Context) bool { return true }
	}
	svc := intake.New(o)
	t.Cleanup(svc.Wait)
	d.api.intake = svc
	counted := &countingProber{}
	counted.set(func(string) bool { return true })
	d.srv.elig = []dl.Server{{ID: "s0", Name: "Srv0", Fetcher: counted}}
	d.srv.snaps = []servers.Snapshot{{ID: "s0", Name: "Srv0"}}
	return d
}

func (d *detailEnv) checkURLs(t *testing.T, urls []string, files ...[2]string) healthResponse {
	t.Helper()
	body, ct := form(t, nil, urls, files...)
	rec := d.do(http.MethodPost, "/api/v1/jobs/check-health", body, ct)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var resp healthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

// TestCheckHealthByURL: GONZBD-162. POST /jobs/check-health takes "url" like
// POST /jobs does, fetches the NZB through the outbound proxy and answers the
// report an upload gets.
// Fails if the fetch ignores the proxy, a URL gets a different report than the
// same NZB uploaded, the items are not in files-then-URLs order, a job is
// stored, or a private address is reachable although the submission path
// refuses it.
func TestCheckHealthByURL(t *testing.T) {
	full := nzbOf(nzbSpec{"a.r00", 200}, nzbSpec{"a.vol0+100.par2", 5})
	var proxied atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host == "nzb.invalid" {
			proxied.Add(1)
			w.Header().Set("Content-Disposition", `attachment; filename="Show.S01E01.nzb"`)
			_, _ = w.Write([]byte(full))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer proxy.Close()
	var p outbound.Proxy
	if err := p.Set(proxy.URL); err != nil {
		t.Fatal(err)
	}
	d := healthURLEnv(t, &p, false, 0)

	resp := d.checkURLs(t, []string{"http://nzb.invalid/get?apikey=SECRETKEY"}, [2]string{"Up.nzb", full})
	if proxied.Load() != 1 || len(resp.Items) != 2 {
		t.Fatalf("proxied=%d items=%+v", proxied.Load(), resp.Items)
	}
	up, by := resp.Items[0], resp.Items[1]
	if up.Filename != "Up.nzb" || by.Filename != "Show.S01E01.nzb" || by.Index != 1 {
		t.Fatalf("names/order: %+v / %+v", up, by)
	}
	if !by.Checked || by.Health == nil || *by.Health != 100 || by.Verdict != jobview.VerdictHealthy ||
		by.Sampled != up.Sampled || by.Par2Blocks != up.Par2Blocks || len(by.Servers) != 1 {
		t.Fatalf("report by URL %+v differs from upload %+v", by, up)
	}
	if js, _ := d.jobs.List(t.Context(), job.ListFilter{}); len(js) != 0 {
		t.Fatalf("the check stored %d jobs", len(js))
	}

	// Without allow-private the submission path refuses a loopback target; so does the check.
	direct := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(full)) }))
	defer direct.Close()
	it := healthURLEnv(t, nil, false, 0).checkURLs(t, []string{direct.URL + "/x.nzb"}).Items[0]
	if it.Checked || !strings.Contains(it.Error, "blocked") {
		t.Fatalf("loopback fetched without allow-private: %+v", it)
	}
	// With it, and no proxy, the fetch is direct.
	if it := healthURLEnv(t, nil, true, 0).checkURLs(t, []string{direct.URL + "/x.nzb"}).Items[0]; !it.Checked || it.Filename != "x.nzb" {
		t.Fatalf("direct fetch: %+v", it)
	}
}

// TestCheckHealthURLUnreachable: GONZBD-162. A URL that cannot be fetched is
// reported with the reason on its own item, with the status 200, and the
// credentials of the URL are not in the answer.
// Fails if the request fails as a whole, the reason is empty or generic, the
// size or redirect limit of a URL submission is not applied, a scheme other
// than http(s) is fetched, a key of the URL leaks, or the next URL is not checked.
func TestCheckHealthURLUnreachable(t *testing.T) {
	full := nzbOf(nzbSpec{"a.r00", 20})
	var hits atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/missing", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) })
	mux.HandleFunc("/loop", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/loop", http.StatusFound) })
	mux.HandleFunc("/big", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(strings.Repeat("x", 5000))) })
	mux.HandleFunc("/ok", func(w http.ResponseWriter, _ *http.Request) { hits.Add(1); _, _ = w.Write([]byte(full)) })
	srv := httptest.NewServer(mux)
	defer srv.Close()
	d := healthURLEnv(t, nil, true, 2000)

	cases := []struct{ url, want string }{
		{srv.URL + "/missing?apikey=SECRETKEY", "404"},
		{srv.URL + "/loop?apikey=SECRETKEY", "redirects"},
		{srv.URL + "/big?apikey=SECRETKEY", "larger than"},
		{"ftp://example.com/a.nzb?apikey=SECRETKEY", "scheme"},
		{"http://127.0.0.1:1/a.nzb?apikey=SECRETKEY", "Could not fetch"},
	}
	var urls []string
	for _, c := range cases {
		urls = append(urls, c.url)
	}
	urls = append(urls, srv.URL+"/ok")
	body, ct := form(t, nil, urls)
	rec := d.do(http.MethodPost, "/api/v1/jobs/check-health", body, ct)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "SECRETKEY") {
		t.Fatalf("status %d, body %s", rec.Code, rec.Body)
	}
	var resp healthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Items) != len(cases)+1 {
		t.Fatalf("%d items: %s", len(resp.Items), rec.Body)
	}
	for i, c := range cases {
		it := resp.Items[i]
		if it.Checked || it.Health != nil || it.Verdict != jobview.VerdictUnknown || !strings.Contains(it.Error, c.want) || it.Detail == "" || it.Index != i {
			t.Errorf("%s: want a reason with %q, got %+v", c.url, c.want, it)
		}
	}
	if last := resp.Items[len(cases)]; !last.Checked || hits.Load() != 1 {
		t.Fatalf("the URL after the failures: %+v", last)
	}
}
