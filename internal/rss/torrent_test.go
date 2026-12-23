package rss

import (
	"strings"
	"testing"
	"time"

	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"

	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/job"
)

const (
	hashA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	hashC = "cccccccccccccccccccccccccccccccccccccccc"
	hashD = "dddddddddddddddddddddddddddddddddddddddd"
	hashE = "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"
)

func testTorrent(t *testing.T) []byte {
	t.Helper()
	ib, err := bencode.Marshal(metainfo.Info{Name: "Show.S01E02.1080p", PieceLength: 16384, Length: 100, Pieces: make([]byte, 20*8)})
	if err != nil {
		t.Fatal(err)
	}
	b, err := bencode.Marshal(metainfo.MetaInfo{InfoBytes: ib})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func magnet(hash, name string) string { return "magnet:?xt=urn:btih:" + hash + "&amp;dn=" + name }

// torrentFeed lists, newest first: a repack of item 1 under another guid and title, a Torznab item with a magnet
// link, a Torznab item whose enclosure is a .torrent address that does not end in .torrent, a plain feed's
// torrent:magnetURI, a feed whose link and enclosure are magnet links, an item that only has an info hash
// (Nyaa's nyaa:infoHash), a CAM release and a 10 GiB pack that the rules refuse, and an NZB.
func torrentFeed(withNZB bool) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><rss version="2.0" xmlns:torznab="http://torznab.com/schemas/2015/feed" ` +
		`xmlns:torrent="http://xmlns.ezrss.it/0.1/" xmlns:nyaa="https://nyaa.si/xmlns/nyaa"><channel><title>t</title>`)
	item := func(guid, title, body string) {
		b.WriteString(`<item><title>` + title + `</title><guid>` + guid + `</guid><pubDate>` + t0.Add(-time.Hour).Format(time.RFC1123Z) + `</pubDate>` + body + `</item>`)
	}
	if withNZB {
		item("n9", "Other.Show.S01E01.1080p", `<link>http://idx.invalid/getnzb/n9.nzb?apikey=SECRETKEY</link><enclosure url="http://idx.invalid/getnzb/n9.nzb?apikey=SECRETKEY" length="500" type="application/x-nzb"/>`)
	}
	item("dup5", "Show.S01E01.1080p.REPACK", `<link>http://idx.invalid/dl/never?apikey=SECRETKEY</link><torznab:attr name="infohash" value="`+hashA+`"/>`+
		`<torznab:attr name="magneturl" value="`+magnet(hashA, "Show")+`"/>`)
	item("m1", "Show.S01E01.1080p", `<link>http://idx.invalid/dl/never?apikey=SECRETKEY</link>`+
		`<enclosure url="http://idx.invalid/dl/never?apikey=SECRETKEY" length="1000" type="application/x-bittorrent"/>`+
		`<torznab:attr name="infohash" value="`+hashA+`"/><torznab:attr name="magneturl" value="`+magnet(hashA, "Show")+`"/><torznab:attr name="size" value="1000"/>`+
		`<torznab:attr name="seeders" value="9"/><torznab:attr name="peers" value="11"/>`)
	item("f2", "Show.S01E02.1080p", `<link>http://idx.invalid/dl/file?apikey=SECRETKEY&amp;n=2</link>`+
		`<enclosure url="http://idx.invalid/dl/file?apikey=SECRETKEY&amp;n=2" length="100" type="application/x-bittorrent"/>`)
	item("p3", "Show.S01E03.720p", `<link>http://idx.invalid/page/3</link><torrent:magnetURI>`+magnet(hashC, "Show")+`</torrent:magnetURI>`)
	item("s4", "Show.S01E04.720p", `<link>`+magnet(hashD, "Show")+`</link><enclosure url="`+magnet(hashD, "Show")+`" length="0" type="application/x-bittorrent"/>`)
	item("y8", "Anime.08", `<link>http://idx.invalid/page/8</link><nyaa:infoHash>`+strings.ToUpper(hashE)+`</nyaa:infoHash>`)
	item("c6", "Show.S01E06.CAM", `<link>`+magnet("1111111111111111111111111111111111111111", "x")+`</link>`)
	item("b7", "Show.Complete.Pack", `<link>`+magnet("2222222222222222222222222222222222222222", "x")+`</link><torznab:attr name="size" value="10737418240"/>`)
	b.WriteString(`</channel></rss>`)
	return b.String()
}

func (e *env) rulesFor(t *testing.T, feedID string) {
	t.Helper()
	for _, r := range []Rule{
		{Action: ActionReject, Title: "*CAM*"},
		{Action: ActionReject, SizeMin: 5 << 30},
		{Action: ActionAccept, Title: "*"},
	} {
		r.FeedID = feedID
		if _, err := e.repo.AddRule(t.Context(), r, nil); err != nil {
			t.Fatal(err)
		}
	}
}

func (e *env) dlHits(path string) int {
	e.idx.mu.Lock()
	defer e.idx.mu.Unlock()
	return e.idx.dl[path]
}

// TestRSSTorrentItems: a feed takes torrent and magnet items only when the user set it to take torrents, and then
// under the same rules as any item. A feed that was not set to (every feed that exists today) takes none of them,
// does not even fetch their .torrent files, and says why in its history; its NZB items are not affected. A
// torrent feed reads the items of a Torznab feed (torznab:attr magneturl, infohash, an enclosure that is a
// .torrent address) and of plain torrent feeds (torrent:magnetURI, a magnet link as the link or the enclosure, an
// info hash alone), applies the include and exclude rules, the size bound and the duplicate check by info hash
// (a repack with the same hash is no second job, a later fetch adds nothing), makes torrent jobs that keep the
// magnet link, the .torrent file and no tracker passkey in their source, and leaves an NZB item an NZB job. The
// preview says what a fetch would take.
// Fails if a torrent starts from a feed that was not set to take torrents, a rule is skipped for a torrent, the
// same info hash makes two jobs, a .torrent address is fetched when the item has a magnet link, a magnet link
// that a feed lists is lost, or the preview and the fetch disagree.
func TestRSSTorrentItems(t *testing.T) {
	e := newEnvWith(t, func(o *intake.Options) { o.Torrents = true })
	ctx := t.Context()
	e.idx.mu.Lock()
	e.idx.torrent = testTorrent(t)
	e.idx.mu.Unlock()
	e.rulesFor(t, e.feed.ID)

	// 1. A feed that was set up for NZBs and never asked for torrents.
	plain, err := e.repo.Feed(ctx, e.feed.ID)
	if err != nil || plain.Torrent {
		t.Fatalf("an existing feed does not take torrents: %+v %v", plain, err)
	}
	plain.TakeBacklog = true
	if err := e.repo.UpdateFeed(ctx, plain); err != nil {
		t.Fatal(err)
	}
	e.idx.set(torrentFeed(false))
	sum, err := e.svc.Fetch(ctx, e.feed.ID)
	if err != nil || sum.Error != "" || sum.Taken != 0 || sum.Failed != 5 || sum.Items != 8 {
		t.Fatalf("a feed that does not take torrents: %+v %v", sum, err)
	}
	if e.jobCount(t) != 0 || e.dlHits("/dl/file") != 0 || e.dlHits("/dl/never") != 0 {
		t.Fatalf("a torrent started or was fetched from a feed that does not take torrents: %d jobs, hits %v", e.jobCount(t), e.idx.dl)
	}
	seen, _ := e.repo.SeenKeys(ctx, e.feed.ID)
	failed := 0
	for _, st := range seen {
		if st == StateFailed {
			failed++
		}
	}
	if failed != 5 {
		t.Errorf("the refused items are in the history of the feed: %v", seen)
	}

	// 2. The preview says what a fetch would take, with and without torrents.
	rules, _ := e.repo.Rules(ctx, e.feed.ID)
	e.idx.set(torrentFeed(true))
	pv, err := e.svc.Preview(ctx, e.feed.URL, rules, "", false)
	if err != nil || pv.Would != 1 {
		t.Fatalf("preview without torrents: %+v %v", pv, err)
	}
	pv, err = e.svc.Preview(ctx, e.feed.URL, rules, "", true)
	if err != nil || pv.Would != 6 {
		t.Fatalf("preview with torrents: would %d of %d, %v", pv.Would, pv.Total, err)
	}
	for _, it := range pv.Items {
		if strings.Contains(it.Link, "SECRETKEY") || strings.Contains(it.Link, "dn=") {
			t.Errorf("the preview shows a key or a whole magnet link: %q", it.Link)
		}
	}

	// 3. The same feed set to take torrents.
	tf, err := e.repo.CreateFeed(ctx, Feed{Name: "tracker", URL: e.feed.URL, IntervalMinutes: 15, Category: "tv", Priority: ip(1), Enabled: true,
		TakeBacklog: true, Torrent: true}, t0)
	if err != nil {
		t.Fatal(err)
	}
	e.rulesFor(t, tf.ID)
	sum, err = e.svc.Fetch(ctx, tf.ID)
	if err != nil || sum.Error != "" || sum.Taken != 6 || sum.Failed != 0 || sum.Items != 9 {
		t.Fatalf("a torrent feed: %+v %v", sum, err)
	}
	var js []job.Job
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		js, _ = e.jobs.List(ctx, job.ListFilter{})
		queued := 0
		for _, j := range js {
			if j.State == job.Queued {
				queued++
			}
		}
		if len(js) == 6 && queued == 6 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d jobs, %d queued", len(js), queued)
		}
	}
	byName := map[string]job.Job{}
	for _, j := range js {
		byName[j.Name] = j
	}
	for _, name := range []string{"Show.S01E01.1080p", "Show.S01E02.1080p", "Show.S01E03.720p", "Show.S01E04.720p", "Anime.08"} {
		j, ok := byName[name]
		if !ok || j.Kind != job.KindTorrent || j.Category != "tv" || j.Priority != 1 {
			t.Errorf("%s: %+v", name, j)
			continue
		}
		if strings.Contains(j.Source, "SECRETKEY") || strings.Contains(j.Source, "dn=") {
			t.Errorf("%s shows more than the info hash: %q", name, j.Source)
		}
	}
	if j := byName["Other.Show.S01E01.1080p"]; j.Kind != job.KindNZB {
		t.Errorf("an NZB item of a torrent feed stays an NZB: %+v", j)
	}
	for _, name := range []string{"Show.S01E01.1080p.REPACK", "Show.S01E06.CAM", "Show.Complete.Pack"} {
		if _, ok := byName[name]; ok {
			t.Errorf("%s was taken", name)
		}
	}
	want := map[string]struct {
		input string
		hash  string
	}{"Show.S01E01.1080p": {job.TorrentMagnet, hashA}, "Show.S01E03.720p": {job.TorrentMagnet, hashC}, "Show.S01E04.720p": {job.TorrentMagnet, hashD},
		"Anime.08": {job.TorrentMagnet, hashE}}
	for name, w := range want {
		src, err := e.jobs.TorrentSource(ctx, byName[name].ID)
		if err != nil || src.Input != w.input || src.InfoHash != w.hash {
			t.Errorf("%s: %+v %v", name, src, err)
		}
	}
	if src, err := e.jobs.TorrentSource(ctx, byName["Show.S01E02.1080p"].ID); err != nil || src.Input != job.TorrentFile || len(src.Torrent) == 0 {
		t.Errorf("the .torrent file of an item: %+v %v", src, err)
	}
	if e.dlHits("/dl/file") != 1 || e.dlHits("/dl/never") != 0 {
		t.Errorf("the .torrent address is fetched when the item has no magnet link and not otherwise: %v", e.idx.dl)
	}

	// 4. Nothing is taken twice.
	sum, err = e.svc.Fetch(ctx, tf.ID)
	if err != nil || sum.Taken != 0 || sum.Failed != 0 || e.jobCount(t) != 6 {
		t.Errorf("a second fetch: %+v %v, %d jobs", sum, err, e.jobCount(t))
	}
	// The same torrent reaches another torrent feed: the job exists, so intake refuses it as a duplicate.
	tf2, _ := e.repo.CreateFeed(ctx, Feed{Name: "tracker 2", URL: e.feed.URL, IntervalMinutes: 15, Enabled: true, TakeBacklog: true, Torrent: true}, t0)
	e.rulesFor(t, tf2.ID)
	sum, err = e.svc.Fetch(ctx, tf2.ID)
	if err != nil || sum.Taken != 1 || sum.Failed != 5 || e.jobCount(t) != 7 {
		t.Errorf("a second torrent feed: %+v %v, %d jobs (only the NZB is new)", sum, err, e.jobCount(t))
	}
}
