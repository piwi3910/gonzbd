package sabimport

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/rss"
)

const rssIni = `__version__ = 19
[misc]
rss_rate = 30
[rss]
[[tv]]
enable = 1
uri = "https://a.example/rss?apikey=KEY-A&t=5040", "https://b.example/api?r=KEY-B&i=77"
cat = tv
pp = 3
script = notify.sh
priority = 1
filter0 = "", "", "", R, "*cam*", -100, 1
filter1 = *, *, *, M, 1080p, -100, 1
filter2 = *, *, *, <, 8G, -100, 1
filter3 = *, *, *, >, 500M, -100, 1
filter4 = *, *, *, G, "<48h", -100, 1
filter5 = *, *, *, G, ">2d", -100, 1
filter6 = *, *, *, C, "TV*", -100, 1
filter7 = *, *, *, F, "Show S01E02", -100, 1
filter8 = *, *, *, Z, x, -100, 1
filter9 = *, *, *, A, foo, -100, 0
filter10 = movies, 3, run.sh, A, "re:foo.bar", -2, 1
filter11 = *, *, *, A, show, 1, 1
[[movies]]
enable = 0
uri = https://m.example/rss?passkey=KEY-M
cat = *
priority = -2
filter0 = *, *, *, A, *, -100, 1
`

func planRSS(t *testing.T, cur State) Preview {
	t.Helper()
	parsed, err := Parse(strings.NewReader(rssIni))
	if err != nil {
		t.Fatal(err)
	}
	return Plan(context.Background(), parsed, cur)
}

func feedOf(t *testing.T, pv Preview, key string) FeedPlan {
	t.Helper()
	for _, f := range pv.Feeds {
		if f.Key == key {
			return f
		}
	}
	t.Fatalf("no feed %q in %+v", key, pv.Feeds)
	return FeedPlan{}
}

// TestSabImportRSS covers the mapping of the [rss] section (GONZBD-190): feeds
// with several addresses, the category, priority and interval, and each filter
// type onto an ordered rule or a listed gap, and applying the selection.
// Fails if an address is dropped, a filter lands in the wrong place or action,
// a gap is not listed with its reason, a script is imported, a duplicate is
// selected, or an imported feed is not stored as it was planned.
func TestSabImportRSS(t *testing.T) {
	pv := planRSS(t, State{FeedURLs: map[string]string{"https://m.example/rss?passkey=KEY-M": "Old movies"}})
	if len(pv.Feeds) != 3 {
		t.Fatalf("%d feeds, want 3 (two addresses of tv, and movies)", len(pv.Feeds))
	}
	tv, tv2, movies := feedOf(t, pv, "tv"), feedOf(t, pv, "tv#2"), feedOf(t, pv, "movies")
	if tv.Name != "tv" || tv2.Name != "tv (2)" || tv.IntervalMinutes != 30 || tv.Category != "tv" || tv.Priority == nil || *tv.Priority != 1 || !tv.Enabled {
		t.Errorf("tv = %+v", tv)
	}
	if tv.url == tv2.url || !tv.Selected || !tv2.Selected {
		t.Errorf("addresses: %q %q", tv.url, tv2.url)
	}
	if movies.Enabled || movies.Category != "" || movies.Priority != nil || movies.Selected || movies.Status != ItemDuplicate || movies.ExistingName != "Old movies" {
		t.Errorf("movies = %+v", movies)
	}

	type want struct {
		action, title, cat string
		min, max           int64
		age                int
	}
	wants := []want{
		{action: rss.ActionReject, title: "*cam*"},
		{action: rss.ActionRequire, title: "*1080p*"},
		{action: rss.ActionRequire, max: 8 << 30},
		{action: rss.ActionRequire, min: 500 << 20},
		{action: rss.ActionRequire, age: 48},
		{action: rss.ActionRequire, cat: "*TV*"},
		{action: rss.ActionAccept, title: "re:foo.bar"},
		{action: rss.ActionAccept, title: "*show*"},
	}
	if len(tv.Rules) != len(wants) {
		t.Fatalf("%d rules, want %d: %+v", len(tv.Rules), len(wants), tv.Rules)
	}
	for i, w := range wants {
		r := tv.Rules[i]
		if r.Action != w.action || r.Title != w.title || r.Category != w.cat || r.SizeMin != w.min || r.SizeMax != w.max || r.MaxAgeHours != w.age || r.Position != i {
			t.Errorf("rule %d = %+v, want %+v", i+1, r, w)
		}
	}
	paused := tv.Rules[6]
	if paused.SetCategory != "movies" || !paused.Pause || paused.SetPriority != nil {
		t.Errorf("accept rule with a category and -2 = %+v", paused)
	}
	if hi := tv.Rules[7]; hi.SetPriority == nil || *hi.SetPriority != 1 || hi.Pause {
		t.Errorf("accept rule with priority 1 = %+v", hi)
	}

	// What does not translate is listed, with the reason, per item.
	for _, k := range []string{"filter5", "filter7", "filter8", "filter9", "pp", "script"} {
		found := false
		for _, n := range tv.NotImported {
			found = found || strings.HasPrefix(n, k+":") || strings.HasPrefix(n, k+" ")
		}
		if !found {
			t.Errorf("%s is not listed as not imported: %v", k, tv.NotImported)
		}
	}
	for _, k := range []string{"filter5", "filter7", "filter8", "filter9", "pp"} {
		if it, ok := itemOf(pv, AreaFeed, "tv", k); !ok || it.Status != StatusUnsupported || it.Reason == "" {
			t.Errorf("item %s = %+v, %v", k, it, ok)
		}
	}
	if it, ok := itemOf(pv, AreaScript, "tv", "script"); !ok || it.Status != StatusUnsupported {
		t.Errorf("the feed script is not listed: %+v", it)
	}
	if it, ok := itemOf(pv, AreaFeed, "tv", "filter2"); !ok || it.Status != StatusChanged {
		t.Errorf("the size filter = %+v", it)
	}
	if it, ok := itemOf(pv, AreaFeed, "movies", "priority"); !ok || it.Status != StatusUnsupported {
		t.Errorf("feed priority -2 = %+v", it)
	}
	if it, ok := itemOf(pv, AreaFeed, "movies", "cat"); !ok || it.Status != StatusChanged {
		t.Errorf("category * = %+v", it)
	}
	if len(movies.Rules) != 1 || movies.Rules[0].Title != "*" {
		t.Errorf("movies rules = %+v", movies.Rules)
	}
	grouped := false
	for _, g := range pv.UnsupportedGroups {
		grouped = grouped || (g.Label == "RSS feed settings" && g.Count >= 5)
	}
	if !grouped {
		t.Errorf("no RSS group in %+v", pv.UnsupportedGroups)
	}

	// Apply: the duplicate stays out by default, the two tv addresses go in.
	ctx := context.Background()
	st, dir := openStore(t)
	im := newImporter(t, st, dir, nil)
	token, _, err := im.Preview(ctx, []byte(rssIni))
	if err != nil {
		t.Fatal(err)
	}
	res, err := im.Apply(ctx, token, Choices{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Feeds) != 3 || res.Feeds[0].Action != "created" || res.Feeds[2].Name != "movies" || res.Feeds[2].Action != "created" {
		t.Fatalf("applied feeds = %+v", res.Feeds)
	}
	repo := rss.NewRepo(st)
	feeds, err := repo.Feeds(ctx)
	if err != nil || len(feeds) != 3 {
		t.Fatalf("stored feeds %v %v", feeds, err)
	}
	f := feeds[0]
	if f.Name != "tv" || f.URL != "https://a.example/rss?apikey=KEY-A&t=5040" || f.IntervalMinutes != 30 || f.Category != "tv" || f.Priority == nil || *f.Priority != 1 || !f.Enabled || f.TakeBacklog || f.Seeded {
		t.Errorf("stored feed = %+v", f)
	}
	if feeds[2].Enabled {
		t.Error("a feed that was off came in switched on")
	}
	rules, _ := repo.Rules(ctx, f.ID)
	if len(rules) != 8 || rules[0].Action != rss.ActionReject || rules[2].SizeMax != 8<<30 || !rules[6].Pause {
		t.Errorf("stored rules = %+v", rules)
	}
	if _, err := rss.Compile(rules); err != nil {
		t.Errorf("stored rules do not compile: %v", err)
	}

	// Choosing nothing imports nothing.
	st2, dir2 := openStore(t)
	im2 := newImporter(t, st2, dir2, nil)
	tok2, _, _ := im2.Preview(ctx, []byte(rssIni))
	if _, err := im2.Apply(ctx, tok2, Choices{Feeds: []string{}}); err != nil {
		t.Fatal(err)
	}
	if got, _ := rss.NewRepo(st2).Feeds(ctx); len(got) != 0 {
		t.Errorf("%d feeds imported although none was chosen", len(got))
	}
	if _, err := im2.Apply(ctx, tok2, Choices{}); err == nil {
		t.Error("a used token applied twice")
	}
	tok3, _, _ := im2.Preview(ctx, []byte(rssIni))
	if _, err := im2.Apply(ctx, tok3, Choices{Feeds: []string{"nope"}}); err == nil {
		t.Error("an unknown feed was accepted")
	}
}

// TestSabImportRSSRollback: rolling an import back removes the feeds and rules
// it created and leaves a feed that was there before.
// Fails if a rollback leaves an imported feed or its rules, or removes one the
// user already had.
func TestSabImportRSSRollback(t *testing.T) {
	ctx := context.Background()
	st, dir := openStore(t)
	repo := rss.NewRepo(st)
	mine, err := repo.CreateFeed(ctx, rss.Feed{Name: "Mine", URL: "https://mine.example/rss", IntervalMinutes: 15, Enabled: true}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.AddRule(ctx, rss.Rule{FeedID: mine.ID, Action: rss.ActionAccept, Title: "*"}, nil); err != nil {
		t.Fatal(err)
	}
	im := newImporter(t, st, dir, nil)
	token, _, err := im.Preview(ctx, []byte(rssIni))
	if err != nil {
		t.Fatal(err)
	}
	res, err := im.Apply(ctx, token, Choices{})
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := repo.Feeds(ctx); len(got) != 4 {
		t.Fatalf("%d feeds after the import, want 4", len(got))
	}
	if _, err := im.Rollback(ctx, res.ImportID); err != nil {
		t.Fatal(err)
	}
	got, _ := repo.Feeds(ctx)
	if len(got) != 1 || got[0].ID != mine.ID {
		t.Fatalf("feeds after the rollback = %+v", got)
	}
	var n int
	if err := st.Read().QueryRow(`SELECT COUNT(*) FROM rss_rules`).Scan(&n); err != nil || n != 1 {
		t.Errorf("%d rules after the rollback, want the 1 of the feed that stayed (%v)", n, err)
	}
	if err := st.Read().QueryRow(`SELECT COUNT(*) FROM rss_seen`).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d remembered items after the rollback (%v)", n, err)
	}
}

// TestSabImportRSSRedacted: the addresses of feeds carry the indexer key; the
// preview, the apply report, the import record and the HTTP answers never hold
// one, while the stored feed has the real address.
// Fails if a key of a feed address leaves the server in a preview, a result or
// the import summary.
func TestSabImportRSSRedacted(t *testing.T) {
	ctx := context.Background()
	st, dir := openStore(t)
	im := newImporter(t, st, dir, nil)
	token, pv, err := im.Preview(ctx, []byte(rssIni))
	if err != nil {
		t.Fatal(err)
	}
	res, err := im.Apply(ctx, token, Choices{})
	if err != nil {
		t.Fatal(err)
	}
	var sum string
	if err := st.Read().QueryRow(`SELECT summary FROM sab_imports`).Scan(&sum); err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(pv)
	b, _ := json.Marshal(res)
	for name, text := range map[string]string{"preview": string(a), "result": string(b), "summary": sum} {
		for _, secret := range []string{"KEY-A", "KEY-B", "KEY-M", "5040", "=77"} {
			if strings.Contains(text, secret) {
				t.Errorf("the %s holds %q", name, secret)
			}
		}
	}
	if !strings.Contains(string(a), "apikey=REDACTED") || !strings.Contains(string(a), "a.example") {
		t.Errorf("the preview shows no redacted address: %s", pv.Feeds[0].URL)
	}
	feeds, _ := rss.NewRepo(st).Feeds(ctx)
	if len(feeds) == 0 || !strings.Contains(feeds[0].URL, "KEY-A") {
		t.Errorf("the stored address is not the real one: %+v", feeds)
	}
}
