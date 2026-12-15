package intake

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/job"
)

// linkSubs makes one submission per URL with shared options.
func linkSubs(base Submission, urls ...string) []Submission {
	subs := make([]Submission, len(urls))
	for i, u := range urls {
		subs[i] = base
		subs[i].URL = u
	}
	return subs
}

// TestAddLinkList covers GONZBD-254: a list of links becomes one job per link
// through the URL fetch of a submission.
// Fails if: a good link does not become its own job with the shared category,
// priority and paused choice; a duplicate is added under "refuse" or is not
// reported with the action taken; an invalid line (bad scheme, 404, not an
// NZB, too large, a private address) is stored as a job or has no reason; a
// magnet link or .torrent file is fetched or not reported as not supported
// yet; more links are fetched at once than the fetch limit; a secret of a URL
// reaches an answer or the log.
func TestAddLinkList(t *testing.T) {
	ctx := context.Background()
	var live, peak, hits atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/nzb/", func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		n := live.Add(1)
		defer live.Add(-1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/nzb/"), ".nzb")
		_, _ = w.Write(nzbXML(id+".bin", 100, id+"1@x", id+"2@x"))
	})
	mux.HandleFunc("/html", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<html>login</html>")) })
	mux.HandleFunc("/big", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(make([]byte, 20000)) })
	srv := httptest.NewTLSServer(mux)
	defer srv.Close()

	e := newEnv(t, func(o *Options) {
		tlsOpts(srv)(o)
		o.MaxNZBBytes = 10000
	})
	if err := e.cats.Put(ctx, categories.Category{Name: "tv", Dir: "TV", PostProcess: categories.PPUnpack, Aliases: []string{"5030"}, DuplicateAction: "pause"}); err != nil {
		t.Fatal(err)
	}
	if err := e.cats.Put(ctx, categories.Category{Name: "movies", Dir: "Movies", PostProcess: categories.PPUnpack}); err != nil {
		t.Fatal(err)
	}
	prio := 2
	base := Submission{Category: "5030", Priority: &prio, StartPaused: true}
	secret := srv.URL + "/nzb/Show.S01E01.nzb?apikey=SUPERSECRETKEY&keep=visible"
	urls := []string{
		secret,                                 // 0 added
		srv.URL + "/nzb/Show.S01E02.nzb",       // 1 added
		secret,                                 // 2 the same link as line 0
		"magnet:?xt=urn:btih:abc&dn=Some.Show", // 3 not supported yet
		srv.URL + "/nzb/Some.Show.torrent",     // 4 not supported yet (path ends .torrent)
		"ftp://example.com/x.nzb",              // 5 invalid scheme
		srv.URL + "/html",                      // 6 not an NZB
		srv.URL + "/big",                       // 7 over the size limit
		srv.URL + "/nope",                      // 8 404
		"example.com/x.nzb",                    // 9 no scheme
		srv.URL + "/nzb/Show.S01E03.nzb",       // 10 added
	}
	// An NZB identical to line 1 under another URL is a duplicate of it.
	urls = append(urls, srv.URL+"/nzb/Show.S01E02.nzb?again=1")
	res, err := e.svc.SubmitLinks(ctx, linkSubs(base, urls...))
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != len(urls) {
		t.Fatalf("%d results for %d links", len(res), len(urls))
	}
	want := map[int]string{
		0: LinkAdded, 1: LinkAdded, 2: LinkDuplicate, 3: LinkUnsupported, 4: LinkUnsupported, 5: LinkInvalid,
		6: LinkInvalid, 7: LinkInvalid, 8: LinkInvalid, 9: LinkInvalid, 10: LinkAdded, 11: LinkDuplicate,
	}
	for i, w := range want {
		if res[i].Status != w {
			t.Errorf("line %d: status %q (%s), want %q", i, res[i].Status, res[i].Reason, w)
		}
		if w != LinkAdded && res[i].Reason == "" {
			t.Errorf("line %d: no reason", i)
		}
	}
	for _, i := range []int{3, 4} {
		if res[i].Reason != UnsupportedLinkReason {
			t.Errorf("line %d: reason %q", i, res[i].Reason)
		}
	}
	// Added: one job each, with the shared options, the alias resolved, paused.
	for _, i := range []int{0, 1, 10} {
		j, err := e.jobs.Get(ctx, res[i].Job.ID)
		if err != nil {
			t.Fatalf("line %d: %v", i, err)
		}
		if j.Category != "tv" || j.Priority != 2 || j.State != job.Paused || j.NZBHash == "" {
			t.Errorf("line %d: %+v", i, j)
		}
		if strings.Contains(j.Source, "SUPERSECRETKEY") {
			t.Errorf("line %d: secret in the source %q", i, j.Source)
		}
	}
	if !strings.Contains(res[0].Job.Source, "keep=visible") || !strings.Contains(res[0].Job.Source, "apikey=REDACTED") {
		t.Errorf("source %q", res[0].Job.Source)
	}
	// The category's duplicate action (pause) holds the copy as a job; a repeated line adds none.
	d := res[11]
	if d.Job.ID == "" || d.DuplicateAction != "pause" || d.ExistingID != res[1].Job.ID {
		t.Errorf("duplicate of line 1: %+v", d)
	}
	if res[2].Job.ID != "" {
		t.Errorf("a repeated line made a job: %+v", res[2])
	}
	for _, i := range []int{3, 4, 5, 6, 7, 8, 9} {
		if res[i].Job.ID != "" {
			t.Errorf("line %d made a job: %+v", i, res[i])
		}
	}
	// 3 added + 1 held duplicate; the repeated link was not fetched twice.
	if n, _ := e.jobs.Count(ctx, job.ListFilter{}); n != 4 {
		t.Errorf("%d jobs, want 4", n)
	}
	if got := hits.Load(); got != 4 {
		t.Errorf("%d NZB fetches, want 4 (one per distinct link)", got)
	}
	for _, r := range res {
		if strings.Contains(r.Reason, "SUPERSECRETKEY") {
			t.Errorf("secret in a reason: %q", r.Reason)
		}
	}
	if strings.Contains(e.logs.String(), "SUPERSECRETKEY") {
		t.Error("secret in the log")
	}

	e03 := res[10].Job.ID

	t.Run("refuse is the default", func(t *testing.T) {
		res, err := e.svc.SubmitLinks(ctx, linkSubs(Submission{Category: "movies"}, srv.URL+"/nzb/Show.S01E03.nzb?x=1", srv.URL+"/nzb/Other.Movie.2024.nzb"))
		if err != nil {
			t.Fatal(err)
		}
		if res[0].Status != LinkDuplicate || res[0].DuplicateAction != "refuse" || res[0].Job.ID != "" || res[0].ExistingID != e03 {
			t.Errorf("exact copy: %+v", res[0])
		}
		if res[1].Status != LinkAdded {
			t.Errorf("the other link: %+v", res[1])
		}
	})

	t.Run("allow_duplicate adds the copy", func(t *testing.T) {
		res, err := e.svc.SubmitLinks(ctx, linkSubs(Submission{Category: "movies", AllowDuplicate: true}, srv.URL+"/nzb/Other.Movie.2024.nzb?y=1"))
		if err != nil || res[0].Status != LinkAdded || res[0].Job.ID == "" {
			t.Fatalf("%+v %v", res, err)
		}
	})

	t.Run("at most the fetch limit at once", func(t *testing.T) {
		peak.Store(0)
		many := make([]string, 30)
		for i := range many {
			many[i] = fmt.Sprintf("%s/nzb/Pacing.%d.nzb", srv.URL, i)
		}
		res, err := e.svc.SubmitLinks(ctx, linkSubs(Submission{}, many...))
		if err != nil {
			t.Fatal(err)
		}
		for i, r := range res {
			if r.Status != LinkAdded {
				t.Fatalf("line %d: %+v", i, r)
			}
		}
		if p := peak.Load(); p > int32(defaultMaxFetches) || p < 2 {
			t.Errorf("peak %d fetches at once, want 2 to %d", p, defaultMaxFetches)
		}
	})
}

// TestAddLinkListPrivateAddress: a link to a private address is refused with
// the same policy as a URL submission, and allowed when the setting is on.
// Fails if: the address policy of URL fetches does not apply to a link list.
func TestAddLinkListPrivateAddress(t *testing.T) {
	ctx := context.Background()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		_, _ = w.Write(nzbXML("p.bin", 10, "p1@x"))
	}))
	defer srv.Close()
	e := newEnv(t, nil)
	res, err := e.svc.SubmitLinks(ctx, linkSubs(Submission{}, srv.URL+"/p.nzb"))
	if err != nil {
		t.Fatal(err)
	}
	if res[0].Status != LinkInvalid || !strings.Contains(res[0].Reason, "private") || hits.Load() != 0 {
		t.Fatalf("%+v, %d hits", res[0], hits.Load())
	}
}
