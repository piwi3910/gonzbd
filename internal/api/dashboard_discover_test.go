package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/indexers"
	"github.com/piwi3910/gonzo/internal/prefs"
)

type discoverAnswer struct {
	Available bool `json:"available"`
	Limit     int  `json:"limit"`
	Items     []struct {
		Kind       string `json:"kind"`
		Title      string `json:"title"`
		Size       int64  `json:"size"`
		Indexer    string `json:"indexer"`
		AgeSeconds int64  `json:"age_seconds"`
	} `json:"items"`
}

// TestPrefsDiscoverFeedCard: GONZBD-331. The card id discover-feed is accepted by /me/preferences and can be
// placed, it is not in the default layout, and the answer of /dashboard/discover says the card is not available
// while no indexer and no RSS feed exists, so the dashboard ignores it, and available once a feed or an indexer exists.
// Fails if the id is refused or part of the default layout, or available is true without an indexer or a feed
// (or stays false with one).
func TestPrefsDiscoverFeedCard(t *testing.T) {
	e, _ := newRSSEnv(t)
	e.api.indexers = indexers.New(indexers.Options{Repo: indexers.NewRepo(e.st)})

	var p prefs.Prefs
	e.json(t, "GET", "/api/v1/me/preferences", "", 200, &p)
	for _, c := range p.Dashboard.Cards {
		if c.ID == "discover-feed" {
			t.Fatalf("discover-feed is in the default layout: %+v", p.Dashboard.Cards)
		}
	}
	e.json(t, "PUT", "/api/v1/me/preferences",
		`{"dashboard":{"layouts":{"wide":[{"id":"discover-feed","width":"m","hidden":false}]},"cards":[{"id":"discover-feed","width":"s","hidden":false}]}}`, 200, &p)
	if len(p.Dashboard.Cards) != 1 || p.Dashboard.Cards[0].ID != "discover-feed" || p.Dashboard.Layouts["wide"][0].Width != "m" {
		t.Fatalf("the card was not kept: %+v", p.Dashboard)
	}

	var d discoverAnswer
	e.json(t, "GET", "/api/v1/dashboard/discover", "", 200, &d)
	if d.Available || len(d.Items) != 0 {
		t.Fatalf("no indexer and no feed: %+v", d)
	}
	e.json(t, "POST", "/api/v1/rss/feeds", `{"name":"Feed","url":"http://idx.example/rss"}`, 201, nil)
	e.json(t, "GET", "/api/v1/dashboard/discover", "", 200, &d)
	if !d.Available {
		t.Fatalf("a feed exists: %+v", d)
	}
}

// TestDiscoverFeedBounded: GONZBD-331. The answer holds at most limit items, newest first, each with kind, title,
// size, indexer and age; a title is clipped, a limit out of range is refused, a disabled feed adds nothing, and a
// torrent a feed cannot take is listed as one.
// Fails if more than limit items come back, a long title is not clipped, a torrent item is listed as an nzb, the
// item of a feed that is off is listed, or an item a rule rejected is listed.
func TestDiscoverFeedBounded(t *testing.T) {
	e, src := newRSSEnv(t)
	var b strings.Builder
	b.WriteString(`<rss version="2.0"><channel>`)
	for i := range 40 {
		title := fmt.Sprintf("Show.S01E%02d.1080p", i)
		if i == 39 {
			title = "Show.S01E39.1080p." + strings.Repeat("x", 600)
		}
		fmt.Fprintf(&b, `<item><title>%s</title><guid>g%d</guid><pubDate>Mon, 02 Jan 2026 %02d:00:00 +0000</pubDate><enclosure url="http://idx/getnzb/%d.nzb" length="%d"/></item>`,
			title, i, i%24, i, 1000+i)
	}
	b.WriteString(`<item><title>Show.S01E99.CAM</title><guid>cam</guid><enclosure url="http://idx/getnzb/cam.nzb" length="5"/></item>`)
	b.WriteString(`</channel></rss>`)
	src.body = b.String()

	var feed struct{ ID string }
	e.json(t, "POST", "/api/v1/rss/feeds", `{"name":"My indexer","url":"http://idx.example/rss"}`, 201, &feed)
	e.json(t, "POST", "/api/v1/rss/feeds/"+feed.ID+"/rules", `{"action":"reject","title":"*cam*"}`, 201, nil)
	e.json(t, "POST", "/api/v1/rss/feeds/"+feed.ID+"/rules", `{"action":"accept","title":"*1080p*"}`, 201, nil)
	// The first fetch takes the backlog as the past: what the rules accept stays unadded.
	e.json(t, "POST", "/api/v1/rss/feeds/"+feed.ID+"/fetch", "", 200, nil)

	var d discoverAnswer
	e.json(t, "GET", "/api/v1/dashboard/discover?limit=5", "", 200, &d)
	if !d.Available || d.Limit != 5 || len(d.Items) != 5 {
		t.Fatalf("limit 5: %+v", d)
	}
	for _, it := range d.Items {
		if it.Kind != "nzb" || it.Indexer != "My indexer" || it.Size < 1000 || it.Title == "" || it.AgeSeconds < 0 || strings.Contains(it.Title, "CAM") {
			t.Fatalf("item = %+v", it)
		}
	}
	e.json(t, "GET", "/api/v1/dashboard/discover?limit=25", "", 200, &d)
	if len(d.Items) != 25 {
		t.Fatalf("limit 25 of 40 matches: %d items", len(d.Items))
	}
	e.json(t, "GET", "/api/v1/dashboard/discover", "", 200, &d)
	if len(d.Items) != 10 {
		t.Fatalf("default limit: %d items", len(d.Items))
	}
	// The newest first: the item published at 23:00 leads.
	if !strings.Contains(d.Items[0].Title, "E23") {
		t.Fatalf("not newest first: %q", d.Items[0].Title)
	}
	for _, bad := range []string{"0", "26", "x", "-1"} {
		e.json(t, "GET", "/api/v1/dashboard/discover?limit="+bad, "", http.StatusBadRequest, nil)
	}

	// The clipped title.
	e.json(t, "GET", "/api/v1/dashboard/discover?limit=25", "", 200, &d)
	for _, it := range d.Items {
		if len([]rune(it.Title)) > discoverMaxTitle {
			t.Fatalf("title of %d characters", len([]rune(it.Title)))
		}
	}

	// An item a rule accepted but the feed could not take (a torrent, and the feed takes none) leads the list.
	src.body = strings.Replace(src.body, `</channel>`,
		`<item><title>Show.S02E01.1080p.torrent</title><guid>t1</guid><enclosure url="http://idx/t1.torrent" type="application/x-bittorrent" length="77"/></item></channel>`, 1)
	e.json(t, "POST", "/api/v1/rss/feeds/"+feed.ID+"/fetch", "", 200, nil)
	e.json(t, "GET", "/api/v1/dashboard/discover?limit=3", "", 200, &d)
	if len(d.Items) != 3 || d.Items[0].Kind != "torrent" || d.Items[0].Size != 77 {
		t.Fatalf("torrent item: %+v", d.Items)
	}

	// A feed that is off lists nothing.
	e.json(t, "PUT", "/api/v1/rss/feeds/"+feed.ID, `{"name":"My indexer","enabled":false}`, 200, nil)
	e.json(t, "GET", "/api/v1/dashboard/discover", "", 200, &d)
	if d.Available || len(d.Items) != 0 {
		t.Fatalf("feed off: %+v", d)
	}
}
