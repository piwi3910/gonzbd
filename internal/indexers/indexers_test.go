package indexers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/store"
)

const capsDoc = `<?xml version="1.0" encoding="UTF-8"?>
<caps>
  <server version="1.0" title="Fake Indexer"/>
  <limits max="100" default="50"/>
  <retention days="3000"/>
  <searching>
    <search available="yes" supportedParams="q"/>
    <tv-search available="yes" supportedParams="q,rid,tvdbid,imdbid,season,ep"/>
    <movie-search available="yes" supportedParams="q,imdbid"/>
  </searching>
  <categories>
    <category id="2000" name="Movies"><subcat id="2040" name="HD"/></category>
    <category id="5000" name="TV"><subcat id="5040" name="HD"/><subcat id="5030" name="SD"/></category>
  </categories>
</caps>`

const capsPlain = `<caps><server title="Plain"/><searching><search available="yes" supportedParams="q"/>` +
	`<tv-search available="no" supportedParams=""/><movie-search available="no" supportedParams=""/></searching>` +
	`<categories><category id="5000" name="TV"/></categories></caps>`

type item struct {
	guid, title string
	size        int64
	grabs       int
	age         time.Duration
	cat         int
}

var t0 = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

func rssDoc(items ...item) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><rss version="2.0" xmlns:newznab="http://www.newznab.com/DTD/2010/feeds/attributes/"><channel><title>idx</title>` +
		`<newznab:response offset="0" total="` + fmt.Sprint(len(items)) + `"/>`)
	for _, it := range items {
		fmt.Fprintf(&b, `<item><title>%s</title><guid>%s</guid><link>http://idx.invalid/getnzb/%s?apikey=SECRETKEY</link>`+
			`<comments>http://idx.invalid/details/%s</comments><pubDate>%s</pubDate>`+
			`<enclosure url="http://idx.invalid/getnzb/%s?apikey=SECRETKEY" length="%d" type="application/x-nzb"/>`+
			`<newznab:attr name="category" value="%d"/><newznab:attr name="size" value="%d"/><newznab:attr name="grabs" value="%d"/></item>`,
			it.title, it.guid, it.guid, it.guid, t0.Add(-it.age).Format(time.RFC1123Z), it.guid, it.size, it.cat, it.size, it.grabs)
	}
	b.WriteString(`</channel></rss>`)
	return b.String()
}

// fakeIndexer answers like a Newznab server and remembers what it was asked.
type fakeIndexer struct {
	mu      sync.Mutex
	caps    string
	results map[string]string // the t function -> the answer
	failure error
	asked   []url.Values
}

// fakes maps a host to its indexer.
type fakes struct {
	mu sync.Mutex
	m  map[string]*fakeIndexer
}

func (fs *fakes) FetchFeed(_ context.Context, r intake.FeedRequest) (intake.FeedResponse, error) {
	u, err := url.Parse(r.URL)
	if err != nil {
		return intake.FeedResponse{}, err
	}
	fs.mu.Lock()
	f := fs.m[u.Host]
	fs.mu.Unlock()
	if f == nil {
		return intake.FeedResponse{}, errors.New("no such host")
	}
	q := u.Query()
	f.mu.Lock()
	defer f.mu.Unlock()
	f.asked = append(f.asked, q)
	if f.failure != nil {
		return intake.FeedResponse{}, f.failure
	}
	if q.Get("t") == "caps" {
		return intake.FeedResponse{Body: []byte(f.caps)}, nil
	}
	body, ok := f.results[q.Get("t")]
	if !ok {
		return intake.FeedResponse{Body: []byte(`<error code="203" description="Function not available"/>`)}, nil
	}
	return intake.FeedResponse{Body: []byte(body)}, nil
}

func (f *fakeIndexer) lastSearch() url.Values {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := len(f.asked) - 1; i >= 0; i-- {
		if f.asked[i].Get("t") != "caps" {
			return f.asked[i]
		}
	}
	return nil
}

func (f *fakeIndexer) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.asked)
}

type rig struct {
	svc *Service
	fs  *fakes
	now *time.Time
}

func newRig(t *testing.T) *rig {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	now := t0
	r := &rig{fs: &fakes{m: map[string]*fakeIndexer{}}, now: &now}
	r.svc = New(Options{Repo: NewRepo(st), Fetcher: r.fs, Now: func() time.Time { return *r.now }})
	return r
}

// add stores an indexer served by the fake at host.
func (r *rig) add(t *testing.T, name, host string, f *fakeIndexer, edit func(*Indexer)) Indexer {
	t.Helper()
	r.fs.m[host] = f
	ix := Indexer{Name: name, URL: "http://" + host + "/api", APIKey: "SECRETKEY", Enabled: true}
	if edit != nil {
		edit(&ix)
	}
	if ve := ix.Validate(); ve != nil {
		t.Fatal(ve)
	}
	out, err := r.svc.Repo().Create(context.Background(), ix, t0)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestIndexerCaps reads a t=caps answer: the categories (with their sub-categories),
// the search types with their supported parameters and the limits come out as the
// indexer states them, an error answer and a document that is not caps are refused
// with a message free of the key, and a saved indexer keeps what the test read.
// Fails if a supported parameter is lost or attributed to the wrong function, a
// sub-category loses its parent, the limits are not read, or the key reaches an error.
func TestIndexerCaps(t *testing.T) {
	c, err := ParseCaps([]byte(capsDoc))
	if err != nil {
		t.Fatal(err)
	}
	if c.Title != "Fake Indexer" || c.LimitMax != 100 || c.LimitDefault != 50 || c.RetentionDays != 3000 {
		t.Errorf("meta: %+v", c)
	}
	if !c.TV.Supports("season") || !c.TV.Supports("tvdbid") || c.TV.Supports("genre") || !c.Movie.Supports("imdbid") || c.Movie.Supports("tvdbid") {
		t.Errorf("params: tv %v movie %v", c.TV.Params, c.Movie.Params)
	}
	if len(c.Categories) != 5 || c.Categories[2].ID != 5000 || c.Categories[3].ID != 5040 || c.Categories[3].Parent != 5000 || c.Categories[3].Name != "TV > HD" {
		t.Errorf("categories: %+v", c.Categories)
	}
	plain, err := ParseCaps([]byte(capsPlain))
	if err != nil || plain.TV.Available || plain.TV.Supports("season") {
		t.Errorf("plain caps: %+v %v", plain, err)
	}

	var ie *Error
	if _, err := ParseCaps([]byte(`<error code="100" description="Incorrect user credentials"/>`)); !errors.As(err, &ie) || ie.Code != 100 || ie.Limit {
		t.Errorf("error answer: %v", err)
	}
	if _, err := ParseCaps([]byte(`<error code="500" description="Request limit reached"/>`)); !errors.As(err, &ie) || !ie.Limit {
		t.Errorf("limit answer: %v", err)
	}
	// nZEDb says 429 and NNTmux says 500 for the same limit; another 500 is not a limit.
	if _, err := ParseCaps([]byte(`<error code="429" description="Request limit reached (51/50)"/>`)); !errors.As(err, &ie) || !ie.Limit {
		t.Errorf("nZEDb limit answer: %v", err)
	}
	if _, err := ParseCaps([]byte(`<error code="500" description="Internal error"/>`)); !errors.As(err, &ie) || ie.Limit {
		t.Errorf("a 500 that is not a limit: %v", err)
	}
	if _, err := ParseCaps([]byte(`<html><body>login</body></html>`)); err == nil {
		t.Error("an HTML page was taken for caps")
	}

	r := newRig(t)
	f := &fakeIndexer{caps: capsDoc}
	ix := r.add(t, "Fake", "idx.test", f, nil)
	got, err := r.svc.Test(context.Background(), ix)
	if err != nil || got.Title != "Fake Indexer" {
		t.Fatalf("test: %+v %v", got, err)
	}
	stored, err := r.svc.Repo().Get(context.Background(), ix.ID)
	if err != nil || stored.Caps == nil || stored.Caps.LimitMax != 100 || stored.LastStatus != "ok" {
		t.Errorf("stored: %+v %v", stored, err)
	}
	if q := f.asked[0]; q.Get("t") != "caps" || q.Get("apikey") != "SECRETKEY" {
		t.Errorf("request: %v", q)
	}

	// A failing indexer: the error is kept on the indexer and never holds the key.
	f.failure = errors.New("the server answered 403 Forbidden for http://idx.test/api?apikey=SECRETKEY&t=caps")
	if _, err := r.svc.Test(context.Background(), ix); err == nil || strings.Contains(err.Error(), "SECRETKEY") {
		t.Errorf("failure: %v", err)
	}
	stored, _ = r.svc.Repo().Get(context.Background(), ix.ID)
	if stored.LastStatus != "error" || strings.Contains(stored.LastError, "SECRETKEY") {
		t.Errorf("stored failure: %+v", stored)
	}
}

// TestIndexerImportProwlarr imports from Prowlarr's API: the usenet and the torrent indexers
// are listed (one of another protocol is left out), each is stored with Prowlarr's
// per-indexer Newznab or Torznab address {prowlarr}/{id}/api and Prowlarr's key, the key goes
// to Prowlarr in a header and not in the address, importing twice adds nothing, and
// a refused key says so without quoting it.
// Fails if an indexer of another protocol is imported, a torrent indexer is not a Torznab one, the proxy address is another shape, the
// key is sent in the address, a repeat import duplicates, or the key reaches an error.
func TestIndexerImportProwlarr(t *testing.T) {
	r := newRig(t)
	var asked []intake.FeedRequest
	fetch := fetchFunc(func(_ context.Context, req intake.FeedRequest) (intake.FeedResponse, error) {
		asked = append(asked, req)
		if req.Header["X-Api-Key"] != "PROWLARRKEY" {
			return intake.FeedResponse{}, errors.New("the server answered 401 Unauthorized")
		}
		return intake.FeedResponse{Body: []byte(`[
			{"id":1,"name":"NZBGeek","enable":true,"protocol":"usenet","implementation":"Newznab"},
			{"id":2,"name":"A Tracker","enable":true,"protocol":"torrent","implementation":"Cardigann"},
			{"id":3,"name":"A Weird One","enable":true,"protocol":"other","implementation":"Cardigann"},
			{"id":7,"name":"Off","enable":false,"protocol":"usenet","implementation":"Newznab"}]`)}, nil
	})
	r.svc = New(Options{Repo: r.svc.Repo(), Fetcher: fetch, Now: func() time.Time { return t0 }})
	ctx := context.Background()

	list, err := r.svc.ListProwlarr(ctx, "http://prowlarr:9696/", "PROWLARRKEY")
	if err != nil || len(list) != 3 || list[0].ID != 1 || list[1].ID != 2 || list[1].Protocol != ProtocolTorrent || list[2].ID != 7 {
		t.Fatalf("list: %+v %v", list, err)
	}
	if got := asked[0]; got.URL != "http://prowlarr:9696/api/v1/indexer" || strings.Contains(got.URL, "PROWLARRKEY") {
		t.Errorf("request: %+v", got)
	}
	res, err := r.svc.ImportProwlarr(ctx, "http://prowlarr:9696", "PROWLARRKEY", nil)
	if err != nil || len(res.Imported) != 3 {
		t.Fatalf("import: %+v %v", res, err)
	}
	a, tor, b := res.Imported[0], res.Imported[1], res.Imported[2]
	if a.URL != "http://prowlarr:9696/1/api" || a.APIKey != "PROWLARRKEY" || !a.Enabled || a.Source != "prowlarr" || a.Name != "NZBGeek" {
		t.Errorf("imported: %+v", a)
	}
	if a.Type != TypeNewznab || tor.Type != TypeTorznab || tor.URL != "http://prowlarr:9696/2/api" {
		t.Errorf("a torrent indexer is a Torznab one: %+v %+v", a, tor)
	}
	if b.URL != "http://prowlarr:9696/7/api" || b.Enabled {
		t.Errorf("a disabled indexer of Prowlarr stays disabled: %+v", b)
	}
	again, err := r.svc.ImportProwlarr(ctx, "http://prowlarr:9696", "PROWLARRKEY", nil)
	if err != nil || len(again.Imported) != 0 || again.Skipped != 3 {
		t.Errorf("repeat import: %+v %v", again, err)
	}
	if all, _ := r.svc.Repo().List(ctx); len(all) != 3 {
		t.Errorf("%d indexers stored", len(all))
	}
	one, err := r.svc.ImportProwlarr(ctx, "http://prowlarr:9696", "PROWLARRKEY", []int{99})
	if err != nil || len(one.Imported) != 0 {
		t.Errorf("an id Prowlarr does not list: %+v %v", one, err)
	}

	_, err = r.svc.ListProwlarr(ctx, "http://prowlarr:9696", "WRONGKEY")
	if err == nil || strings.Contains(err.Error(), "WRONGKEY") || !strings.Contains(err.Error(), "refused") {
		t.Errorf("a refused key: %v", err)
	}
	var fe *FieldError
	if _, err := r.svc.ListProwlarr(ctx, "ftp://x", "k"); !errors.As(err, &fe) || fe.Field != "url" {
		t.Errorf("bad address: %v", err)
	}
	if _, err := r.svc.ListProwlarr(ctx, "http://prowlarr:9696", ""); !errors.As(err, &fe) || fe.Field != "api_key" {
		t.Errorf("missing key: %v", err)
	}
}

type fetchFunc func(context.Context, intake.FeedRequest) (intake.FeedResponse, error)

func (f fetchFunc) FetchFeed(ctx context.Context, r intake.FeedRequest) (intake.FeedResponse, error) {
	return f(ctx, r)
}

// TestIndexerSearchMerge searches three indexers at once: results are merged, the
// same GUID and the same normalised title with the same size are one result listed
// under every indexer that has it (the largest grab count kept), a different size
// is another release, the list sorts by age, size or grabs in either order, the
// filters cut by size and age, a result never carries the address of its NZB, and
// the id of a result gives it back to the service.
// Fails if a duplicate survives, a distinct release is merged away, an order is
// wrong, a filter does not apply, or an NZB address or key appears in a result.
func TestIndexerSearchMerge(t *testing.T) {
	r := newRig(t)
	a := &fakeIndexer{caps: capsPlain, results: map[string]string{"search": rssDoc(
		item{"g1", "Show.S01E01.1080p.WEB", 2000, 5, 2 * time.Hour, 5040},
		item{"g2", "Show.S01E02.1080p.WEB", 3000, 9, 30 * time.Hour, 5040},
		item{"g3", "Old.Show.S01E01", 500, 1, 400 * time.Hour, 5030})}}
	b := &fakeIndexer{caps: capsPlain, results: map[string]string{"search": rssDoc(
		item{"g1", "Show.S01E01.1080p.WEB", 2000, 12, 2 * time.Hour, 5040}, // the same GUID
		item{"h9", "show s01e02 1080p web", 3000, 4, 29 * time.Hour, 5040}, // the same title and size, another GUID
		item{"h8", "Show.S01E02.1080p.WEB", 3100, 4, 20 * time.Hour, 5040}, // the same title, another size
	)}}
	c := &fakeIndexer{caps: capsPlain, results: map[string]string{"search": rssDoc(item{"c1", "Show.S01E01.1080p.WEB", 2000, 1, 3 * time.Hour, 5040})}}
	r.add(t, "A", "a.test", a, nil)
	r.add(t, "B", "b.test", b, nil)
	r.add(t, "C", "c.test", c, nil)
	ctx := context.Background()

	q := Query{Q: "show"}
	if ve := q.Validate(); ve != nil {
		t.Fatal(ve)
	}
	out, err := r.svc.Search(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Indexers) != 3 || out.Indexers[0].Status != StatusOK || out.Indexers[1].Count != 3 {
		t.Errorf("indexers: %+v", out.Indexers)
	}
	// 3 + 3 + 1 results, minus the same GUID (g1) and the same title+size twice (h9, c1).
	if len(out.Results) != 4 || out.Total != 4 {
		t.Fatalf("%d results: %+v", len(out.Results), titles(out.Results))
	}
	byTitle := map[string]Result{}
	for _, x := range out.Results {
		byTitle[fmt.Sprintf("%s|%d", NormalizeTitle(x.Title), x.Size)] = x
	}
	e1 := byTitle["shows01e011080pweb|2000"]
	if len(e1.Indexers) != 3 || e1.Grabs != 12 {
		t.Errorf("episode 1 under %v with %d grabs", e1.Indexers, e1.Grabs)
	}
	if e2 := byTitle["shows01e021080pweb|3000"]; len(e2.Indexers) != 2 || e2.Indexers[0].Name != "A" {
		t.Errorf("episode 2 under %v", e2.Indexers)
	}
	if _, ok := byTitle["shows01e021080pweb|3100"]; !ok {
		t.Error("a release of another size was merged away")
	}
	if got := titles(out.Results); got[0] != "Show.S01E01.1080p.WEB" {
		t.Errorf("newest first: %v", got)
	}

	for _, c := range []struct {
		sort string
		asc  bool
		want string
	}{{SortAge, true, "Old.Show.S01E01"}, {SortSize, false, "Show.S01E02.1080p.WEB"}, {SortSize, true, "Old.Show.S01E01"}, {SortGrabs, false, "Show.S01E01.1080p.WEB"}} {
		q := Query{Q: "show", Sort: c.sort, Ascending: c.asc}
		_ = q.Validate()
		o, err := r.svc.Search(ctx, q)
		if err != nil || o.Results[0].Title != c.want {
			t.Errorf("sort %s asc=%v: first %q, want %q (%v)", c.sort, c.asc, o.Results[0].Title, c.want, err)
		}
	}
	q = Query{Q: "show", MinSize: 1000, MaxSize: 2500, MaxAge: 7}
	_ = q.Validate()
	if o, _ := r.svc.Search(ctx, q); len(o.Results) != 1 || o.Results[0].Size != 2000 {
		t.Errorf("filters: %v", titles(o.Results))
	}
	if q := a.lastSearch(); q.Get("maxage") != "7" || q.Get("t") != "search" || q.Get("q") != "show" {
		t.Errorf("request: %v", q)
	}

	rawJSON, _ := json.Marshal(out)
	raw := string(rawJSON)
	if strings.Contains(raw, "getnzb") || strings.Contains(raw, "SECRETKEY") {
		t.Errorf("an NZB address or key is in the results: %s", raw)
	}
	ref, ok := r.svc.Ref(e1.ID)
	if !ok || ref.Title != "Show.S01E01.1080p.WEB" || !strings.HasPrefix(ref.Link, "http://idx.invalid/getnzb/g1") || ref.Indexer != "A" {
		t.Errorf("ref: %+v %v", ref, ok)
	}
	if _, ok := r.svc.Ref("nope"); ok {
		t.Error("an unknown id gave a result")
	}
	*r.now = r.now.Add(40 * time.Minute)
	if _, ok := r.svc.Ref(e1.ID); !ok {
		t.Error("an id expired before 45 minutes")
	}
	*r.now = r.now.Add(10 * time.Minute)
	if _, ok := r.svc.Ref(e1.ID); ok {
		t.Error("an id outlived 45 minutes")
	}
}

func titles(rs []Result) []string {
	out := make([]string, len(rs))
	for i, x := range rs {
		out[i] = x.Title
	}
	return out
}

// TestIndexerTypedSearch checks which request each indexer gets: a TV search uses
// t=tvsearch with season, ep and the ids the caps list, a movie search t=movie with
// imdbid (the "tt" dropped), an indexer without the function gets t=search with the
// season and episode in the text, an id the caps do not list is not sent, an
// id-only search an indexer cannot answer is skipped, the enabled categories narrow
// the cat parameter, and the caps limit caps the result count.
// Fails if a parameter is sent that the caps do not list, one that they list is
// left out, or a search by id alone is sent as an empty search.
func TestIndexerTypedSearch(t *testing.T) {
	r := newRig(t)
	rich := &fakeIndexer{caps: capsDoc, results: map[string]string{"tvsearch": rssDoc(), "movie": rssDoc(), "search": rssDoc()}}
	plain := &fakeIndexer{caps: capsPlain, results: map[string]string{"search": rssDoc()}}
	r.add(t, "Rich", "rich.test", rich, func(ix *Indexer) { ix.Categories = []int{5040, 2040} })
	r.add(t, "Plain", "plain.test", plain, nil)
	ctx := context.Background()

	tv := Query{Type: TypeTV, Q: "Show", Season: 2, Episode: 5, TVDB: "12345", IMDB: "tt0944947", Limit: 500}
	if ve := tv.Validate(); ve != nil {
		t.Fatal(ve)
	}
	out, err := r.svc.Search(ctx, tv)
	if err != nil {
		t.Fatal(err)
	}
	q := rich.lastSearch()
	for k, v := range map[string]string{"t": "tvsearch", "q": "Show", "season": "2", "ep": "5", "tvdbid": "12345", "imdbid": "0944947", "limit": "100", "cat": "5040,2040"} {
		if q.Get(k) != v {
			t.Errorf("tvsearch %s = %q, want %q (%v)", k, q.Get(k), v, q)
		}
	}
	if p := plain.lastSearch(); p.Get("t") != "search" || p.Get("q") != "Show S02E05" || p.Get("season") != "" || p.Get("tvdbid") != "" || p.Get("imdbid") != "" {
		t.Errorf("an indexer without tvsearch got %v", p)
	}
	if out.Indexers[0].Status != StatusOK || out.Indexers[1].Status != StatusOK {
		t.Errorf("statuses %+v", out.Indexers)
	}

	// A season only; the movie type.
	s := Query{Type: TypeTV, Q: "Show", Season: 3}
	_ = s.Validate()
	if _, err := r.svc.Search(ctx, s); err != nil {
		t.Fatal(err)
	}
	if q := rich.lastSearch(); q.Get("season") != "3" || q.Get("ep") != "" {
		t.Errorf("season only: %v", q)
	}
	mv := Query{Type: TypeMovie, Q: "Heat", IMDB: "tt0113277", TVDB: "999"}
	_ = mv.Validate()
	if _, err := r.svc.Search(ctx, mv); err != nil {
		t.Fatal(err)
	}
	if q := rich.lastSearch(); q.Get("t") != "movie" || q.Get("imdbid") != "0113277" || q.Get("tvdbid") != "" || q.Get("q") != "Heat" {
		t.Errorf("movie: %v", q)
	}
	if p := plain.lastSearch(); p.Get("t") != "search" || p.Get("q") != "Heat" || p.Get("imdbid") != "" {
		t.Errorf("movie on a plain indexer: %v", p)
	}

	// An id only: the plain indexer cannot answer it and is skipped, not asked for everything.
	before := plain.count()
	idOnly := Query{Type: TypeMovie, IMDB: "tt0113277"}
	if ve := idOnly.Validate(); ve != nil {
		t.Fatal(ve)
	}
	out, err = r.svc.Search(ctx, idOnly)
	if err != nil {
		t.Fatal(err)
	}
	if out.Indexers[1].Status != StatusSkipped || plain.count() != before {
		t.Errorf("plain indexer: %+v asked %d more times", out.Indexers[1], plain.count()-before)
	}
	if out.Indexers[0].Status != StatusOK {
		t.Errorf("rich indexer: %+v", out.Indexers[0])
	}

	// Categories asked for are cut to the enabled ones: a parent asked for gives its enabled children.
	cat := Query{Q: "x", Categories: []int{5000}}
	_ = cat.Validate()
	out, _ = r.svc.Search(ctx, cat)
	if q := rich.lastSearch(); q.Get("cat") != "5040" {
		t.Errorf("cat: %q", q.Get("cat"))
	}
	none := Query{Q: "x", Categories: []int{3000}}
	_ = none.Validate()
	out, _ = r.svc.Search(ctx, none)
	if out.Indexers[0].Status != StatusSkipped {
		t.Errorf("an unsearched category: %+v", out.Indexers[0])
	}

	// Validation.
	for _, bad := range []Query{{Q: ""}, {Q: "x", Type: "music"}, {Q: "x", IMDB: "abc"}, {Q: "x", Sort: "price"}, {Q: "x", MinSize: 5, MaxSize: 1}} {
		if bad.Validate() == nil {
			t.Errorf("%+v was accepted", bad)
		}
	}
}

// TestIndexerSearchPartialFailure runs a search where one indexer fails, one has used
// up the limit set for it here, one says its own request limit is used up and one
// answers: the answer is still returned with each indexer's state, the limit that
// gonzbd sets is counted over a rolling hour and survives a restart, an indexer
// that said its limit is used up is left alone for a while, and no message carries
// the key.
// Fails if one bad indexer fails the search, a state is not reported per indexer,
// the per-hour limit lets a request through, or a key is in an error.
func TestIndexerSearchPartialFailure(t *testing.T) {
	r := newRig(t)
	good := &fakeIndexer{caps: capsPlain, results: map[string]string{"search": rssDoc(item{"g1", "Show.S01E01", 100, 1, time.Hour, 5030})}}
	broken := &fakeIndexer{caps: capsPlain, failure: errors.New("the server answered 503 Service Unavailable for http://broken.test/api?apikey=SECRETKEY")}
	limited := &fakeIndexer{caps: capsPlain, results: map[string]string{"search": rssDoc()}}
	theirs := &fakeIndexer{caps: capsPlain, results: map[string]string{"search": `<error code="500" description="Request limit reached"/>`}}
	r.add(t, "Good", "good.test", good, nil)
	r.add(t, "Broken", "broken.test", broken, nil)
	r.add(t, "Limited", "limited.test", limited, func(ix *Indexer) { ix.LimitHour = 2 })
	r.add(t, "Theirs", "theirs.test", theirs, nil)
	ctx := context.Background()
	q := Query{Q: "show"}
	_ = q.Validate()

	out, err := r.svc.Search(ctx, q)
	if err != nil {
		t.Fatalf("one bad indexer failed the search: %v", err)
	}
	if len(out.Results) != 1 {
		t.Errorf("results: %v", titles(out.Results))
	}
	st := map[string]IndexerStatus{}
	for _, s := range out.Indexers {
		st[s.Name] = s
	}
	if st["Good"].Status != StatusOK || st["Good"].Count != 1 {
		t.Errorf("good: %+v", st["Good"])
	}
	if st["Broken"].Status != StatusError || !strings.Contains(st["Broken"].Error, "503") || strings.Contains(st["Broken"].Error, "SECRETKEY") {
		t.Errorf("broken: %+v", st["Broken"])
	}
	if st["Theirs"].Status != StatusLimit || !strings.Contains(st["Theirs"].Error, "limit") {
		t.Errorf("theirs: %+v", st["Theirs"])
	}
	if st["Limited"].Status != StatusOK {
		t.Errorf("limited, first search: %+v", st["Limited"])
	}

	// The indexer that said its limit is used up is not asked again straight away.
	asked := theirs.count()
	out, _ = r.svc.Search(ctx, q)
	if out.Indexers[3].Status != StatusLimit || theirs.count() != asked {
		t.Errorf("theirs asked again: %+v (%d -> %d)", out.Indexers[3], asked, theirs.count())
	}
	// The limit set here: caps (1), a search (1) and another search (1) were three requests of a limit of two.
	if out.Indexers[2].Status != StatusLimit || !strings.Contains(out.Indexers[2].Error, "2 requests per hour") || out.Indexers[2].RetryAt.IsZero() {
		t.Errorf("limited: %+v", out.Indexers[2])
	}
	n := limited.count()
	// A new service on the same database (a restart) still counts them; an hour later it asks again.
	r.svc = New(Options{Repo: r.svc.Repo(), Fetcher: r.fs, Now: func() time.Time { return *r.now }})
	out, _ = r.svc.Search(ctx, q)
	if out.Indexers[2].Status != StatusLimit || limited.count() != n {
		t.Errorf("after a restart: %+v", out.Indexers[2])
	}
	*r.now = r.now.Add(61 * time.Minute)
	out, _ = r.svc.Search(ctx, q)
	if out.Indexers[2].Status != StatusOK || out.Indexers[3].Status != StatusLimit {
		t.Errorf("an hour later: %+v", out.Indexers)
	}

	// Every indexer failing is still an answer, not an error.
	r2 := newRig(t)
	r2.add(t, "Broken", "broken.test", broken, nil)
	o, err := r2.svc.Search(ctx, q)
	if err != nil || len(o.Results) != 0 || o.Indexers[0].Status != StatusError {
		t.Errorf("all failing: %+v %v", o, err)
	}
	// A disabled indexer is not asked.
	off := &fakeIndexer{caps: capsPlain, results: map[string]string{"search": rssDoc()}}
	r2.add(t, "Off", "off.test", off, func(ix *Indexer) { ix.Enabled = false })
	o, _ = r2.svc.Search(ctx, q)
	if len(o.Indexers) != 1 || off.count() != 0 {
		t.Errorf("disabled: %+v", o.Indexers)
	}
}

// TestIndexerLimitIsTheStatusNotADigitRun: only a server that answered 429 is a limit. A refusal
// that happens to carry the digits 429 in an address or port (an ephemeral port such as 42913)
// stays the refusal it is. Fails if the digits make an error a limit, which hid the "blocked" reason
// of a redirect to a private host whenever the test server's port began with 429, or if a real
// 429 is no longer read as a limit.
func TestIndexerLimitIsTheStatusNotADigitRun(t *testing.T) {
	for _, tc := range []struct {
		err   string
		limit bool
	}{
		{"the server answered 429 Too Many Requests", true},
		{"blocked: 127.0.0.1:42913 is a private address", false},
		{"dial tcp 10.4.29.7:80: connection refused", false},
		{"the server answered 500 Internal Server Error", false},
	} {
		r := newRig(t)
		ix := Indexer{Name: "x", URL: "http://h/api", APIKey: "K", Enabled: true}
		r.svc = New(Options{Repo: r.svc.Repo(), Now: func() time.Time { return t0 }, Fetcher: fetchFunc(func(context.Context, intake.FeedRequest) (intake.FeedResponse, error) {
			return intake.FeedResponse{}, errors.New(tc.err)
		})})
		_, err := r.svc.Test(context.Background(), ix)
		var ie *Error
		if !errors.As(err, &ie) {
			t.Fatalf("%q: error = %v", tc.err, err)
		}
		if ie.Limit != tc.limit {
			t.Errorf("%q: limit = %v, want %v (%q)", tc.err, ie.Limit, tc.limit, ie.Message)
		}
		if !tc.limit && !strings.Contains(ie.Message, strings.SplitN(tc.err, " ", 2)[0]) {
			t.Errorf("%q: the message lost the reason: %q", tc.err, ie.Message)
		}
	}
}
