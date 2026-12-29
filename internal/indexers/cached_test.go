package indexers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/debrid/debridtest"
	"github.com/piwi3910/gonzo/internal/outbound"
	"github.com/piwi3910/gonzo/internal/store"
)

// fakeDebrid is the debrid side of the search: one account, a set of cached hashes, and a record of the
// requests made.
type fakeDebrid struct {
	mu      sync.Mutex
	acct    DebridAccount
	none    bool // the category has no account
	cached  map[string]bool
	err     error
	block   chan struct{} // when set, Cached waits for it to close
	entered chan struct{} // told when a Cached call starts
	calls   [][]string
}

func newFakeDebrid(svc debrid.Service, cached ...string) *fakeDebrid {
	f := &fakeDebrid{acct: DebridAccount{ID: "acct1", Name: "Main", Service: string(svc), CacheCheck: svc.CacheCheck()}, cached: map[string]bool{}}
	for _, h := range cached {
		f.cached[h] = true
	}
	return f
}

func (f *fakeDebrid) Account(_ context.Context, id, _ string) (DebridAccount, bool, error) {
	if f.none && id == "" {
		return DebridAccount{}, false, nil
	}
	if id != "" && id != f.acct.ID {
		return DebridAccount{}, false, ErrNoDebridAccount
	}
	return f.acct, true, nil
}

func (f *fakeDebrid) Cached(ctx context.Context, _ string, hashes []string) (map[string]debrid.CacheState, error) {
	f.mu.Lock()
	f.calls = append(f.calls, append([]string(nil), hashes...))
	block, entered, err := f.block, f.entered, f.err
	f.mu.Unlock()
	if entered != nil {
		select {
		case entered <- struct{}{}:
		default:
		}
	}
	if block != nil {
		select {
		case <-block:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if err != nil {
		return nil, err
	}
	out := map[string]debrid.CacheState{}
	for _, h := range hashes {
		out[h] = debrid.CacheNotCached
		if f.cached[h] {
			out[h] = debrid.CacheCached
		}
	}
	return out, nil
}

func (f *fakeDebrid) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

// cachedRig is the unified rig with a debrid side, and n extra torrents of distinct hashes.
func cachedRig(t *testing.T, d DebridChecker, mod func(*Options)) (*rig, *fakeIndexer) {
	t.Helper()
	r, _, tz := unifiedRig(t)
	o := Options{Repo: r.svc.Repo(), Fetcher: r.fs, Now: func() time.Time { return *r.now }, Debrid: d}
	if mod != nil {
		mod(&o)
	}
	r.svc = New(o)
	return r, tz
}

func hashN(i int) string { return fmt.Sprintf("%040x", i+1) }

// manyTorrents makes a Torznab answer with n torrents of distinct hashes.
func manyTorrents(n int) string {
	items := make([]tzItem, n)
	for i := range items {
		h := hashN(i)
		items[i] = tzItem{guid: "g" + h[30:], title: fmt.Sprintf("Show.S01E01.T%03d", i), size: int64(1000 + i), seeders: 5, peers: 6, hash: h, magnet: magnetOf(h, "x"), age: time.Hour, cat: 5000}
	}
	return torzDoc(items...)
}

func search(t *testing.T, r *rig, q Query) Outcome {
	t.Helper()
	if q.Q == "" {
		q.Q = "show"
	}
	_ = q.Validate()
	out, err := r.svc.Search(context.Background(), q)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func idsOf(out Outcome, kind string) []string {
	var ids []string
	for _, x := range out.Results {
		if x.Kind == kind {
			ids = append(ids, x.ID)
		}
	}
	return ids
}

// TestSearchResultsCachedFlag: a torrent result carries cached, not_cached or unknown for the chosen account
// (the category's account when none is named), a usenet result carries none, and what a check found shows
// in the next search. Fails if a torrent has no cached value, a usenet result has one, the wrong torrent is
// marked, the explicit account is ignored, or an unknown account is accepted.
func TestSearchResultsCachedFlag(t *testing.T) {
	fd := newFakeDebrid(debrid.Premiumize, hashA)
	r, _ := cachedRig(t, fd, nil)
	first := search(t, r, Query{})
	if first.Debrid == nil || first.Debrid.ID != "acct1" || !first.Debrid.CacheCheck {
		t.Fatalf("account of the marks: %+v", first.Debrid)
	}
	for _, x := range first.Results {
		switch {
		case x.Kind == KindTorrent && x.Cached != debrid.CacheUnknown:
			t.Errorf("%s before a check: %q", x.Title, x.Cached)
		case x.Kind == KindNZB && x.Cached != "":
			t.Errorf("usenet result %s has cached %q", x.Title, x.Cached)
		}
	}
	ans, err := r.svc.CheckCached(context.Background(), "", "", idsOf(first, KindTorrent))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]debrid.CacheState{"Show.S01E01.Torrent.Seeded": debrid.CacheCached, "Show.S01E01.Torrent.Unreported": debrid.CacheNotCached}
	for _, x := range first.Results {
		if w, ok := want[x.Title]; ok && ans.Results[x.ID] != w {
			t.Errorf("%s: follow-up says %q, want %q", x.Title, ans.Results[x.ID], w)
		}
	}
	// The next search shows the known answers at once, and asks nothing.
	n := fd.callCount()
	second := search(t, r, Query{Account: "acct1"})
	if fd.callCount() != n {
		t.Error("a search asked the service")
	}
	for _, x := range second.Results {
		if w, ok := want[x.Title]; ok && x.Cached != w {
			t.Errorf("%s in the next search: %q, want %q", x.Title, x.Cached, w)
		}
	}
	if _, err := r.svc.Search(context.Background(), Query{Q: "show", Account: "nope", Limit: 10}); err == nil {
		t.Error("an unknown account was accepted")
	}
	// The JSON of the answer says cached for torrents only.
	b, _ := json.Marshal(second)
	if strings.Count(string(b), `"cached":`) != 2 {
		t.Errorf("cached in the JSON: %s", b)
	}
}

// TestSearchCachedNeverBlocksList: the search returns at once, with unknown, however slow the service is: it
// does not even ask it. A follow-up that is slow gives up at its timeout and leaves unknown. Fails if a
// search waits for the service or asks it, or a slow follow-up blocks past its time limit.
func TestSearchCachedNeverBlocksList(t *testing.T) {
	fd := newFakeDebrid(debrid.TorBox, hashA)
	fd.block = make(chan struct{})
	defer close(fd.block)
	r, _ := cachedRig(t, fd, func(o *Options) { o.CacheTimeout = 150 * time.Millisecond })
	done := make(chan Outcome, 1)
	go func() { done <- search(t, r, Query{}) }()
	var out Outcome
	select {
	case out = <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the search waited for the service")
	}
	if fd.callCount() != 0 {
		t.Errorf("the search asked the service %d times", fd.callCount())
	}
	start := time.Now()
	ans, err := r.svc.CheckCached(context.Background(), "", "", idsOf(out, KindTorrent))
	if err != nil {
		t.Fatal(err)
	}
	if time.Since(start) > 3*time.Second {
		t.Errorf("the follow-up took %v", time.Since(start))
	}
	for id, st := range ans.Results {
		if st != debrid.CacheUnknown {
			t.Errorf("%s: %q after a timeout", id, st)
		}
	}
}

// TestSearchCachedFollowUpBatch: one follow-up call answers for all the ids it is given: the hashes go to the
// service in requests of at most 100, each hash once, and the answer has an entry per id. Fails if an
// id is missing, a request carries more than 100 hashes, or a hash is asked twice.
func TestSearchCachedFollowUpBatch(t *testing.T) {
	fd := newFakeDebrid(debrid.Premiumize, hashN(0), hashN(150))
	r, tz := cachedRig(t, fd, nil)
	tz.results["search"] = manyTorrents(250)
	out := search(t, r, Query{Limit: 500})
	ids := idsOf(out, KindTorrent)
	if len(ids) != 250 {
		t.Fatalf("torrent results: %d", len(ids))
	}
	ans, err := r.svc.CheckCached(context.Background(), "", "", append(ids, "expired-id"))
	if err != nil {
		t.Fatal(err)
	}
	if len(ans.Results) != 251 || ans.Results["expired-id"] != debrid.CacheUnknown {
		t.Errorf("answers: %d", len(ans.Results))
	}
	if n := fd.callCount(); n != 3 {
		t.Errorf("service requests: %d, want 3", n)
	}
	seen := map[string]int{}
	for _, c := range fd.calls {
		if len(c) > 100 {
			t.Errorf("a request carried %d hashes", len(c))
		}
		for _, h := range c {
			seen[h]++
		}
	}
	if len(seen) != 250 {
		t.Errorf("hashes asked: %d", len(seen))
	}
	for h, n := range seen {
		if n != 1 {
			t.Errorf("%s asked %d times", h, n)
		}
	}
	cachedN := 0
	for _, st := range ans.Results {
		if st == debrid.CacheCached {
			cachedN++
		}
	}
	if cachedN != 2 {
		t.Errorf("cached answers: %d", cachedN)
	}
}

// TestSearchCachedServiceWithoutCheck: a service with no cache check (Real-Debrid, AllDebrid) leaves every
// torrent unknown without a request; a service whose check fails does the same, without an error, and is
// not asked again for half a minute; a category with no account has nothing to mark against. Fails if a
// request goes to a service without a check, a failure breaks the search or the follow-up, or a failing
// service is hammered.
func TestSearchCachedServiceWithoutCheck(t *testing.T) {
	ctx := context.Background()
	rd := newFakeDebrid(debrid.RealDebrid)
	r, _ := cachedRig(t, rd, nil)
	out := search(t, r, Query{})
	ans, err := r.svc.CheckCached(ctx, "", "", idsOf(out, KindTorrent))
	if err != nil || rd.callCount() != 0 || ans.Debrid == nil || ans.Debrid.CacheCheck {
		t.Fatalf("real-debrid: %v calls=%d %+v", err, rd.callCount(), ans.Debrid)
	}
	for _, st := range ans.Results {
		if st != debrid.CacheUnknown {
			t.Errorf("real-debrid answer %q", st)
		}
	}

	bad := newFakeDebrid(debrid.TorBox, hashA)
	bad.err = errors.New("TorBox: HTTP 500")
	r, _ = cachedRig(t, bad, nil)
	out = search(t, r, Query{})
	ans, err = r.svc.CheckCached(ctx, "", "", idsOf(out, KindTorrent))
	if err != nil {
		t.Fatalf("a failed check is an error: %v", err)
	}
	for _, st := range ans.Results {
		if st != debrid.CacheUnknown {
			t.Errorf("failed check answer %q", st)
		}
	}
	_, _ = r.svc.CheckCached(ctx, "", "", idsOf(out, KindTorrent))
	if bad.callCount() != 1 {
		t.Errorf("a failing service was asked %d times in a row", bad.callCount())
	}
	*r.now = r.now.Add(time.Minute)
	bad.mu.Lock()
	bad.err = nil
	bad.mu.Unlock()
	ans, _ = r.svc.CheckCached(ctx, "", "", idsOf(search(t, r, Query{}), KindTorrent))
	if bad.callCount() != 2 {
		t.Errorf("no new check after the failure aged: %d", bad.callCount())
	}
	got := 0
	for _, st := range ans.Results {
		if st == debrid.CacheCached {
			got++
		}
	}
	if got != 1 {
		t.Errorf("recovered answers: %v", ans.Results)
	}

	none := newFakeDebrid(debrid.TorBox)
	none.none = true
	r, _ = cachedRig(t, none, nil)
	out = search(t, r, Query{})
	if out.Debrid != nil {
		t.Errorf("an account with no category: %+v", out.Debrid)
	}
	ans, err = r.svc.CheckCached(ctx, "", "", idsOf(out, KindTorrent))
	if err != nil || ans.Debrid != nil || none.callCount() != 0 {
		t.Errorf("no account: %v %+v %d", err, ans.Debrid, none.callCount())
	}
	if _, err = r.svc.CheckCached(ctx, "nope", "", nil); err == nil {
		t.Error("an unknown account was accepted")
	}
	// Without any debrid side the torrents are unknown.
	r, _ = cachedRig(t, nil, nil)
	for _, x := range search(t, r, Query{}).Results {
		if x.Kind == KindTorrent && x.Cached != debrid.CacheUnknown {
			t.Errorf("no debrid: %q", x.Cached)
		}
	}
}

// TestSearchCachedBatchedAndRateLimited: answers are kept for the TTL (no second request for the same
// hashes), then asked again; an account gets at most CacheCalls requests a minute, and what the budget
// does not cover stays unknown instead of waiting. Fails if the same hashes are asked twice within the
// TTL, an answer outlives it, or one search makes more requests than the budget.
func TestSearchCachedBatchedAndRateLimited(t *testing.T) {
	ctx := context.Background()
	fd := newFakeDebrid(debrid.Premiumize, hashN(0))
	r, tz := cachedRig(t, fd, func(o *Options) { o.CacheCalls = 2; o.CacheTTL = 5 * time.Minute })
	tz.results["search"] = manyTorrents(250) // three batches of 100, 100, 50
	ids := idsOf(search(t, r, Query{Limit: 500}), KindTorrent)
	ans, _ := r.svc.CheckCached(ctx, "", "", ids)
	if fd.callCount() != 2 {
		t.Fatalf("requests with a budget of 2: %d", fd.callCount())
	}
	known, unknown := 0, 0
	for _, st := range ans.Results {
		if st == debrid.CacheUnknown {
			unknown++
		} else {
			known++
		}
	}
	if known != 200 || unknown != 50 {
		t.Errorf("known %d unknown %d, want 200 and 50", known, unknown)
	}
	// Within the TTL and the minute: the known ones come from memory and the budget is spent.
	_, _ = r.svc.CheckCached(ctx, "", "", ids)
	if fd.callCount() != 2 {
		t.Errorf("a second follow-up made requests: %d", fd.callCount())
	}
	// A minute later the budget is back: only the 50 that were left out are asked, in one request.
	*r.now = r.now.Add(61 * time.Second)
	_, _ = r.svc.CheckCached(ctx, "", "", ids)
	if fd.callCount() != 3 || len(fd.calls[2]) != 50 {
		t.Errorf("after a minute: %d requests, last %d hashes", fd.callCount(), len(fd.calls[len(fd.calls)-1]))
	}
	// After the TTL everything is asked again.
	*r.now = r.now.Add(6 * time.Minute)
	_, _ = r.svc.CheckCached(ctx, "", "", ids)
	if fd.callCount() != 5 { // the budget allows two more
		t.Errorf("after the TTL: %d requests", fd.callCount())
	}
	if _, err := r.svc.CheckCached(ctx, "", "", make([]string, MaxCachedIDs+1)); err == nil {
		t.Error("too many ids accepted")
	}
}

// TestSearchCachedRedaction: with the real debrid client against a fake service, the account's token is in
// the request to the service only: not in the search or follow-up answer, not in the logs, also when the
// service fails. Fails if the token reaches any of them.
func TestSearchCachedRedaction(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	fake := debridtest.New(t, debrid.Premiumize)
	fake.SetCached(hashA)
	accts := debrid.NewAccounts(st)
	acct, err := accts.Create(ctx, debrid.Account{Name: "main", Service: debrid.Premiumize, Token: debridtest.Token})
	if err != nil {
		t.Fatal(err)
	}
	mgr := debrid.NewManager(debrid.Options{Accounts: accts, BaseURL: func(debrid.Service) string { return fake.BaseURL() },
		HTTP: debrid.NewHTTPClient(outbound.Guard{AllowPrivate: func(context.Context) bool { return true }}, nil)})
	var logs bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	r, _ := cachedRig(t, realDebrid{mgr}, func(o *Options) { o.Logger = log })
	out := search(t, r, Query{Account: acct.ID})
	var all []byte
	b, _ := json.Marshal(out)
	all = append(all, b...)
	ans, err := r.svc.CheckCached(ctx, acct.ID, "", idsOf(out, KindTorrent))
	if err != nil {
		t.Fatal(err)
	}
	if ans.Results[idOf(out, "Show.S01E01.Torrent.Seeded")] != debrid.CacheCached {
		t.Errorf("the real client's answer: %v", ans.Results)
	}
	b, _ = json.Marshal(ans)
	all = append(all, b...)
	// Now the service fails, and a different hash is asked.
	fake.SetCacheFail(true)
	*r.now = r.now.Add(11 * time.Minute)
	_, err = r.svc.CheckCached(ctx, acct.ID, "", idsOf(out, KindTorrent))
	if err != nil {
		t.Errorf("a failed check returned %v", err)
	} else if !strings.Contains(logs.String(), "cache check failed") {
		t.Errorf("the failure was not logged: %q", logs.String())
	}
	all = append(all, logs.Bytes()...)
	if strings.Contains(string(all), debridtest.Token) {
		t.Errorf("the token is in the output: %s", all)
	}
	// The check is only worth something if the token did go to the service.
	sent := false
	for _, a := range fake.CallList() {
		sent = sent || strings.Contains(a, "cache/check")
	}
	if !sent {
		t.Error("the fake never saw a cache check")
	}
}

func idOf(out Outcome, title string) string {
	for _, x := range out.Results {
		if x.Title == title {
			return x.ID
		}
	}
	return ""
}

// realDebrid adapts the debrid manager the way cmd/gonzod does.
type realDebrid struct{ m *debrid.Manager }

func (d realDebrid) Account(ctx context.Context, id, _ string) (DebridAccount, bool, error) {
	a, err := d.m.Accounts().Get(ctx, id)
	if err != nil {
		return DebridAccount{}, false, ErrNoDebridAccount
	}
	return DebridAccount{ID: a.ID, Name: a.Name, Service: string(a.Service), CacheCheck: a.Service.CacheCheck()}, true, nil
}

func (d realDebrid) Cached(ctx context.Context, id string, hashes []string) (map[string]debrid.CacheState, error) {
	return d.m.Cached(ctx, id, hashes)
}
