package api

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/rss"
)

type fakeFeeds struct {
	body   string
	asked  []string
	submit []intake.Submission
}

func (f *fakeFeeds) FetchFeed(_ context.Context, r intake.FeedRequest) (intake.FeedResponse, error) {
	f.asked = append(f.asked, r.URL)
	return intake.FeedResponse{Body: []byte(f.body)}, nil
}

func (f *fakeFeeds) Submit(_ context.Context, s intake.Submission) ([]string, error) {
	f.submit = append(f.submit, s)
	return []string{"job1"}, nil
}

func (f *fakeFeeds) ResolveTorrentLink(_ context.Context, raw string, _ []string) (intake.TorrentLink, error) {
	return intake.TorrentLink{Magnet: raw}, nil
}

const feedDoc = `<rss version="2.0"><channel>
<item><title>Show.S01E01.1080p</title><guid>g1</guid><enclosure url="http://idx/getnzb/1.nzb?apikey=KEY" length="2000"/></item>
<item><title>Show.S01E01.CAM</title><guid>g2</guid><enclosure url="http://idx/getnzb/2.nzb?apikey=KEY" length="1000"/></item>
</channel></rss>`

func newRSSEnv(t *testing.T) (*env, *fakeFeeds) {
	t.Helper()
	e := newEnv(t, 0)
	src := &fakeFeeds{body: feedDoc}
	e.mux = http.NewServeMux()
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, RSS: rss.New(rss.Options{Repo: rss.NewRepo(e.st), Source: src})})
	e.api.Routes(e.mux)
	return e, src
}

// TestRSSAPI covers the /api/v1/rss routes: feeds and rules are managed, the
// address of a feed is redacted in every answer and revealed only by its own
// route, a preview runs the rules without taking anything, and the history lists
// what was taken.
// Fails if a key of a feed address appears in a response other than the reveal,
// a redacted address saved back replaces the stored one, rules are not kept in
// the order they were put in, the preview of an unsaved feed or rule set
// misreads which rule decides, or the routes answer when no service is wired.
func TestRSSAPI(t *testing.T) {
	e, src := newRSSEnv(t)
	const secretURL = "http://idx.example/rss?t=search&apikey=SECRETKEY&cat=5040" //nolint:gosec // a test address

	var feed struct {
		ID, Name, URL, Category string
		IntervalMinutes         int `json:"interval_minutes"`
		Priority                *int
		Enabled                 bool
		Rules                   int
	}
	e.json(t, "POST", "/api/v1/rss/feeds", `{"name":"Indexer","url":"http://idx.example/rss","interval_minutes":0}`, 201, &feed)
	e.json(t, "DELETE", "/api/v1/rss/feeds/"+feed.ID, "", 204, nil)
	for body, field := range map[string]string{
		`{"name":"","url":"` + secretURL + `"}`:                           "name",
		`{"name":"x","url":"ftp://idx/rss"}`:                              "url",
		`{"name":"x","url":"` + secretURL + `","interval_minutes":99999}`: "interval_minutes",
		`{"name":"x","url":"http://idx/rss?apikey=REDACTED"}`:             "url",
		`{"name":"x","url":"` + secretURL + `","priority":7}`:             "priority",
	} {
		var bad struct{ Field string }
		e.json(t, "POST", "/api/v1/rss/feeds", body, 400, &bad)
		if bad.Field != field {
			t.Errorf("%s: field %q, want %q", body, bad.Field, field)
		}
	}

	rec := e.do("POST", "/api/v1/rss/feeds", strings.NewReader(`{"name":"Indexer","url":"`+secretURL+`","interval_minutes":30,"category":"tv","priority":1}`), "application/json")
	if rec.Code != 201 || strings.Contains(rec.Body.String(), "SECRETKEY") {
		t.Fatalf("create = %d %s", rec.Code, rec.Body)
	}
	e.json(t, "GET", "/api/v1/rss/feeds", "", 200, &struct {
		Feeds *[]struct{ ID string }
	}{})
	rec = e.do("GET", "/api/v1/rss/feeds", nil, "")
	if strings.Contains(rec.Body.String(), "SECRETKEY") || !strings.Contains(rec.Body.String(), "apikey=REDACTED") {
		t.Fatalf("the list shows %s", rec.Body)
	}
	var list struct{ Feeds []struct{ ID, URL string } }
	e.json(t, "GET", "/api/v1/rss/feeds", "", 200, &list)
	id, shown := list.Feeds[0].ID, list.Feeds[0].URL

	var rev struct{ URL string }
	e.json(t, "GET", "/api/v1/rss/feeds/"+id+"/url/reveal", "", 200, &rev)
	if rev.URL != secretURL {
		t.Fatalf("reveal = %q", rev.URL)
	}

	// The form sends back what it was shown: the stored address stays.
	e.json(t, "PUT", "/api/v1/rss/feeds/"+id, `{"name":"Renamed","url":"`+shown+`","interval_minutes":45,"category":"tv","enabled":false}`, 200, &feed)
	if feed.Name != "Renamed" || feed.IntervalMinutes != 45 || feed.Enabled || strings.Contains(feed.URL, "SECRETKEY") {
		t.Fatalf("update = %+v", feed)
	}
	e.json(t, "GET", "/api/v1/rss/feeds/"+id+"/url/reveal", "", 200, &rev)
	if rev.URL != secretURL {
		t.Fatalf("a redacted address replaced the stored one: %q", rev.URL)
	}
	e.json(t, "PUT", "/api/v1/rss/feeds/"+id, `{"name":"Renamed","url":"http://idx/rss?apikey=REDACTED&x=1","interval_minutes":45}`, 400, nil)
	e.json(t, "PUT", "/api/v1/rss/feeds/"+id, `{"name":"Renamed","url":"http://other.example/rss?apikey=NEW","interval_minutes":45,"enabled":true}`, 200, &feed)
	e.json(t, "GET", "/api/v1/rss/feeds/"+id+"/url/reveal", "", 200, &rev)
	if !strings.Contains(rev.URL, "other.example") {
		t.Fatalf("a new address was not stored: %q", rev.URL)
	}
	e.json(t, "PUT", "/api/v1/rss/feeds/"+id, `{"name":"Renamed","url":"`+secretURL+`","interval_minutes":45,"enabled":true}`, 200, &feed)

	// rules
	var r1, r2 rss.Rule
	e.json(t, "POST", "/api/v1/rss/feeds/"+id+"/rules", `{"action":"accept","title":"*1080p*","set_category":"hd","set_priority":2}`, 201, &r1)
	e.json(t, "POST", "/api/v1/rss/feeds/"+id+"/rules", `{"action":"reject","title":"re:cam|ts"}`, 201, &r2)
	var bad struct{ Field string }
	e.json(t, "POST", "/api/v1/rss/feeds/"+id+"/rules", `{"action":"accept","title":"re:(["}`, 400, &bad)
	if bad.Field != "title" {
		t.Errorf("field = %q", bad.Field)
	}
	e.json(t, "POST", "/api/v1/rss/feeds/"+id+"/rules", `{"action":"maybe"}`, 400, nil)
	e.json(t, "POST", "/api/v1/rss/feeds/nope/rules", `{"action":"accept"}`, 404, nil)
	e.json(t, "PUT", "/api/v1/rss/feeds/"+id+"/rules/"+r2.ID, `{"action":"reject","title":"*cam*","size_max":5000}`, 200, &r2)
	if r2.Title != "*cam*" || r2.SizeMax != 5000 || r2.Position != 1 {
		t.Fatalf("rule update = %+v", r2)
	}
	e.json(t, "PUT", "/api/v1/rss/feeds/"+id+"/rules/order", `{"ids":["`+r2.ID+`"]}`, 400, nil)
	var rules struct{ Rules []rss.Rule }
	e.json(t, "PUT", "/api/v1/rss/feeds/"+id+"/rules/order", `{"ids":["`+r2.ID+`","`+r1.ID+`"]}`, 200, &rules)
	if len(rules.Rules) != 2 || rules.Rules[0].ID != r2.ID {
		t.Fatalf("order = %+v", rules)
	}

	// preview of the saved feed, then of an unsaved rule set
	var pv rss.PreviewResult
	e.json(t, "POST", "/api/v1/rss/preview", `{"feed_id":"`+id+`"}`, 200, &pv)
	if pv.Total != 2 || pv.Would != 1 || pv.Items[0].Decision.Outcome != "accept" || pv.Items[0].Decision.Rule != 2 || pv.Items[1].Decision.Outcome != "reject" || pv.Items[1].Decision.Rule != 1 {
		t.Fatalf("preview = %+v", pv)
	}
	if src.asked[len(src.asked)-1] != secretURL {
		t.Fatalf("the preview asked for %q, want the stored address", src.asked[len(src.asked)-1])
	}
	if strings.Contains(e.do("POST", "/api/v1/rss/preview", strings.NewReader(`{"feed_id":"`+id+`"}`), "application/json").Body.String(), "KEY") {
		t.Fatal("the preview shows the key of an item link")
	}
	e.json(t, "POST", "/api/v1/rss/preview", `{"url":"http://idx.example/other","rules":[{"action":"accept","title":"*"}]}`, 200, &pv)
	if pv.Would != 2 || src.asked[len(src.asked)-1] != "http://idx.example/other" {
		t.Fatalf("unsaved preview = %+v", pv)
	}
	e.json(t, "POST", "/api/v1/rss/preview", `{"url":"http://idx.example/other","rules":[]}`, 200, &pv)
	if pv.Would != 0 || pv.Items[0].Decision.Outcome != "ignore" {
		t.Fatalf("a feed with no rules takes nothing, got %+v", pv)
	}
	e.json(t, "POST", "/api/v1/rss/preview", `{"url":"http://idx.example/other","rules":[{"action":"accept","title":"re:(["}]}`, 400, nil)
	e.json(t, "POST", "/api/v1/rss/preview", `{"url":"not a url"}`, 400, nil)

	// fetch now takes the accepted item (the feed is seeded first)
	var sum struct {
		Seeded bool
		Taken  int
		Feed   struct {
			LastStatus string `json:"last_status"`
		}
	}
	e.json(t, "POST", "/api/v1/rss/feeds/"+id+"/fetch", "", 200, &sum)
	if !sum.Seeded || sum.Taken != 0 || sum.Feed.LastStatus != "ok" {
		t.Fatalf("first fetch = %+v", sum)
	}
	var hist struct{ Items []struct{ Title string } }
	e.json(t, "GET", "/api/v1/rss/history", "", 200, &hist)
	if len(hist.Items) != 0 {
		t.Fatalf("history = %+v", hist)
	}
	e.json(t, "GET", "/api/v1/rss/history?limit=0", "", 400, nil)
	e.json(t, "POST", "/api/v1/rss/fetch", "", 202, nil)

	e.json(t, "DELETE", "/api/v1/rss/feeds/"+id+"/rules/"+r1.ID, "", 204, nil)
	e.json(t, "DELETE", "/api/v1/rss/feeds/"+id, "", 204, nil)
	e.json(t, "GET", "/api/v1/rss/feeds/"+id, "", 404, nil)

	t.Run("without the service", func(t *testing.T) {
		bare := newEnv(t, 0)
		bare.json(t, "GET", "/api/v1/rss/feeds", "", 501, nil)
	})
}
