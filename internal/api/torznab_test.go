package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"

	"github.com/piwi3910/gonzbd/internal/indexers"
	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/job"
)

func tznabTorrent(t *testing.T, name string) []byte {
	t.Helper()
	info := metainfo.Info{Name: name, PieceLength: 16384, Length: 100, Pieces: make([]byte, 20*8)}
	ib, err := bencode.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	b, err := bencode.Marshal(metainfo.MetaInfo{InfoBytes: ib})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestTorznabAPI: a Torznab indexer is saved with its type, searched, and its torrent results are grabbed: a
// result with a magnet link becomes a torrent job from the magnet link, one with only a download address that
// serves a file and one whose download redirects to a magnet link (as Prowlarr's does) become torrent jobs too,
// a health check of a torrent is refused, the answer holds no key, magnet link or download address, and a type
// that is not newznab or torznab is a field error.
// Fails if a torrent result is added as an NZB or refused, the redirect to a magnet link is an error, a type is
// lost on save, or a secret is in any answer.
func TestTorznabAPI(t *testing.T) {
	file := tznabTorrent(t, "Show.S01E02.720p")
	magnet := "magnet:?xt=urn:btih:" + strings.Repeat("ab", 20) + "&dn=Show.S01E01.1080p&tr=http%3A%2F%2Ftracker.test%2Fa%3Fpasskey%3DPASSKEY"
	redirectMagnet := "magnet:?xt=urn:btih:" + strings.Repeat("cd", 20) + "&dn=Show.S01E03"
	var srv *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("t") == "caps" {
			_, _ = w.Write([]byte(apiCaps))
			return
		}
		if q.Get("apikey") != "SECRETKEY" {
			_, _ = w.Write([]byte(`<error code="100" description="Incorrect user credentials"/>`))
			return
		}
		item := func(guid, title, link string, seeders, peers int, extra string) string {
			return fmt.Sprintf(`<item><title>%s</title><guid>%s</guid><enclosure url="%s" length="100" type="application/x-bittorrent"/>`+
				`<torznab:attr name="category" value="5040"/><torznab:attr name="seeders" value="%d"/><torznab:attr name="peers" value="%d"/>%s</item>`,
				title, guid, strings.ReplaceAll(link, "&", "&amp;"), seeders, peers, extra)
		}
		fmt.Fprintf(w, `<rss xmlns:torznab="http://torznab.com/schemas/2015/feed"><channel>%s%s%s</channel></rss>`,
			item("m1", "Show.S01E01.1080p", srv.URL+"/dl/never?apikey=SECRETKEY", 40, 55,
				`<torznab:attr name="magneturl" value="`+strings.ReplaceAll(magnet, "&", "&amp;")+`"/>`),
			item("f1", "Show.S01E02.720p", srv.URL+"/dl/file?apikey=SECRETKEY", 7, 9, ""),
			item("r1", "Show.S01E03.720p", srv.URL+"/dl/redirect?apikey=SECRETKEY", 2, 2, ""))
	})
	mux.HandleFunc("/dl/never", func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("a result with a magnet link fetched its download address")
	})
	mux.HandleFunc("/dl/file", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(file) })
	mux.HandleFunc("/dl/redirect", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, redirectMagnet, http.StatusFound) })
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	d := healthURLEnv(t, nil, false, 0) // the global private-address switch is off: the indexer's host is trusted by being saved
	svc := intake.New(intake.Options{Jobs: d.jobs, Categories: d.cats, CompleteDir: t.TempDir(), Torrents: true})
	t.Cleanup(svc.Wait)
	d.api.intake = svc
	d.api.indexers = indexers.New(indexers.Options{Repo: indexers.NewRepo(d.st), Fetcher: svc})
	leak := func(rec *httptest.ResponseRecorder, what string) {
		t.Helper()
		for _, s := range []string{"SECRETKEY", "PASSKEY", "magnet:", "/dl/"} {
			if strings.Contains(rec.Body.String(), s) {
				t.Fatalf("%s leaks %q: %s", what, s, rec.Body)
			}
		}
	}

	var bad struct{ Field string }
	d.json(t, "POST", "/api/v1/indexers", `{"name":"x","type":"rss","url":"`+srv.URL+`/api"}`, 400, &bad)
	if bad.Field != "type" {
		t.Errorf("an unknown type: %+v", bad)
	}
	var ix struct{ ID, Type string }
	rec := d.do("POST", "/api/v1/indexers", strings.NewReader(`{"name":"Tracker","type":"torznab","url":"`+srv.URL+`/api","api_key":"SECRETKEY"}`), "application/json")
	if rec.Code != 201 {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &ix)
	if ix.Type != "torznab" {
		t.Errorf("created: %s", rec.Body)
	}
	// A save without a type keeps it.
	d.json(t, "PUT", "/api/v1/indexers/"+ix.ID, `{"name":"Tracker","url":"`+srv.URL+`/api","api_key":"********","enabled":true}`, 200, &ix)
	if ix.Type != "torznab" {
		t.Errorf("the type after a save without one: %+v", ix)
	}

	var sr struct {
		Results []struct {
			ID, Title, Protocol string
			Seeders, Peers      *int
		}
	}
	rec = d.do("GET", "/api/v1/indexers/search?q=show&sort=seeders", nil, "")
	leak(rec, "search")
	_ = json.Unmarshal(rec.Body.Bytes(), &sr)
	if rec.Code != 200 || len(sr.Results) != 3 || sr.Results[0].Title != "Show.S01E01.1080p" || sr.Results[0].Protocol != "torrent" ||
		*sr.Results[0].Seeders != 40 || *sr.Results[0].Peers != 55 || sr.Results[2].Title != "Show.S01E03.720p" {
		t.Fatalf("search: %d %s", rec.Code, rec.Body)
	}
	if rec := d.do("POST", "/api/v1/indexers/results/"+sr.Results[0].ID+"/health", nil, ""); rec.Code != 400 {
		t.Errorf("a health check of a torrent: %d %s", rec.Code, rec.Body)
	}

	for _, r := range sr.Results {
		rec = d.do("POST", "/api/v1/indexers/results/"+r.ID+"/add", strings.NewReader(`{"paused":true}`), "application/json")
		leak(rec, "add "+r.Title)
		if rec.Code != 201 {
			t.Fatalf("add %s: %d %s", r.Title, rec.Code, rec.Body)
		}
		var added struct{ ID, Name string }
		_ = json.Unmarshal(rec.Body.Bytes(), &added)
		j, err := d.jobs.Get(context.Background(), added.ID)
		if err != nil || j.Kind != job.KindTorrent || j.Name != r.Title || strings.Contains(j.Source, "PASSKEY") || strings.Contains(j.Source, "SECRETKEY") {
			t.Errorf("%s: %+v %v", r.Title, j, err)
		}
	}
	if js, _ := d.jobs.List(context.Background(), job.ListFilter{}); len(js) != 3 {
		t.Fatalf("%d jobs", len(js))
	}
	// The same release again is a duplicate (the info hash), not a second swarm.
	rec = d.do("POST", "/api/v1/indexers/results/"+sr.Results[0].ID+"/add", strings.NewReader(`{}`), "application/json")
	if rec.Code != 409 {
		t.Errorf("second add: %d %s", rec.Code, rec.Body)
	}
}
