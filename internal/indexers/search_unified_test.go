package indexers

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

// unifiedRig has one Newznab and one Torznab indexer, with a result of each kind that reports its
// popularity and one of each that does not.
func unifiedRig(t *testing.T) (*rig, *fakeIndexer, *fakeIndexer) {
	t.Helper()
	r := newRig(t)
	nzb := &fakeIndexer{caps: capsPlain, results: map[string]string{"search": rssDoc(
		item{"n1", "Show.S01E01.NZB.Popular", 3000, 90, 2 * time.Hour, 5000},
		item{"n2", "Show.S01E01.NZB.Quiet", 5000, 0, 48 * time.Hour, 5000},
	)}}
	tz := &fakeIndexer{caps: capsPlain, results: map[string]string{"search": torzDoc(
		tzItem{guid: "t1", title: "Show.S01E01.Torrent.Seeded", size: 4000, seeders: 400, peers: 450, hash: hashA, magnet: magnetOf(hashA, "a"), age: 24 * time.Hour, cat: 5000},
		tzItem{guid: "t2", title: "Show.S01E01.Torrent.Unreported", size: 1000, seeders: -1, peers: -1, hash: hashB, magnet: magnetOf(hashB, "b"), age: 72 * time.Hour, cat: 5000},
	)}}
	r.add(t, "Usenet", "nzb.test", nzb, nil)
	r.add(t, "Tracker", "tz.test", tz, func(ix *Indexer) { ix.Type = TypeTorznab })
	return r, nzb, tz
}

func byTitle(out Outcome) map[string]Result {
	m := map[string]Result{}
	for _, x := range out.Results {
		m[x.Title] = x
	}
	return m
}

// TestSearchResultsCarryKindAndPopularity: every result says nzb or torrent, how old it is, its size and its
// popularity: grabs for an NZB, seeds for a torrent, nothing when the indexer does not report it.
// Fails if a kind is missing or wrong, the age is not derived from the publication date, or a torrent
// without seeders gets a popularity.
func TestSearchResultsCarryKindAndPopularity(t *testing.T) {
	r, _, _ := unifiedRig(t)
	q := Query{Q: "show"}
	_ = q.Validate()
	out, err := r.svc.Search(context.Background(), q)
	if err != nil {
		t.Fatal(err)
	}
	got := byTitle(out)
	if len(got) != 4 {
		t.Fatalf("results: %v", titles(out.Results))
	}
	for _, c := range []struct {
		title, kind string
		size, age   int64
		pop         *Popularity
	}{
		{"Show.S01E01.NZB.Popular", KindNZB, 3000, 7200, &Popularity{PopularityGrabs, 90}},
		{"Show.S01E01.NZB.Quiet", KindNZB, 5000, 172800, nil},
		{"Show.S01E01.Torrent.Seeded", KindTorrent, 4000, 86400, &Popularity{PopularitySeeds, 400}},
		{"Show.S01E01.Torrent.Unreported", KindTorrent, 1000, 259200, nil},
	} {
		x := got[c.title]
		if x.Kind != c.kind || x.Size != c.size || x.AgeSeconds == nil || *x.AgeSeconds != c.age {
			t.Errorf("%s: kind %q size %d age %v", c.title, x.Kind, x.Size, x.AgeSeconds)
		}
		switch {
		case c.pop == nil && x.Popularity != nil:
			t.Errorf("%s: popularity %+v, the indexer reports none", c.title, *x.Popularity)
		case c.pop != nil && (x.Popularity == nil || *x.Popularity != *c.pop):
			t.Errorf("%s: popularity %+v, want %+v", c.title, x.Popularity, c.pop)
		}
	}
}

// TestSearchUnifiedSort: NZBs and torrents are ordered together by size, age and popularity in one call, and a
// result with no popularity is last in either direction.
// Fails if a kind is sorted apart from the other, or an unknown popularity sorts as zero in front.
func TestSearchUnifiedSort(t *testing.T) {
	r, _, _ := unifiedRig(t)
	run := func(sort string, asc bool) []string {
		q := Query{Q: "show", Sort: sort, Ascending: asc}
		if ve := q.Validate(); ve != nil {
			t.Fatal(ve)
		}
		out, err := r.svc.Search(context.Background(), q)
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, x := range out.Results {
			names = append(names, strings.TrimPrefix(x.Title, "Show.S01E01."))
		}
		return names
	}
	for _, c := range []struct {
		sort string
		asc  bool
		want []string
	}{
		{SortSize, false, []string{"NZB.Quiet", "Torrent.Seeded", "NZB.Popular", "Torrent.Unreported"}},
		{SortSize, true, []string{"Torrent.Unreported", "NZB.Popular", "Torrent.Seeded", "NZB.Quiet"}},
		{SortAge, false, []string{"NZB.Popular", "Torrent.Seeded", "NZB.Quiet", "Torrent.Unreported"}},
		{SortAge, true, []string{"Torrent.Unreported", "NZB.Quiet", "Torrent.Seeded", "NZB.Popular"}},
		{SortPopularity, false, []string{"Torrent.Seeded", "NZB.Popular", "NZB.Quiet", "Torrent.Unreported"}},
		{SortPopularity, true, []string{"NZB.Popular", "Torrent.Seeded", "NZB.Quiet", "Torrent.Unreported"}},
	} {
		if got := run(c.sort, c.asc); !slices.Equal(got, c.want) {
			t.Errorf("sort %s asc=%v: %v, want %v", c.sort, c.asc, got, c.want)
		}
	}
}

// TestSearchHealthNotBlocking: a search shows a health check that was already made for the release (also under a
// new result id) and nothing else; it never asks anything but the indexers, so it cannot wait for a check.
// Fails if a search starts a check, a new search forgets a known check, or an unknown verdict is kept.
func TestSearchHealthNotBlocking(t *testing.T) {
	r, nzb, tz := unifiedRig(t)
	ctx := context.Background()
	q := Query{Q: "show"}
	_ = q.Validate()
	first, err := r.svc.Search(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range first.Results {
		if x.Health != nil {
			t.Errorf("%s: health %+v before any check", x.Title, x.Health)
		}
	}
	asked := nzb.count() + tz.count()
	got := byTitle(first)["Show.S01E01.NZB.Popular"]
	ref, ok := r.svc.Ref(got.ID)
	if !ok {
		t.Fatal("no ref")
	}
	pct := 97.5
	r.svc.NoteHealth(ref, "healthy", &pct)
	r.svc.NoteHealth(Ref{Title: "Show.S01E01.NZB.Quiet", Size: 5000}, "unknown", nil)

	second, err := r.svc.Search(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	if n := nzb.count() + tz.count() - asked; n != 2 { // one t=search each; no fetch for a health check
		t.Errorf("requests of the second search: %d", n)
	}
	h := byTitle(second)["Show.S01E01.NZB.Popular"].Health
	if h == nil || h.Verdict != "healthy" || h.Percent == nil || *h.Percent != pct || !h.CheckedAt.Equal(t0) {
		t.Errorf("known health: %+v", h)
	}
	if h := byTitle(second)["Show.S01E01.NZB.Quiet"].Health; h != nil {
		t.Errorf("an unknown verdict was kept: %+v", h)
	}
	// A check is only shown for as long as a result id lives.
	*r.now = r.now.Add(refTTL + time.Minute)
	third, _ := r.svc.Search(ctx, q)
	if h := byTitle(third)["Show.S01E01.NZB.Popular"].Health; h != nil {
		t.Errorf("health after expiry: %+v", h)
	}
}

// TestSearchPartialFailureCodes: an indexer that times out, is refused, is rate limited or answers an error is
// reported with a code and params next to the results of the others, which are all still there.
// Fails if a failure has no code, the params are missing, or one failure hides another indexer's results.
func TestSearchPartialFailureCodes(t *testing.T) {
	r, _, _ := unifiedRig(t)
	r.add(t, "Slow", "slow.test", &fakeIndexer{caps: capsPlain, failure: context.DeadlineExceeded}, nil)
	r.add(t, "Down", "down.test", &fakeIndexer{caps: capsPlain, failure: errors.New("the server answered 503 Service Unavailable")}, nil)
	r.add(t, "Theirs", "theirs.test", &fakeIndexer{caps: capsPlain, results: map[string]string{"search": `<error code="500" description="Request limit reached"/>`}}, nil)
	r.add(t, "Odd", "odd.test", &fakeIndexer{caps: capsPlain, results: map[string]string{"search": `<error code="300" description="Odd"/>`}}, nil)
	r.add(t, "Mine", "mine.test", &fakeIndexer{caps: capsPlain, results: map[string]string{"search": rssDoc()}}, func(ix *Indexer) { ix.LimitHour = 1 })
	q := Query{Q: "show"}
	_ = q.Validate()
	out, err := r.svc.Search(context.Background(), q)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Results) != 4 {
		t.Errorf("results hidden by failures: %v", titles(out.Results))
	}
	st := map[string]IndexerStatus{}
	for _, s := range out.Indexers {
		st[s.Name] = s
	}
	for _, c := range []struct {
		name, code string
		param      string
		value      any
	}{
		{"Slow", CodeTimeout, "seconds", int(r.svc.o.Timeout.Seconds())},
		{"Down", CodeHTTPStatus, "status", 503},
		{"Theirs", CodeRateLimit, "", nil},
		{"Odd", CodeIndexerError, "code", 300},
	} {
		s := st[c.name]
		if s.Code != c.code || s.Status == StatusOK {
			t.Errorf("%s: %+v", c.name, s)
			continue
		}
		if c.param != "" && s.Params[c.param] != c.value {
			t.Errorf("%s: params %v, want %s=%v", c.name, s.Params, c.param, c.value)
		}
	}
	for _, n := range []string{"Usenet", "Tracker"} {
		if st[n].Code != "" || st[n].Params != nil {
			t.Errorf("%s answered but has %+v", n, st[n])
		}
	}
	// The limit set here names when it lifts.
	out, _ = r.svc.Search(context.Background(), q)
	for _, s := range out.Indexers {
		if s.Name == "Mine" && (s.Code != CodeRateLimit || s.Params["retry_at"] == nil) {
			t.Errorf("own limit: %+v", s)
		}
	}
	// An id-only search an indexer cannot answer is a skip with its own code.
	idq := Query{IMDB: "tt1", Type: TypeMovie}
	_ = idq.Validate()
	out, _ = r.svc.Search(context.Background(), idq)
	for _, s := range out.Indexers {
		if s.Name == "Usenet" && (s.Status != StatusSkipped || s.Code != CodeNoSearch) {
			t.Errorf("skipped: %+v", s)
		}
	}
}
