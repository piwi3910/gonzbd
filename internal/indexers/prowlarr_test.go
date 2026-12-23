package indexers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/intake"
)

// The files of testdata/prowlarr are answers recorded from a real Prowlarr
// (3.1.0.5799, the linuxserver image) that had one Generic Newznab indexer; its
// own key is replaced by PROWLARRKEY and its address by prowlarr:9696.
// fakeProwlarr answers like Prowlarr's API and remembers what it was asked.
type fakeProwlarr struct {
	mu       sync.Mutex
	list     string // the answer of GET /api/v1/indexer
	search   []byte // the answer of GET /api/v1/search
	failure  error  // returned for every request
	asked    []intake.FeedRequest
	searchBy int // requests to /api/v1/search
}

func (f *fakeProwlarr) FetchFeed(_ context.Context, r intake.FeedRequest) (intake.FeedResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.asked = append(f.asked, r)
	if f.failure != nil {
		return intake.FeedResponse{}, f.failure
	}
	if r.Header["X-Api-Key"] != "PROWLARRKEY" {
		return intake.FeedResponse{}, &intake.StatusError{Code: 401, Status: "401 Unauthorized"}
	}
	u, _ := url.Parse(r.URL)
	switch u.Path {
	case "/api/v1/system/status":
		return intake.FeedResponse{Body: fixtureBytes("system_status.json")}, nil
	case "/api/v1/indexer":
		return intake.FeedResponse{Body: []byte(f.list)}, nil
	case "/api/v1/search":
		f.searchBy++
		return intake.FeedResponse{Body: f.search}, nil
	}
	return intake.FeedResponse{}, &intake.StatusError{Code: 404, Status: "404 Not Found"}
}

func fixtureBytes(name string) []byte {
	b, err := os.ReadFile(filepath.Join("testdata", "prowlarr", name)) //nolint:gosec // a fixture of this repository
	if err != nil {
		panic(err)
	}
	return b
}

func (f *fakeProwlarr) setList(items ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.list = "[" + strings.Join(items, ",") + "]"
}

func (f *fakeProwlarr) lastSearch(t *testing.T) url.Values {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := len(f.asked) - 1; i >= 0; i-- {
		if u, _ := url.Parse(f.asked[i].URL); u.Path == "/api/v1/search" {
			return u.Query()
		}
	}
	t.Fatal("Prowlarr was not asked to search")
	return nil
}

func pIndexer(id int, name, protocol string, enable bool) string {
	b, _ := json.Marshal(map[string]any{"id": id, "name": name, "enable": enable, "protocol": protocol, "implementation": "Newznab",
		"capabilities": map[string]any{"categories": []map[string]any{{"id": 5000, "name": "TV", "subCategories": []map[string]any{{"id": 5040, "name": "TV/HD"}}}}}})
	return string(b)
}

const prowlarrURL = "http://prowlarr:9696"

func newProwlarrRig(t *testing.T, fp *fakeProwlarr, cfg ProwlarrConfig, logs *bytes.Buffer) *Service {
	t.Helper()
	r := newRig(t)
	o := Options{Repo: r.svc.Repo(), Fetcher: fp, Now: func() time.Time { return *r.now },
		Prowlarrs: func(context.Context) ([]ProwlarrConfig, error) { return []ProwlarrConfig{cfg}, nil }}
	if logs != nil {
		o.Logger = slog.New(slog.NewTextHandler(logs, nil))
	}
	return New(o)
}

func cfgOf(mode string) ProwlarrConfig {
	return ProwlarrConfig{ID: "int1", Name: "Prowlarr", URL: prowlarrURL + "/", APIKey: "PROWLARRKEY", Mode: mode, Every: time.Hour, Enabled: true}
}

func byRemote(t *testing.T, s *Service) map[int]Indexer {
	t.Helper()
	all, err := s.Repo().List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	out := map[int]Indexer{}
	for _, ix := range all {
		if ix.ManagedBy != "" {
			out[ix.RemoteID] = ix
		}
	}
	return out
}

// TestProwlarrSyncAddsUpdatesDisables: a sync adds the usenet indexers of Prowlarr
// as indexers of gonzbd at {prowlarr}/{id}/api with Prowlarr's key, skips the
// ones of another protocol, keeps a disabled one disabled with the reason, and later syncs
// follow Prowlarr: a rename or a new key is applied, the categories and limits
// the user set stay, an indexer Prowlarr no longer lists is switched off with the
// reason and not deleted, one it lists again comes back, and an unchanged
// Prowlarr changes nothing.
// Fails if an indexer of another protocol is added, the address or key is wrong, a user's
// categories or limits are overwritten, a removed indexer is deleted or left
// on, or a repeat sync writes anything.
func TestProwlarrSyncAddsUpdatesDisables(t *testing.T) {
	fp := &fakeProwlarr{}
	fp.setList(pIndexer(1, "NZBGeek", "usenet", true), pIndexer(2, "A Tracker", "other", true), pIndexer(7, "Off", "usenet", false))
	s := newProwlarrRig(t, fp, cfgOf(ModeSync), nil)
	ctx := context.Background()
	cfg := cfgOf(ModeSync)

	res, err := s.SyncProwlarr(ctx, cfg)
	if err != nil || res.Added != 2 || res.Updated != 0 || res.Disabled != 0 {
		t.Fatalf("first sync: %+v %v", res, err)
	}
	m := byRemote(t, s)
	a, off := m[1], m[7]
	if a.URL != prowlarrURL+"/1/api" || a.APIKey != "PROWLARRKEY" || !a.Enabled || a.Source != "prowlarr" || a.ManagedBy != "int1" || a.Name != "NZBGeek" {
		t.Errorf("added: %+v", a)
	}
	if off.Enabled || off.DisabledReason != ReasonOff {
		t.Errorf("an indexer Prowlarr has switched off is added switched off, with the reason: %+v", off)
	}
	if _, ok := m[2]; ok {
		t.Error("an indexer of another protocol was added")
	}
	if got := fp.asked[0].Header["X-Api-Key"]; got != "PROWLARRKEY" || strings.Contains(fp.asked[0].URL, "PROWLARRKEY") {
		t.Errorf("the key goes in the header: %+v", fp.asked[0])
	}
	if len(fp.asked[0].TrustHosts) != 1 || fp.asked[0].TrustHosts[0] != "prowlarr:9696" {
		t.Errorf("the request may reach Prowlarr's own private address, no other: %v", fp.asked[0].TrustHosts)
	}

	// The user's own settings.
	a.Categories, a.LimitHour, a.LimitDay = []int{5040}, 20, 200
	if err := s.Repo().Update(ctx, a); err != nil {
		t.Fatal(err)
	}
	// Prowlarr: a rename and a new key, 7 switched on.
	fp.setList(pIndexer(1, "NZBGeek (prowlarr)", "usenet", true), pIndexer(2, "A Tracker", "other", true), pIndexer(7, "Off", "usenet", true))
	cfg.APIKey = "PROWLARRKEY"
	res, err = s.SyncProwlarr(ctx, cfg)
	if err != nil || res.Updated != 2 || res.Added != 0 || res.Disabled != 0 {
		t.Fatalf("second sync: %+v %v", res, err)
	}
	m = byRemote(t, s)
	if m[1].Name != "NZBGeek (prowlarr)" || len(m[1].Categories) != 1 || m[1].Categories[0] != 5040 || m[1].LimitHour != 20 || m[1].LimitDay != 200 {
		t.Errorf("the name follows Prowlarr, the categories and limits stay: %+v", m[1])
	}
	if !m[7].Enabled || m[7].DisabledReason != "" {
		t.Errorf("an indexer Prowlarr switched on again is switched on: %+v", m[7])
	}

	// Nothing changed: nothing is written.
	res, err = s.SyncProwlarr(ctx, cfg)
	if err != nil || res.Added+res.Updated+res.Disabled != 0 || res.Unchanged != 2 {
		t.Errorf("a repeat sync: %+v %v", res, err)
	}

	// 1 is removed in Prowlarr, 7 is switched off.
	fp.setList(pIndexer(7, "Off", "usenet", false))
	res, err = s.SyncProwlarr(ctx, cfg)
	if err != nil || res.Disabled != 2 || res.Added != 0 {
		t.Fatalf("after removal: %+v %v", res, err)
	}
	m = byRemote(t, s)
	if len(m) != 2 {
		t.Fatalf("an indexer removed in Prowlarr is disabled, not deleted: %d managed", len(m))
	}
	if m[1].Enabled || m[1].DisabledReason != ReasonRemoved || len(m[1].Categories) != 1 || m[1].LimitHour != 20 {
		t.Errorf("removed in Prowlarr: %+v", m[1])
	}
	if m[7].Enabled || m[7].DisabledReason != ReasonOff {
		t.Errorf("switched off in Prowlarr: %+v", m[7])
	}
	res, _ = s.SyncProwlarr(ctx, cfg)
	if res.Disabled != 0 || res.Unchanged != 2 {
		t.Errorf("a repeat sync does not count them again: %+v", res)
	}

	// It comes back.
	fp.setList(pIndexer(1, "NZBGeek (prowlarr)", "usenet", true), pIndexer(7, "Off", "usenet", false))
	res, _ = s.SyncProwlarr(ctx, cfg)
	m = byRemote(t, s)
	if res.Updated != 1 || !m[1].Enabled || m[1].DisabledReason != "" || m[1].LimitHour != 20 {
		t.Errorf("an indexer that is listed again: %+v %+v", res, m[1])
	}

	// The same indexer listed with a protocol gonzbd does not search is no longer one for gonzbd.
	fp.setList(pIndexer(1, "NZBGeek (prowlarr)", "other", true), pIndexer(7, "Off", "usenet", false))
	res, _ = s.SyncProwlarr(ctx, cfg)
	m = byRemote(t, s)
	if res.Disabled != 1 || m[1].Enabled || m[1].DisabledReason != ReasonNotUse {
		t.Errorf("an indexer that changed to another protocol: %+v %+v", res, m[1])
	}

	st, err := s.Repo().SyncState(ctx, "int1")
	if err != nil || !st.OK || st.At.IsZero() || st.LastOKAt.IsZero() {
		t.Errorf("sync state: %+v %v", st, err)
	}
}

// TestProwlarrSyncLeavesManualIndexers: an indexer added by hand is never
// changed, disabled or deleted by a sync, whatever Prowlarr lists; a hand-added
// indexer at the same address as one of Prowlarr's is left alone and the Prowlarr
// one is not added a second time; an indexer imported once from this Prowlarr is
// adopted instead of duplicated; and an indexer the user switched off stays off
// while Prowlarr has it on.
// Fails if a manual indexer's name, address, key, limits or switch changes, or if
// a duplicate of an existing address is added.
func TestProwlarrSyncLeavesManualIndexers(t *testing.T) {
	fp := &fakeProwlarr{}
	fp.setList(pIndexer(1, "NZBGeek", "usenet", true), pIndexer(3, "Hand", "usenet", true), pIndexer(4, "Imported", "usenet", true), pIndexer(5, "Mine", "usenet", true))
	s := newProwlarrRig(t, fp, cfgOf(ModeSync), nil)
	ctx := context.Background()
	repo := s.Repo()
	mk := func(ix Indexer) Indexer {
		out, err := repo.Create(ctx, ix, t0)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	other := mk(Indexer{Name: "Other", URL: "http://other.test/api", APIKey: "OTHERKEY", Enabled: true, LimitHour: 5, Categories: []int{2000}})
	hand := mk(Indexer{Name: "Typed by hand", URL: prowlarrURL + "/3/api", APIKey: "HANDKEY", Enabled: true})
	imported := mk(Indexer{Name: "Imported", URL: prowlarrURL + "/4/api", APIKey: "PROWLARRKEY", Enabled: true, Source: "prowlarr", LimitDay: 9})

	res, err := s.SyncProwlarr(ctx, cfgOf(ModeSync))
	if err != nil || res.Added != 2 || res.SkippedManual != 1 {
		t.Fatalf("sync: %+v %v", res, err)
	}
	all, _ := repo.List(ctx)
	if len(all) != 5 {
		t.Fatalf("%d indexers: a duplicate was added", len(all))
	}
	got, _ := repo.Get(ctx, other.ID)
	if got.Name != "Other" || got.APIKey != "OTHERKEY" || got.LimitHour != 5 || got.ManagedBy != "" || !got.Enabled {
		t.Errorf("an unrelated manual indexer changed: %+v", got)
	}
	got, _ = repo.Get(ctx, hand.ID)
	if got.Name != "Typed by hand" || got.APIKey != "HANDKEY" || got.ManagedBy != "" {
		t.Errorf("a hand-added indexer at Prowlarr's address changed: %+v", got)
	}
	got, _ = repo.Get(ctx, imported.ID)
	if got.ManagedBy != "int1" || got.RemoteID != 4 || got.LimitDay != 9 {
		t.Errorf("an indexer imported once is adopted with its limits: %+v", got)
	}

	// Prowlarr loses everything: the manual ones stay on, the managed ones go off.
	fp.setList()
	res, err = s.SyncProwlarr(ctx, cfgOf(ModeSync))
	if err != nil || res.Disabled != 3 {
		t.Fatalf("empty Prowlarr: %+v %v", res, err)
	}
	for _, ix := range []Indexer{other, hand} {
		got, _ := repo.Get(ctx, ix.ID)
		if !got.Enabled || got.DisabledReason != "" {
			t.Errorf("%s was switched off: %+v", ix.Name, got)
		}
	}

	// The user's switch: off here, on in Prowlarr, stays off. (The sync brings back what it switched off itself.)
	fp.setList(pIndexer(1, "NZBGeek", "usenet", true))
	if _, err := s.SyncProwlarr(ctx, cfgOf(ModeSync)); err != nil {
		t.Fatal(err)
	}
	all, _ = repo.List(ctx)
	var mine Indexer
	for _, ix := range all {
		if ix.RemoteID == 1 {
			mine = ix
		}
	}
	mine.Enabled = false
	if err := repo.Update(ctx, mine); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SyncProwlarr(ctx, cfgOf(ModeSync)); err != nil {
		t.Fatal(err)
	}
	got, _ = repo.Get(ctx, mine.ID)
	if got.Enabled {
		t.Error("an indexer the user switched off was switched on by a sync")
	}

	// Deleting the integration releases the indexers: they are the user's own from then on.
	n, err := repo.ReleaseManaged(ctx, "int1")
	if err != nil || n == 0 {
		t.Fatalf("release: %d %v", n, err)
	}
	if got, _ = repo.Get(ctx, mine.ID); got.ManagedBy != "" || got.RemoteID != 0 {
		t.Errorf("released: %+v", got)
	}
}

// TestProwlarrSearch sends a search through Prowlarr with answers recorded from a
// real Prowlarr: one request to GET /api/v1/search with query, type, indexerIds,
// categories and limit as Prowlarr's SearchResource names them (a TV search puts
// the season and episode in the query as Prowlarr's tokens), the key in a header,
// the results listed with the Prowlarr indexer each came from, no address of a
// download in them, and gonzbd's own indexers not asked at all.
// Fails if more than one request is made, an own indexer is asked, a parameter is
// named another way, the key is in the address, a result lacks its indexer or
// category, or the download address is shown.
func TestProwlarrSearch(t *testing.T) {
	fp := &fakeProwlarr{search: fixtureBytes("search_tv.json")}
	cfg := cfgOf(ModeSearch)
	r := newRig(t)
	own := &fakeIndexer{caps: capsPlain, results: map[string]string{"search": rssDoc(item{"g1", "Own.Result", 1000, 1, time.Hour, 5040})}}
	r.add(t, "Own", "own.test", own, nil)
	s := New(Options{Repo: r.svc.Repo(), Fetcher: fetchFunc(func(ctx context.Context, req intake.FeedRequest) (intake.FeedResponse, error) {
		if strings.Contains(req.URL, "own.test") {
			return r.fs.FetchFeed(ctx, req)
		}
		return fp.FetchFeed(ctx, req)
	}), Now: func() time.Time { return t0 },
		Prowlarrs: func(context.Context) ([]ProwlarrConfig, error) { return []ProwlarrConfig{cfg}, nil }})
	ctx := context.Background()

	if mode, name := s.SearchSource(ctx); mode != "prowlarr" || name != "Prowlarr" {
		t.Errorf("source: %q %q", mode, name)
	}
	q := Query{Type: TypeTV, Q: "show name", Season: 1, Episode: 1, TVDB: "77", IndexerIDs: []string{"1"}, Categories: []int{5000}, Limit: 50}
	if ve := q.Validate(); ve != nil {
		t.Fatal(ve)
	}
	out, err := s.Search(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	if fp.searchBy != 1 || len(fp.asked) != 1 {
		t.Errorf("one request to Prowlarr, got %d searches of %d requests", fp.searchBy, len(fp.asked))
	}
	if own.count() != 0 {
		t.Errorf("gonzbd's own indexers were asked %d times", own.count())
	}
	req := fp.asked[0]
	p := fp.lastSearch(t)
	if strings.Contains(req.URL, "PROWLARRKEY") || req.Header["X-Api-Key"] != "PROWLARRKEY" {
		t.Errorf("the key belongs in the header: %+v", req)
	}
	if p.Get("type") != "tvsearch" || p.Get("query") != "show name{season:1}{episode:1}{tvdbid:77}" || p.Get("indexerIds") != "1" ||
		p.Get("categories") != "5000" || p.Get("limit") != "50" || p.Has("offset") {
		t.Errorf("parameters: %v", p)
	}
	if len(out.Indexers) != 1 || out.Indexers[0].ID != ProwlarrSearchID || out.Indexers[0].Status != StatusOK || out.Indexers[0].Count != 2 {
		t.Errorf("the search is one source: %+v", out.Indexers)
	}
	if len(out.Results) != 2 {
		t.Fatalf("results: %+v", out.Results)
	}
	var e2 Result
	for _, r := range out.Results {
		if strings.HasSuffix(r.Title, "S01E02.1080p.WEB.H264-GRP") {
			e2 = r
		}
	}
	if e2.Title != "Show.Name.S01E02.1080p.WEB.H264-GRP" || e2.Size != 2_300_000_000 || e2.Grabs != 6 || len(e2.Indexers) != 1 ||
		e2.Indexers[0].Name != "Fake Usenet" || e2.Indexers[0].ID != "prowlarr:1" || e2.Categories[0].Name != "TV/HD" || e2.Categories[0].ID != 5040 {
		t.Errorf("a result: %+v", e2)
	}
	body, _ := json.Marshal(out)
	if strings.Contains(string(body), "download") || strings.Contains(string(body), "PROWLARRKEY") || strings.Contains(string(body), "apikey") {
		t.Errorf("a download address or key is in the answer: %s", body)
	}
	ref, ok := s.Ref(e2.ID)
	if !ok || !strings.HasPrefix(ref.Link, "http://prowlarr:9696/1/download?apikey=PROWLARRKEY&link=") || len(ref.TrustHosts) != 1 || ref.TrustHosts[0] != "prowlarr:9696" {
		t.Errorf("the result id gives back Prowlarr's download link on Prowlarr's host: %+v %v", ref, ok)
	}
	if ref.Indexer != "Fake Usenet" || len(ref.Categories) == 0 || ref.Categories[0] != "TV/HD" {
		t.Errorf("ref: %+v", ref)
	}

	// A movie search, with an offset and no filter: Prowlarr's movie function and token.
	fp.search = []byte(`[{"guid":"t1","indexerId":4,"indexer":"Tracker","title":"A.Torrent","size":5,"protocol":"torrent","downloadUrl":"http://prowlarr:9696/4/download?apikey=PROWLARRKEY&link=x"},` +
		`{"guid":"u1","indexerId":2,"indexer":"Other","title":"Some.Movie.2024","size":8,"protocol":"usenet","publishDate":"2026-05-31T10:00:00Z","downloadUrl":"http://prowlarr:9696/2/download?apikey=PROWLARRKEY&link=y","categories":[{"id":2040,"name":"Movies/HD","subCategories":[]}]}]`)
	q = Query{Type: TypeMovie, Q: "some movie", IMDB: "1234567", Offset: 100}
	_ = q.Validate()
	out, err = s.Search(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	p = fp.lastSearch(t)
	if p.Get("type") != "movie" || p.Get("query") != "some movie{imdbid:tt1234567}" || p.Get("offset") != "100" || p.Has("indexerIds") || p.Has("categories") || p.Get("limit") != "200" {
		t.Errorf("movie parameters: %v", p)
	}
	if len(out.Results) != 2 || out.Results[0].Title != "Some.Movie.2024" || out.Results[0].Indexers[0].ID != "prowlarr:2" || out.Results[0].Protocol != ProtocolUsenet ||
		out.Results[1].Title != "A.Torrent" || out.Results[1].Protocol != ProtocolTorrent || out.Results[1].Seeders != nil {
		t.Errorf("a torrent release is listed next to a usenet one: %+v", out.Results)
	}

	// Not in the search mode, the own indexers are asked and Prowlarr is not.
	cfg.Mode = ModeSync
	fp.searchBy = 0
	out, err = s.Search(ctx, Query{Q: "own"})
	if err != nil || fp.searchBy != 0 || own.count() == 0 || len(out.Indexers) != 1 || out.Indexers[0].Name != "Own" {
		t.Errorf("sync mode searches the own indexers: %+v %v (own asked %d)", out.Indexers, err, own.count())
	}
}

// TestProwlarrDown: a Prowlarr that cannot answer is shown with its own message in
// the search outcome and in the sync state, a refused key says so without quoting
// it, the cause is logged once for the whole outage and once when it answers
// again, and a failed sync leaves the indexers as the last good sync made them.
// Fails if Prowlarr's message (the "message" of its error body, not the stack
// trace it also sends) is lost, the key reaches an answer or a log, the outage is
// logged on every request, or a failed sync changes an indexer.
func TestProwlarrDown(t *testing.T) {
	fp := &fakeProwlarr{search: fixtureBytes("search_tv.json")}
	fp.setList(pIndexer(1, "NZBGeek", "usenet", true))
	var logs bytes.Buffer
	s := newProwlarrRig(t, fp, cfgOf(ModeSearch), &logs)
	ctx := context.Background()
	cfg := cfgOf(ModeSync)
	if _, err := s.SyncProwlarr(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	before := byRemote(t, s)[1]
	good, _ := s.Repo().SyncState(ctx, "int1")

	// Prowlarr's own error: a 400 with {"message": ...} and a stack trace in "description".
	body := fixtureBytes("search_error.json")
	if !strings.Contains(string(body), `"description"`) {
		t.Fatal("the recorded error has no description")
	}
	fp.failure = &intake.StatusError{Code: 400, Status: "400 Bad Request", Body: body}
	q := Query{Q: "x"}
	_ = q.Validate()
	for i := range 3 {
		out, err := s.Search(ctx, q)
		if err != nil || len(out.Results) != 0 || len(out.Indexers) != 1 || out.Indexers[0].Status != StatusError {
			t.Fatalf("search %d: %+v %v", i, out, err)
		}
		if got := out.Indexers[0].Error; got != "Prowlarr answered 400 Bad Request: Search failed due to all selected indexers being unavailable" {
			t.Errorf("Prowlarr's message: %q", got)
		}
	}
	if n := strings.Count(logs.String(), "prowlarr: not answering"); n != 1 {
		t.Errorf("the outage is logged once, not %d times:\n%s", n, logs.String())
	}

	// A sync that fails keeps the indexers and says why.
	res, err := s.SyncProwlarr(ctx, cfg)
	if err == nil || !strings.Contains(err.Error(), "Search failed due to all selected indexers") || res.Added != 0 {
		t.Fatalf("a failing sync: %+v %v", res, err)
	}
	after := byRemote(t, s)[1]
	if after.URL != before.URL || after.Enabled != before.Enabled || after.Name != before.Name {
		t.Errorf("a failed sync changed an indexer: %+v -> %+v", before, after)
	}
	st, _ := s.Repo().SyncState(ctx, "int1")
	if st.OK || st.Error == "" || st.LastOKAt.IsZero() || !st.LastOKAt.Equal(good.LastOKAt) || st.Added != good.Added {
		t.Errorf("state after a failure keeps the last good one: %+v (good %+v)", st, good)
	}

	// A key Prowlarr refuses.
	fp.failure = &intake.StatusError{Code: 401, Status: "401 Unauthorized"}
	out, _ := s.Search(ctx, q)
	if out.Indexers[0].Error != "Prowlarr refused the API key" {
		t.Errorf("refused key: %q", out.Indexers[0].Error)
	}
	// A connection that fails with the key in its text.
	fp.failure = errors.New("dial tcp: lookup prowlarr: no such host (X-Api-Key PROWLARRKEY)")
	out, _ = s.Search(ctx, q)
	if strings.Contains(out.Indexers[0].Error, "PROWLARRKEY") || !strings.Contains(out.Indexers[0].Error, "no such host") {
		t.Errorf("connection failure: %q", out.Indexers[0].Error)
	}
	if strings.Contains(logs.String(), "PROWLARRKEY") {
		t.Errorf("the key is in the log:\n%s", logs.String())
	}
	if n := strings.Count(logs.String(), "prowlarr: not answering"); n != 1 {
		t.Errorf("still one outage, logged %d times", n)
	}

	// It answers again.
	fp.failure = nil
	out, _ = s.Search(ctx, q)
	if out.Indexers[0].Status != StatusOK || len(out.Results) != 2 {
		t.Errorf("recovered: %+v", out)
	}
	if n := strings.Count(logs.String(), "prowlarr: answering again"); n != 1 {
		t.Errorf("recovery is logged once, not %d times", n)
	}

	// A fresh outage is logged again.
	fp.failure = errors.New("connection refused")
	_, _ = s.Search(ctx, q)
	if n := strings.Count(logs.String(), "prowlarr: not answering"); n != 2 {
		t.Errorf("a second outage is logged: %d", n)
	}
}

// TestProwlarrProbe reads Prowlarr's system status and indexer list for the
// integration's test: the answer names the version and the indexers, torrent
// indexers are counted as skipped, nothing is changed, and a wrong address or key
// gets a message of its own.
// Fails if the test writes an indexer, calls another path, or hides why it failed.
func TestProwlarrProbe(t *testing.T) {
	fp := &fakeProwlarr{}
	fp.list = string(fixtureBytes("indexers.json"))
	s := newProwlarrRig(t, fp, cfgOf(ModeSync), nil)
	ctx := context.Background()
	line, err := s.ProbeProwlarr(ctx, prowlarrURL+"/", "PROWLARRKEY")
	if err != nil || line != "Prowlarr 3.1.0.5799, 1 usenet indexer, 0 torrent indexers" {
		t.Fatalf("probe: %q %v", line, err)
	}
	var paths []string
	for _, r := range fp.asked {
		u, _ := url.Parse(r.URL)
		paths = append(paths, u.Path)
		if r.TrustHosts[0] != "prowlarr:9696" {
			t.Errorf("trust: %v", r.TrustHosts)
		}
	}
	if strings.Join(paths, " ") != "/api/v1/system/status /api/v1/indexer" {
		t.Errorf("paths: %v", paths)
	}
	if all, _ := s.Repo().List(ctx); len(all) != 0 {
		t.Errorf("a test stored %d indexers", len(all))
	}
	if _, err := s.ProbeProwlarr(ctx, prowlarrURL, "WRONG"); err == nil || err.Error() != "Prowlarr refused the API key" {
		t.Errorf("wrong key: %v", err)
	}
	var fe *FieldError
	if _, err := s.ProbeProwlarr(ctx, "ftp://x", "k"); !errors.As(err, &fe) || fe.Field != "url" {
		t.Errorf("address: %v", err)
	}
	if _, err := s.ProbeProwlarr(ctx, prowlarrURL, ""); !errors.As(err, &fe) || fe.Field != "api_key" {
		t.Errorf("key: %v", err)
	}
}

// TestProwlarrSyncSchedule runs the scheduled sync: a sync that has not run is
// due at once, one that ran within its interval is not, and a failed one is tried
// again only after the interval, not every minute.
// Fails if the schedule syncs on every tick or never.
func TestProwlarrSyncSchedule(t *testing.T) {
	fp := &fakeProwlarr{}
	fp.setList(pIndexer(1, "NZBGeek", "usenet", true))
	r := newRig(t)
	cfg := cfgOf(ModeSync)
	var told []bool
	s := New(Options{Repo: r.svc.Repo(), Fetcher: fp, Now: func() time.Time { return *r.now },
		Prowlarrs: func(context.Context) ([]ProwlarrConfig, error) { return []ProwlarrConfig{cfg}, nil },
		OnProwlarrSync: func(_ context.Context, _ ProwlarrConfig, _ SyncResult, err error, scheduled bool) {
			told = append(told, err == nil && scheduled)
		}})
	ctx := context.Background()
	count := func() int { return len(fp.asked) }

	s.syncDue(ctx)
	if count() != 1 || len(byRemote(t, s)) != 1 || len(told) != 1 || !told[0] {
		t.Fatalf("the first tick syncs: %d requests", count())
	}
	*r.now = r.now.Add(30 * time.Minute)
	s.syncDue(ctx)
	if count() != 1 {
		t.Errorf("within the interval nothing is asked: %d", count())
	}
	*r.now = r.now.Add(31 * time.Minute)
	fp.failure = errors.New("connection refused")
	s.syncDue(ctx)
	if count() != 2 {
		t.Errorf("after the interval it syncs: %d", count())
	}
	*r.now = r.now.Add(5 * time.Minute)
	s.syncDue(ctx)
	if count() != 2 {
		t.Errorf("a failed sync waits for the interval too: %d", count())
	}
	cfg.Mode = ModeSearch
	*r.now = r.now.Add(2 * time.Hour)
	s.syncDue(ctx)
	if count() != 2 {
		t.Errorf("the search mode does not sync: %d", count())
	}
}
