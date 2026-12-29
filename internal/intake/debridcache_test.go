package intake

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/debrid/debridtest"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/outbound"
	"github.com/piwi3910/gonzo/internal/torrentmeta"
)

const (
	hashCached   = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	hashUncached = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

func cacheMagnet(hash string) string { return "magnet:?xt=urn:btih:" + hash + "&dn=Show.S01E01" }

// cacheEnv is an intake service with a debrid account of svc at a fake service and the BitTorrent
// downloader on, and the events OnRoute reports.
type cacheEnv struct {
	*env
	fake *debridtest.Fake
	acct debrid.Account
	mu   sync.Mutex
	evs  []RouteEvent
}

func newCacheEnv(t *testing.T, svc debrid.Service, torrents bool) *cacheEnv {
	t.Helper()
	ce := &cacheEnv{fake: debridtest.New(t, svc)}
	ce.fake.SetCached(hashCached)
	ce.env = newEnv(t, nil)
	accts := debrid.NewAccounts(ce.st)
	mgr := debrid.NewManager(debrid.Options{
		Accounts: accts,
		HTTP:     debrid.NewHTTPClient(outbound.Guard{AllowPrivate: func(context.Context) bool { return true }}, nil),
		BaseURL:  func(debrid.Service) string { return ce.fake.BaseURL() },
	})
	o := &ce.svc.o
	o.DebridAccounts, o.DebridCache, o.Torrents = accts, mgr, torrents
	o.OnRoute = func(_ context.Context, e RouteEvent) {
		ce.mu.Lock()
		ce.evs = append(ce.evs, e)
		ce.mu.Unlock()
	}
	var err error
	if ce.acct, err = ce.svc.o.DebridAccounts.Create(context.Background(), debrid.Account{Name: "main", Service: svc, Token: debridtest.Token}); err != nil {
		t.Fatal(err)
	}
	return ce
}

func (ce *cacheEnv) category(t *testing.T, uncached, unknown string) {
	t.Helper()
	routes, unknownRoutes := debridtest.Routes(uncached, unknown)
	c := categories.Category{Name: "tv", Dir: "tv", PostProcess: 3, DebridAccount: ce.acct.ID, DebridRoutes: routes, DebridUnknownRoutes: unknownRoutes}
	if err := ce.cats.Put(context.Background(), c); err != nil {
		t.Fatal(err)
	}
}

func (ce *cacheEnv) events() []RouteEvent {
	ce.mu.Lock()
	defer ce.mu.Unlock()
	return append([]RouteEvent(nil), ce.evs...)
}

func (ce *cacheEnv) checks() int {
	n := 0
	for _, c := range ce.fake.CallList() {
		if strings.Contains(c, "cache/check") || strings.Contains(c, "checkcached") {
			n++
		}
	}
	return n
}

// submit adds a magnet link as the qBittorrent API does (kind torrent) and returns the job.
func (ce *cacheEnv) submit(t *testing.T, hash string) (job.Job, error) {
	t.Helper()
	ids, err := ce.svc.Submit(context.Background(), Submission{URL: cacheMagnet(hash), Category: "tv", Kind: SubmitTorrent, ViaAPI: true})
	if err != nil {
		return job.Job{}, err
	}
	j, gerr := ce.jobs.Get(context.Background(), ids[0])
	if gerr != nil {
		t.Fatal(gerr)
	}
	return j, nil
}

// TestDebridCachedPolicy (GONZBD-293): a cached torrent of a category with a policy goes to debrid; an
// uncached one downloads over BitTorrent, goes to debrid anyway or is refused, as the category says;
// the job records the route and the reason, and the activity log is told.
// Fails if the check is skipped, a cached item does not go to the service, an uncached one ignores the
// policy, a refusal still makes a job, or the route and the reason are not recorded with the job.
func TestDebridCachedPolicy(t *testing.T) {
	for _, svc := range []debrid.Service{debrid.Premiumize, debrid.TorBox} {
		t.Run(string(svc), func(t *testing.T) {
			ce := newCacheEnv(t, svc, true)
			ctx := context.Background()

			ce.category(t, "torrent", "")
			j, err := ce.submit(t, hashCached)
			if err != nil {
				t.Fatal(err)
			}
			rt, ok, _ := ce.jobs.Route(ctx, j.ID)
			if j.Kind != job.KindDebrid || !ok || rt.Route != "debrid" || rt.Cache != "cached" || rt.Code != debrid.ReasonCached || !strings.Contains(rt.Reason, "cached") || rt.Service != svc.Label() {
				t.Errorf("a cached torrent: kind %s, route %+v", j.Kind, rt)
			}
			if ce.checks() != 1 {
				t.Errorf("%d cache checks for one torrent", ce.checks())
			}

			j, err = ce.submit(t, hashUncached)
			if err != nil {
				t.Fatal(err)
			}
			rt, ok, _ = ce.jobs.Route(ctx, j.ID)
			if j.Kind != job.KindTorrent || !ok || rt.Route != "torrent" || rt.Cache != "not_cached" || rt.Code != debrid.ReasonNotCached {
				t.Errorf("an uncached torrent with policy torrent: kind %s, route %+v", j.Kind, rt)
			}
			if _, err := ce.jobs.DebridSource(ctx, j.ID); !errors.Is(err, job.ErrNoDebridSource) {
				t.Errorf("the BitTorrent job has a debrid source: %v", err)
			}

			ce.category(t, "debrid", "refuse")
			j, err = ce.submit(t, strings.Repeat("c", 40))
			if err != nil {
				t.Fatal(err)
			}
			rt, _, _ = ce.jobs.Route(ctx, j.ID)
			if j.Kind != job.KindDebrid || rt.Route != "debrid" || rt.Cache != "not_cached" || !strings.Contains(rt.Reason, "anyway") {
				t.Errorf("an uncached torrent with policy debrid: kind %s, route %+v", j.Kind, rt)
			}

			ce.category(t, "refuse", "")
			before := len(ce.jobsList(t))
			_, err = ce.submit(t, strings.Repeat("d", 40))
			var in *InputError
			if !errors.As(err, &in) || in.Code != CodeDebridRefused || !strings.Contains(in.Detail, "not cached") || !errors.Is(err, ErrInvalid) {
				t.Fatalf("an uncached torrent with policy refuse: %v", err)
			}
			if got := len(ce.jobsList(t)); got != before {
				t.Errorf("a refused torrent made %d job(s)", got-before)
			}
			evs := ce.events()
			if len(evs) != 4 || evs[0].JobID == "" || evs[0].Route.Route != "debrid" || !evs[3].Refused || evs[3].JobID != "" {
				t.Errorf("route events: %+v", evs)
			}
		})
	}
}

func (ce *cacheEnv) jobsList(t *testing.T) []job.Job {
	t.Helper()
	l, err := ce.jobs.List(context.Background(), job.ListFilter{})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// A category that asks no question sends the torrent to the service as before, without a request, and
// a download that names its account is not checked.
func TestDebridCacheOff(t *testing.T) {
	ce := newCacheEnv(t, debrid.TorBox, true)
	ce.category(t, "", "")
	j, err := ce.submit(t, hashUncached)
	if err != nil {
		t.Fatal(err)
	}
	rt, _, _ := ce.jobs.Route(context.Background(), j.ID)
	if j.Kind != job.KindDebrid || rt.Code != debrid.ReasonCacheOff || ce.checks() != 0 {
		t.Errorf("kind %s, route %+v, %d checks", j.Kind, rt, ce.checks())
	}
	ce.category(t, "refuse", "refuse")
	ids, err := ce.svc.Submit(context.Background(), Submission{URL: cacheMagnet(hashUncached + ""), Category: "tv", Kind: SubmitTorrent, Debrid: ce.acct.ID, AllowDuplicate: true})
	if err != nil {
		t.Fatal(err)
	}
	j, _ = ce.jobs.Get(context.Background(), ids[0])
	rt, _, _ = ce.jobs.Route(context.Background(), j.ID)
	if j.Kind != job.KindDebrid || rt.Code != debrid.ReasonChosen || ce.checks() != 0 {
		t.Errorf("a chosen account: kind %s, route %+v, %d checks", j.Kind, rt, ce.checks())
	}
}

// TestDebridCacheUnknown (GONZBD-293): a service without a cache check, a failed check and a torrent
// without an info hash all follow the "unknown" setting, and none blocks the job: the answer is a route
// at once.
// Fails if an unknown answer is treated as cached or uncached, the setting is ignored, a failing or
// missing check stops the submission, or a service known to have no check is asked anyway.
func TestDebridCacheUnknown(t *testing.T) {
	t.Run("a service without a cache check", func(t *testing.T) {
		for _, svc := range []debrid.Service{debrid.RealDebrid, debrid.AllDebrid} {
			ce := newCacheEnv(t, svc, true)
			ctx := context.Background()
			ce.category(t, "refuse", "torrent")
			j, err := ce.submit(t, hashCached)
			if err != nil {
				t.Fatal(err)
			}
			rt, _, _ := ce.jobs.Route(ctx, j.ID)
			if j.Kind != job.KindTorrent || rt.Cache != "unknown" || rt.Code != debrid.ReasonNoCheck {
				t.Errorf("%s with unknown=torrent: kind %s, route %+v", svc, j.Kind, rt)
			}
			ce.category(t, "refuse", "debrid")
			if j, err = ce.submit(t, hashUncached); err != nil || j.Kind != job.KindDebrid {
				t.Errorf("%s with unknown=debrid: %v %v", svc, j.Kind, err)
			}
			ce.category(t, "debrid", "refuse")
			if _, err = ce.submit(t, strings.Repeat("e", 40)); err == nil || !errors.Is(err, ErrInvalid) {
				t.Errorf("%s with unknown=refuse: %v", svc, err)
			}
			if n := len(ce.fake.CallList()); n != 0 {
				t.Errorf("%s was asked %d times although it has no cache check", svc, n)
			}
		}
	})
	t.Run("a failed check", func(t *testing.T) {
		ce := newCacheEnv(t, debrid.TorBox, true)
		ce.fake.SetCacheFail(true)
		ce.category(t, "refuse", "torrent")
		j, err := ce.submit(t, hashCached)
		if err != nil {
			t.Fatal(err)
		}
		rt, _, _ := ce.jobs.Route(context.Background(), j.ID)
		if j.Kind != job.KindTorrent || rt.Cache != "unknown" || rt.Code != debrid.ReasonCheckFailed {
			t.Errorf("kind %s, route %+v", j.Kind, rt)
		}
		ce.category(t, "refuse", "debrid")
		if j, err = ce.submit(t, hashUncached); err != nil || j.Kind != job.KindDebrid {
			t.Errorf("unknown=debrid after a failed check: %v %v", j.Kind, err)
		}
	})
	t.Run("a check that does not answer in time", func(t *testing.T) {
		ce := newCacheEnv(t, debrid.Premiumize, true)
		ce.svc.o.CacheTimeout = 1
		ce.category(t, "refuse", "debrid")
		j, err := ce.submit(t, hashCached)
		if err != nil {
			t.Fatal(err)
		}
		rt, _, _ := ce.jobs.Route(context.Background(), j.ID)
		if j.Kind != job.KindDebrid || rt.Code != debrid.ReasonCheckFailed {
			t.Errorf("kind %s, route %+v", j.Kind, rt)
		}
	})
	t.Run("a torrent file with no readable info hash", func(t *testing.T) {
		ce := newCacheEnv(t, debrid.TorBox, true)
		ce.category(t, "refuse", "debrid")
		ids, err := ce.svc.Submit(context.Background(), Submission{NZB: []byte("this is not a torrent"), Filename: "x.torrent", Category: "tv", Kind: SubmitTorrent})
		if err != nil {
			t.Fatal(err)
		}
		j, _ := ce.jobs.Get(context.Background(), ids[0])
		rt, _, _ := ce.jobs.Route(context.Background(), j.ID)
		if j.Kind != job.KindDebrid || rt.Code != debrid.ReasonNoHash || ce.checks() != 0 {
			t.Errorf("kind %s, route %+v, %d checks", j.Kind, rt, ce.checks())
		}
	})
	t.Run("the BitTorrent client is not available", func(t *testing.T) {
		// Only the steps of the list are used: a torrent step that cannot be taken is skipped, and with no
		// debrid step after it the download is refused; with one it goes to the service.
		ce := newCacheEnv(t, debrid.TorBox, false)
		ce.category(t, "torrent", "")
		_, err := ce.submit(t, hashUncached)
		var in *InputError
		if !errors.As(err, &in) || in.Code != CodeDebridRefused || !strings.Contains(in.Detail, "BitTorrent client") {
			t.Fatalf("a list without a debrid step after the torrent step: %v", err)
		}
		ce.category(t, "debrid", "")
		j, err := ce.submit(t, hashUncached)
		if err != nil {
			t.Fatal(err)
		}
		if rt, _, _ := ce.jobs.Route(context.Background(), j.ID); j.Kind != job.KindDebrid || rt.Code != debrid.ReasonCacheOff {
			t.Errorf("a list with a debrid step: kind %s, route %+v", j.Kind, rt)
		}
	})
	t.Run("the default category's policy applies to a category that says nothing", func(t *testing.T) {
		ce := newCacheEnv(t, debrid.TorBox, true)
		ctx := context.Background()
		def, err := ce.cats.Get(ctx, "")
		if err != nil {
			t.Fatal(err)
		}
		def.DebridAccount, def.DebridRoutes = ce.acct.ID, []string{"debrid_cached", "torrent"}
		if err := ce.cats.Put(ctx, def); err != nil {
			t.Fatal(err)
		}
		if err := ce.cats.Put(ctx, categories.Category{Name: "tv", Dir: "tv", PostProcess: 3}); err != nil {
			t.Fatal(err)
		}
		j, err := ce.submit(t, hashUncached)
		if err != nil || j.Kind != job.KindTorrent {
			t.Errorf("kind %s, %v", j.Kind, err)
		}
	})
}

// The info hash of a .torrent file, uploaded or served at an address, is what the service is asked
// about; the address is fetched once, and the job shows the redacted address as its source.
func TestDebridCacheTorrentFile(t *testing.T) {
	ce := newCacheEnv(t, debrid.TorBox, true)
	ce.svc.o.AllowPrivate = func(context.Context) bool { return true }
	ctx := context.Background()
	file := torrentFile(t, "Show.S01E01", nil)
	_, sum, err := torrentmeta.ParseTorrent(file, ce.svc.o.TorrentLimits)
	if err != nil {
		t.Fatal(err)
	}
	ce.category(t, "torrent", "")

	fetches := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fetches++
		_, _ = w.Write(file)
	}))
	t.Cleanup(srv.Close)

	up := func(sub Submission) job.Job {
		t.Helper()
		sub.Category, sub.Kind, sub.AllowDuplicate = "tv", SubmitTorrent, true
		ids, err := ce.svc.Submit(ctx, sub)
		if err != nil {
			t.Fatal(err)
		}
		j, _ := ce.jobs.Get(ctx, ids[0])
		return j
	}
	if j := up(Submission{NZB: file, Filename: "Show.S01E01.torrent"}); j.Kind != job.KindTorrent {
		t.Errorf("an uncached torrent file: kind %s", j.Kind)
	}
	ce.fake.SetCached(sum.InfoHash)
	j := up(Submission{NZB: file, Filename: "Show.S01E01.torrent"})
	if rt, _, _ := ce.jobs.Route(ctx, j.ID); j.Kind != job.KindDebrid || rt.Code != debrid.ReasonCached {
		t.Errorf("a cached torrent file: kind %s, route %+v", j.Kind, rt)
	}
	j = up(Submission{URL: srv.URL + "/dl/Show.torrent?passkey=SECRET"})
	if rt, _, _ := ce.jobs.Route(ctx, j.ID); j.Kind != job.KindDebrid || rt.Code != debrid.ReasonCached || fetches != 1 {
		t.Errorf("a cached torrent at an address: kind %s, route %+v, %d fetches", j.Kind, rt, fetches)
	}
	if strings.Contains(j.Source, "SECRET") || j.Source == "torrent file" || j.Source == "" {
		t.Errorf("the source of the job: %q", j.Source)
	}
}
