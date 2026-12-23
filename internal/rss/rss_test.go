package rss

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/outbound"
	"github.com/piwi3910/gonzbd/internal/store"
)

var t0 = time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)

func ip(n int) *int { return &n }

type entry struct {
	guid, title, cat string
	size             int64
	age              time.Duration
}

// feedXML renders a newznab-style RSS feed whose links are NZB addresses on
// the fake indexer.
func feedXML(items ...entry) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><rss version="2.0" xmlns:newznab="http://www.newznab.com/DTD/2010/feeds/attributes/"><channel><title>idx</title>`)
	for _, e := range items {
		fmt.Fprintf(&b, `<item><title>%s</title><guid>%s</guid><link>http://idx.invalid/getnzb/%s.nzb?apikey=SECRETKEY</link><pubDate>%s</pubDate>`+
			`<category>%s</category><enclosure url="http://idx.invalid/getnzb/%s.nzb?apikey=SECRETKEY" length="%d" type="application/x-nzb"/>`+
			`<newznab:attr name="size" value="%d"/></item>`,
			e.title, e.guid, e.guid, t0.Add(-e.age).Format(time.RFC1123Z), e.cat, e.guid, e.size, e.size)
	}
	b.WriteString(`</channel></rss>`)
	return b.String()
}

func nzbBody(id string) string {
	return `<?xml version="1.0" encoding="UTF-8"?><nzb xmlns="http://www.newzbin.com/DTD/2003/nzb"><file poster="p@x" date="1700000000" ` +
		`subject="[1/1] - &quot;` + id + `.bin&quot; yEnc (1/1)"><groups><group>alt.binaries.test</group></groups>` +
		`<segments><segment bytes="100" number="1">` + id + `@x</segment></segments></file></nzb>`
}

// idx is a fake indexer reached only through the outbound proxy, like a real
// one: the proxy answers for every host.
type idx struct {
	mu      sync.Mutex
	feed    string
	hosts   []string
	feedHit int
	torrent []byte         // what /dl/file serves
	dl      map[string]int // the hits of each /dl/ path
}

func (x *idx) set(f string) {
	x.mu.Lock()
	x.feed = f
	x.mu.Unlock()
}

func (x *idx) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.hosts = append(x.hosts, r.Host)
	switch {
	case strings.HasPrefix(r.URL.Path, "/rss"):
		x.feedHit++
		if r.URL.Query().Get("apikey") != "SECRETKEY" {
			http.Error(w, "bad key", http.StatusForbidden)
			return
		}
		_, _ = w.Write([]byte(x.feed))
	case strings.HasPrefix(r.URL.Path, "/dl/"):
		if x.dl == nil {
			x.dl = map[string]int{}
		}
		x.dl[r.URL.Path]++
		if r.URL.Path != "/dl/file" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(x.torrent)
	case strings.HasPrefix(r.URL.Path, "/getnzb/"):
		id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/getnzb/"), ".nzb")
		_, _ = w.Write([]byte(nzbBody(id))) //nolint:gosec // test server
	default:
		http.NotFound(w, r)
	}
}

type env struct {
	st   *store.Store
	jobs *job.Repo
	repo *Repo
	svc  *Service
	idx  *idx
	feed Feed
	now  time.Time
	ev   []Event
}

func newEnv(t *testing.T) *env { return newEnvWith(t, nil) }

// newEnvWith is newEnv with the options of the intake service adjusted.
func newEnvWith(t *testing.T, mod func(*intake.Options)) *env {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	x := &idx{}
	proxy := httptest.NewServer(x)
	t.Cleanup(proxy.Close)
	var p outbound.Proxy
	if err := p.Set(proxy.URL); err != nil {
		t.Fatal(err)
	}
	jobs := job.NewRepo(st)
	cats := categories.NewRepo(st)
	iopts := intake.Options{Jobs: jobs, Categories: cats, CompleteDir: t.TempDir(), Proxy: p.Func(nil)}
	if mod != nil {
		mod(&iopts)
	}
	in := intake.New(iopts)
	t.Cleanup(in.Wait)
	e := &env{st: st, jobs: jobs, repo: NewRepo(st), idx: x, now: t0}
	e.svc = New(Options{Repo: e.repo, Source: in, Now: func() time.Time { return e.now }, Rand: func() float64 { return 0 },
		OnEvent: func(ev Event) { e.ev = append(e.ev, ev) }})
	f, err := e.repo.CreateFeed(t.Context(), Feed{Name: "idx", URL: "http://idx.invalid/rss?apikey=SECRETKEY", IntervalMinutes: 15,
		Category: "tv", Priority: ip(1), Enabled: true}, t0)
	if err != nil {
		t.Fatal(err)
	}
	e.feed = f
	return e
}

func (e *env) addRule(t *testing.T, r Rule) Rule {
	t.Helper()
	r.FeedID = e.feed.ID
	out, err := e.repo.AddRule(t.Context(), r, nil)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func (e *env) jobCount(t *testing.T) int {
	t.Helper()
	js, err := e.jobs.List(t.Context(), job.ListFilter{})
	if err != nil {
		t.Fatal(err)
	}
	return len(js)
}

func waitJobs(t *testing.T, e *env, n int) []job.Job {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		js, err := e.jobs.List(t.Context(), job.ListFilter{})
		if err != nil {
			t.Fatal(err)
		}
		ready := 0
		for _, j := range js {
			if j.State == job.Queued {
				ready++
			}
		}
		if ready == n && len(js) == n {
			return js
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d jobs, %d queued, want %d", len(js), ready, n)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// TestRSSFeedPoll covers acceptance criterion 1 end to end: a feed with a URL
// carrying a key, an interval, a category, a priority and an enable switch is
// fetched through the outbound proxy, its first fetch only marks what it lists
// as seen, a later fetch adds the accepted item with the feed's category and
// priority, and a disabled feed is not polled.
// Fails if: the fetch bypasses the proxy, the first fetch adds the backlog,
// the feed's category or priority is not applied, the poller ignores the
// interval or the enable switch, or an error shows the key.
func TestRSSFeedPoll(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	e.addRule(t, Rule{Action: ActionAccept, Title: "*1080p*"})
	e.idx.set(feedXML(entry{guid: "a1", title: "Show.S01E01.1080p", size: 1 << 30, age: time.Hour}))

	sum, err := e.svc.Fetch(ctx, e.feed.ID)
	if err != nil || sum.Error != "" {
		t.Fatalf("first fetch: %v %+v", err, sum)
	}
	if !sum.Seeded || sum.Items != 1 || sum.Taken != 0 {
		t.Fatalf("first fetch = %+v, want the existing item marked seen, none taken", sum)
	}
	if e.jobCount(t) != 0 {
		t.Fatal("the first fetch added the backlog")
	}
	if hosts := e.idx.hosts; len(hosts) != 1 || hosts[0] != "idx.invalid" {
		t.Fatalf("the proxy saw %v, want one request for idx.invalid", hosts)
	}

	e.idx.set(feedXML(
		entry{guid: "a2", title: "Show.S01E02.1080p", cat: "TV", size: 2 << 30, age: time.Minute},
		entry{guid: "a3", title: "Show.S01E02.720p", size: 1 << 30, age: time.Minute},
		entry{guid: "a1", title: "Show.S01E01.1080p", size: 1 << 30, age: time.Hour}))
	sum, err = e.svc.Fetch(ctx, e.feed.ID)
	if err != nil || sum.Error != "" || sum.Taken != 1 || sum.Items != 3 {
		t.Fatalf("second fetch: %v %+v", err, sum)
	}
	js := waitJobs(t, e, 1)
	if js[0].Name != "Show.S01E02.1080p" || js[0].Category != "tv" || js[0].Priority != 1 {
		t.Fatalf("job = %q category %q priority %d, want the feed's", js[0].Name, js[0].Category, js[0].Priority)
	}
	f, _ := e.repo.Feed(ctx, e.feed.ID)
	if f.LastStatus != "ok" || f.LastItems != 3 || f.LastTaken != 1 || f.FailCount != 0 {
		t.Fatalf("feed state = %+v", f)
	}
	if len(e.ev) != 1 || e.ev[0].Type != "rss.taken" {
		t.Fatalf("events = %+v, want one rss.taken", e.ev)
	}

	t.Run("the poller follows the interval and the switch", func(t *testing.T) {
		hits := e.idx.feedHit
		e.now = t0.Add(5 * time.Minute)
		e.svc.poll(ctx)
		if e.idx.feedHit != hits {
			t.Fatal("polled before the interval ran out")
		}
		e.now = t0.Add(16 * time.Minute)
		e.svc.poll(ctx)
		if e.idx.feedHit != hits+1 {
			t.Fatalf("feed hits %d, want %d once the interval ran out", e.idx.feedHit, hits+1)
		}
		f, _ := e.repo.Feed(ctx, e.feed.ID)
		f.Enabled = false
		if err := e.repo.UpdateFeed(ctx, f); err != nil {
			t.Fatal(err)
		}
		e.now = t0.Add(2 * time.Hour)
		e.svc.poll(ctx)
		if e.idx.feedHit != hits+1 {
			t.Fatal("a disabled feed was polled")
		}
	})

	t.Run("an error is recorded without the key, with backoff", func(t *testing.T) {
		f, _ := e.repo.Feed(ctx, e.feed.ID)
		f.URL = "http://idx.invalid/rss?apikey=WRONG"
		f.Enabled = true
		if err := e.repo.UpdateFeed(ctx, f); err != nil {
			t.Fatal(err)
		}
		sum, err := e.svc.Fetch(ctx, e.feed.ID)
		if err != nil || !strings.Contains(sum.Error, "403") {
			t.Fatalf("fetch = %+v, %v, want a 403 error", sum, err)
		}
		f, _ = e.repo.Feed(ctx, e.feed.ID)
		if f.LastStatus != "error" || f.FailCount != 1 || strings.Contains(f.LastError, "WRONG") {
			t.Fatalf("feed after the error = %+v", f)
		}
		if got, want := e.svc.delay(f, 3), 8*15*time.Minute; got != want {
			t.Fatalf("delay after 3 failures = %v, want %v", got, want)
		}
		if got := e.svc.delay(f, 30); got != 6*time.Hour {
			t.Fatalf("delay is capped at %v, got %v", 6*time.Hour, got)
		}
		last := e.ev[len(e.ev)-1]
		if last.Type != "rss.error" || strings.Contains(last.Detail, "WRONG") {
			t.Fatalf("last event = %+v", last)
		}
	})
}

// TestRSSFilterRules covers acceptance criterion 2: ordered rules accept,
// reject or require on title (wildcard or regular expression), size, age and
// category, and the first match decides.
// Fails if: a wildcard is not matched in full or ignores case, a regular
// expression is anchored, a later rule overrides an earlier accept or reject,
// require does not gate, an unknown size or date passes a bound, or an item no
// accept rule takes is not ignored.
func TestRSSFilterRules(t *testing.T) {
	day := 24 * time.Hour
	item := func(title string, size int64, age time.Duration, cats ...string) Item {
		return Item{Title: title, Size: size, Published: t0.Add(-age), Categories: cats, Link: "http://x/" + title}
	}
	type tc struct {
		name  string
		rules []Rule
		item  Item
		want  string
		rule  int
	}
	cases := []tc{
		{"no rules ignore everything", nil, item("Show.1080p", 1, 0), DecisionIgnore, 0},
		{"wildcard matches the whole title, any case", []Rule{{Action: ActionAccept, Title: "show*1080P"}}, item("Show.S01.1080p", 1, 0), DecisionAccept, 1},
		{"wildcard is anchored", []Rule{{Action: ActionAccept, Title: "1080p"}}, item("Show.1080p", 1, 0), DecisionIgnore, 0},
		{"question mark is one character", []Rule{{Action: ActionAccept, Title: "S0?E01"}}, item("s01e01", 1, 0), DecisionAccept, 1},
		{"wildcard escapes regex characters", []Rule{{Action: ActionAccept, Title: "a.b*"}}, item("axb", 1, 0), DecisionIgnore, 0},
		{"regex matches a part", []Rule{{Action: ActionAccept, Title: `re:s\d\d e\d\d|S\d\dE\d\d`}}, item("Show.S02E07.x264", 1, 0), DecisionAccept, 1},
		{"first match decides: reject before accept", []Rule{{Action: ActionReject, Title: "*cam*"}, {Action: ActionAccept, Title: "*"}}, item("Movie.CAM.2026", 1, 0), DecisionReject, 1},
		{"first match decides: accept before reject", []Rule{{Action: ActionAccept, Title: "*"}, {Action: ActionReject, Title: "*cam*"}}, item("Movie.CAM.2026", 1, 0), DecisionAccept, 1},
		{"require passes on to the next rule", []Rule{{Action: ActionRequire, Title: "*1080p*"}, {Action: ActionAccept, Title: "Show*"}}, item("Show.1080p", 1, 0), DecisionAccept, 2},
		{"require refuses what fails it", []Rule{{Action: ActionRequire, Title: "*1080p*"}, {Action: ActionAccept, Title: "*"}}, item("Show.720p", 1, 0), DecisionReject, 1},
		{"size minimum", []Rule{{Action: ActionAccept, SizeMin: 100}}, item("a", 99, 0), DecisionIgnore, 0},
		{"size maximum", []Rule{{Action: ActionAccept, SizeMax: 100}}, item("a", 101, 0), DecisionIgnore, 0},
		{"size within bounds", []Rule{{Action: ActionAccept, SizeMin: 50, SizeMax: 100}}, item("a", 75, 0), DecisionAccept, 1},
		{"unknown size does not pass a bound", []Rule{{Action: ActionAccept, SizeMax: 100}}, item("a", 0, 0), DecisionIgnore, 0},
		{"age within", []Rule{{Action: ActionAccept, MaxAgeHours: 48}}, item("a", 1, day), DecisionAccept, 1},
		{"age too old", []Rule{{Action: ActionAccept, MaxAgeHours: 48}}, item("a", 1, 3*day), DecisionIgnore, 0},
		{"unknown date does not pass an age", []Rule{{Action: ActionAccept, MaxAgeHours: 48}}, Item{Title: "a", Link: "l"}, DecisionIgnore, 0},
		{"category wildcard on any category", []Rule{{Action: ActionAccept, Category: "TV*"}}, item("a", 1, 0, "Movies", "TV > HD"), DecisionAccept, 1},
		{"category without a match", []Rule{{Action: ActionAccept, Category: "TV*"}}, item("a", 1, 0, "Movies"), DecisionIgnore, 0},
		{"every test of a rule must hold", []Rule{{Action: ActionAccept, Title: "*x*", SizeMax: 10}}, item("xx", 11, 0), DecisionIgnore, 0},
		{"a rule with no test matches all", []Rule{{Action: ActionReject}}, item("a", 1, 0), DecisionReject, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rs, err := Compile(c.rules)
			if err != nil {
				t.Fatal(err)
			}
			d := rs.Evaluate(c.item, t0)
			if d.Outcome != c.want || d.Rule != c.rule {
				t.Fatalf("decision = %s by rule %d (%s), want %s by rule %d", d.Outcome, d.Rule, d.Reason, c.want, c.rule)
			}
		})
	}

	t.Run("an accepting rule carries its options", func(t *testing.T) {
		rs, _ := Compile([]Rule{{Action: ActionAccept, Title: "*", SetCategory: "movies", SetPriority: ip(2), Pause: true}})
		d := rs.Evaluate(item("a", 1, 0), t0)
		if d.SetCategory != "movies" || d.SetPriority == nil || *d.SetPriority != 2 || !d.Pause {
			t.Fatalf("decision = %+v", d)
		}
	})

	t.Run("invalid rules are refused", func(t *testing.T) {
		for name, r := range map[string]Rule{
			"action":              {Action: "take"},
			"bad regex":           {Action: ActionAccept, Title: "re:(["},
			"size order":          {Action: ActionAccept, SizeMin: 10, SizeMax: 5},
			"options on a reject": {Action: ActionReject, SetCategory: "x"},
			"priority":            {Action: ActionAccept, SetPriority: ip(9)},
		} {
			if r.Validate() == nil {
				t.Errorf("%s: accepted", name)
			}
		}
	})

	t.Run("the rules a feed stores run in their order", func(t *testing.T) {
		e := newEnv(t)
		ctx := t.Context()
		a := e.addRule(t, Rule{Action: ActionAccept, Title: "*"})
		r := e.addRule(t, Rule{Action: ActionReject, Title: "*cam*"})
		if err := e.repo.ReorderRules(ctx, e.feed.ID, []string{r.ID, a.ID}); err != nil {
			t.Fatal(err)
		}
		rules, _ := e.repo.Rules(ctx, e.feed.ID)
		if len(rules) != 2 || rules[0].ID != r.ID || rules[1].Position != 1 {
			t.Fatalf("rules after reorder = %+v", rules)
		}
		if err := e.repo.ReorderRules(ctx, e.feed.ID, []string{r.ID}); err == nil {
			t.Fatal("a partial order was accepted")
		}
		rs, _ := Compile(rules)
		if d := rs.Evaluate(item("Movie.CAM", 1, 0), t0); d.Outcome != DecisionReject {
			t.Fatalf("decision after reorder = %+v", d)
		}
		if err := e.repo.DeleteRule(ctx, e.feed.ID, r.ID); err != nil {
			t.Fatal(err)
		}
		rules, _ = e.repo.Rules(ctx, e.feed.ID)
		if len(rules) != 1 || rules[0].Position != 0 {
			t.Fatalf("rules after delete = %+v", rules)
		}
	})
}

// TestRSSNoRepeat covers acceptance criterion 3 on the server side: an item
// that was taken is remembered and never added again, a rule change does not
// retake the backlog, a feed that asks for its backlog takes it at once, and
// the preview marks what a fetch would add without adding it.
// Fails if: a second fetch adds an item again, items a feed lists past the
// retention are forgotten while it still lists them, the preview takes or
// remembers anything, or the backlog switch is ignored.
func TestRSSNoRepeat(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	e.addRule(t, Rule{Action: ActionAccept, Title: "*"})
	e.idx.set(feedXML(entry{guid: "b1", title: "Old.Release", age: time.Hour}))
	if _, err := e.svc.Fetch(ctx, e.feed.ID); err != nil {
		t.Fatal(err)
	}
	both := feedXML(entry{guid: "b2", title: "New.Release", age: time.Minute}, entry{guid: "b1", title: "Old.Release", age: time.Hour})
	e.idx.set(both)

	t.Run("the preview takes nothing", func(t *testing.T) {
		pv, err := e.svc.Preview(ctx, e.feed.URL, mustRules(t, e), e.feed.ID, false)
		if err != nil {
			t.Fatal(err)
		}
		if pv.Total != 2 || pv.Would != 1 {
			t.Fatalf("preview = %+v, want 2 items of which 1 would be taken", pv)
		}
		for _, it := range pv.Items {
			switch it.Title {
			case "Old.Release":
				if it.Remembered != StateSeen || it.Would {
					t.Errorf("old item = %+v, want remembered as seen", it)
				}
			case "New.Release":
				if it.Remembered != "" || !it.Would || it.Decision.Rule != 1 {
					t.Errorf("new item = %+v, want it taken by rule 1", it)
				}
			}
			if strings.Contains(it.Link, "SECRETKEY") {
				t.Errorf("preview shows the key: %s", it.Link)
			}
		}
		if e.jobCount(t) != 0 {
			t.Fatal("the preview added a job")
		}
		if keys, _ := e.repo.SeenKeys(ctx, e.feed.ID); len(keys) != 1 {
			t.Fatalf("the preview remembered %d items, want 1", len(keys))
		}
	})

	for i := range 3 {
		sum, err := e.svc.Fetch(ctx, e.feed.ID)
		if err != nil || sum.Error != "" {
			t.Fatalf("fetch %d: %v %+v", i, err, sum)
		}
		wantTaken := 0
		if i == 0 {
			wantTaken = 1
		}
		if sum.Taken != wantTaken {
			t.Fatalf("fetch %d took %d, want %d", i, sum.Taken, wantTaken)
		}
		waitJobs(t, e, 1)
	}
	hist, _ := e.repo.History(ctx, e.feed.ID, 10)
	if len(hist) != 1 || hist[0].Title != "New.Release" || hist[0].State != StateTaken || hist[0].JobID == "" || hist[0].Rule != 1 {
		t.Fatalf("history = %+v", hist)
	}
	pv, _ := e.svc.Preview(ctx, e.feed.URL, mustRules(t, e), e.feed.ID, false)
	if pv.Would != 0 {
		t.Fatalf("after the fetches the preview would take %d, want 0", pv.Would)
	}

	t.Run("memory outlives the retention while the feed lists the item", func(t *testing.T) {
		e.now = t0.Add(SeenRetention + 48*time.Hour)
		if _, err := e.svc.Fetch(ctx, e.feed.ID); err != nil {
			t.Fatal(err)
		}
		if keys, _ := e.repo.SeenKeys(ctx, e.feed.ID); len(keys) != 2 {
			t.Fatalf("%d items remembered, want both still listed", len(keys))
		}
		e.idx.set(feedXML(entry{guid: "b9", title: "Other", age: time.Minute}))
		e.now = e.now.Add(SeenRetention + 48*time.Hour)
		if _, err := e.svc.Fetch(ctx, e.feed.ID); err != nil {
			t.Fatal(err)
		}
		keys, _ := e.repo.SeenKeys(ctx, e.feed.ID)
		if _, ok := keys[Item{GUID: "b2"}.Key()]; ok {
			t.Fatal("an item the feed stopped listing was kept past the retention")
		}
	})

	t.Run("a feed that wants its backlog takes it on the first fetch", func(t *testing.T) {
		e2 := newEnv(t)
		e2.addRule(t, Rule{Action: ActionAccept, Title: "*"})
		f := e2.feed
		f.TakeBacklog = true
		if err := e2.repo.UpdateFeed(ctx, f); err != nil {
			t.Fatal(err)
		}
		e2.idx.set(both)
		sum, err := e2.svc.Fetch(ctx, f.ID)
		if err != nil || sum.Taken != 2 || sum.Seeded {
			t.Fatalf("fetch = %+v, %v, want both items taken", sum, err)
		}
		waitJobs(t, e2, 2)
	})
}

func mustRules(t *testing.T, e *env) []Rule {
	t.Helper()
	r, err := e.repo.Rules(t.Context(), e.feed.ID)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// TestRSSParse covers the feed formats and the hardening of the decoder.
// Fails if: RSS, Atom or newznab attributes are not read, a document with an
// entity declaration is expanded, a document past the size cap is read, or
// something that is not a feed is accepted.
func TestRSSParse(t *testing.T) {
	rssDoc := `<?xml version="1.0"?><rss version="2.0" xmlns:newznab="http://www.newznab.com/DTD/2010/feeds/attributes/"><channel><item>
<title>A.Release</title><guid isPermaLink="false">g-1</guid><link>http://i/details/1</link><pubDate>Mon, 02 Jan 2006 15:04:05 +0000</pubDate>
<category>TV &gt; HD</category><enclosure url="http://i/getnzb/1.nzb" length="1234" type="application/x-nzb"/>
<newznab:attr name="category" value="5040"/><newznab:attr name="size" value="4321"/></item></channel></rss>`
	items, err := Parse(strings.NewReader(rssDoc))
	if err != nil || len(items) != 1 {
		t.Fatalf("rss: %v %+v", err, items)
	}
	it := items[0]
	if it.Title != "A.Release" || it.GUID != "g-1" || it.Link != "http://i/getnzb/1.nzb" || it.Size != 4321 ||
		strings.Join(it.Categories, "|") != "TV > HD|5040" || it.Published.Year() != 2006 {
		t.Fatalf("rss item = %+v", it)
	}

	atom := `<feed xmlns="http://www.w3.org/2005/Atom"><entry><title>B</title><id>urn:b</id><updated>2026-01-02T03:04:05Z</updated>
<link rel="alternate" href="http://i/b"/><link rel="enclosure" href="http://i/b.nzb" length="9"/><category term="Movies"/></entry></feed>`
	items, err = Parse(strings.NewReader(atom))
	if err != nil || len(items) != 1 || items[0].Link != "http://i/b.nzb" || items[0].GUID != "urn:b" || items[0].Categories[0] != "Movies" || items[0].Published.IsZero() {
		t.Fatalf("atom: %v %+v", err, items)
	}

	bomb := `<?xml version="1.0"?><!DOCTYPE rss [<!ENTITY a "AAAA"><!ENTITY b "&a;&a;&a;&a;"><!ENTITY x SYSTEM "file:///etc/passwd">]><rss><channel><item><title>&b;&x;</title></item></channel></rss>`
	if items, err := Parse(strings.NewReader(bomb)); err == nil {
		t.Fatalf("entities were expanded: %+v", items)
	}
	if _, err := Parse(strings.NewReader(`<html><body>login</body></html>`)); err == nil {
		t.Fatal("a web page was accepted as a feed")
	}
	big := `<rss><channel><item><title>` + strings.Repeat("a", MaxFeedBytes) + `</title></item></channel></rss>`
	if _, err := Parse(strings.NewReader(big)); err == nil {
		t.Fatal("a document past the size cap was read")
	}
	var many strings.Builder
	many.WriteString(`<rss><channel>`)
	for i := range MaxItems + 50 {
		fmt.Fprintf(&many, `<item><title>t%d</title></item>`, i)
	}
	many.WriteString(`</channel></rss>`)
	if items, err := Parse(strings.NewReader(many.String())); err != nil || len(items) != MaxItems {
		t.Fatalf("%d items, %v, want the cap of %d", len(items), err, MaxItems)
	}
}
