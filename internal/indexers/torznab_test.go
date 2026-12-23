package indexers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/intake"
)

const (
	hashA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	hashB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

type tzItem struct {
	guid, title    string
	size           int64
	seeders, peers int // -1 leaves the attribute out
	hash, magnet   string
	torrentLink    string // the enclosure; "" gives the enclosure the magnet
	age            time.Duration
	cat            int
}

// torzDoc renders a Torznab answer (https://torznab.github.io/spec-1.3-draft/torznab/Specification-v1.3.html):
// the torznab:attr names of its predefined attributes table, and an enclosure that is a .torrent address.
func torzDoc(items ...tzItem) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><rss version="2.0" xmlns:torznab="http://torznab.com/schemas/2015/feed"><channel><title>tz</title>` +
		fmt.Sprintf(`<torznab:response offset="0" total="%d"/>`, len(items)))
	for _, it := range items {
		enc := it.torrentLink
		if enc == "" {
			enc = it.magnet
		}
		fmt.Fprintf(&b, `<item><title>%s</title><guid>%s</guid><link>%s</link><pubDate>%s</pubDate><size>%d</size>`+
			`<enclosure url="%s" length="%d" type="application/x-bittorrent"/><torznab:attr name="category" value="%d"/>`,
			it.title, it.guid, strings.ReplaceAll(enc, "&", "&amp;"), t0.Add(-it.age).Format(time.RFC1123Z), it.size,
			strings.ReplaceAll(enc, "&", "&amp;"), it.size, it.cat)
		if it.seeders >= 0 {
			fmt.Fprintf(&b, `<torznab:attr name="seeders" value="%d"/>`, it.seeders)
		}
		if it.peers >= 0 {
			fmt.Fprintf(&b, `<torznab:attr name="peers" value="%d"/>`, it.peers)
		}
		if it.hash != "" {
			fmt.Fprintf(&b, `<torznab:attr name="infohash" value="%s"/>`, it.hash)
		}
		if it.magnet != "" && it.torrentLink != "" {
			fmt.Fprintf(&b, `<torznab:attr name="magneturl" value="%s"/>`, strings.ReplaceAll(it.magnet, "&", "&amp;"))
		}
		b.WriteString(`<torznab:attr name="downloadvolumefactor" value="1"/></item>`)
	}
	b.WriteString(`</channel></rss>`)
	return b.String()
}

func magnetOf(hash, name string) string {
	return "magnet:?xt=urn:btih:" + hash + "&dn=" + name + "&tr=http%3A%2F%2Ftracker.test%2Fannounce%3Fpasskey%3DPASSKEY"
}

// splitFetcher sends the calls of Prowlarr's own API to one fake and every other call to the indexer fakes.
type splitFetcher struct {
	mu       sync.Mutex
	prowlarr *fakeProwlarr
	rest     Fetcher
}

func (s *splitFetcher) FetchFeed(ctx context.Context, r intake.FeedRequest) (intake.FeedResponse, error) {
	u, _ := url.Parse(r.URL)
	s.mu.Lock()
	p, rest := s.prowlarr, s.rest
	s.mu.Unlock()
	if strings.HasPrefix(u.Path, "/api/v1/") {
		return p.FetchFeed(ctx, r)
	}
	return rest.FetchFeed(ctx, r)
}

func (r *rig) torznab(t *testing.T, name, host string, items ...tzItem) *fakeIndexer {
	t.Helper()
	f := &fakeIndexer{caps: capsDoc, results: map[string]string{"search": torzDoc(items...), "tvsearch": torzDoc(items...)}}
	r.add(t, name, host, f, func(ix *Indexer) { ix.Type = TypeTorznab })
	return f
}

// TestTorznabSearch: a Torznab indexer is added next to a Newznab one and searched with it. A search over both
// returns one list in which every result says its protocol, a torrent shows its seeders and peers (as the
// torznab:attr seeders and peers of the Torznab specification say), a torrent that two indexers list under one
// infohash is one result with both indexers and the larger swarm, sorting by seeders puts the largest swarm first
// and a result without a swarm last, and a result's magnet link, .torrent address and key never leave the
// process: the id of the result gives them back. A Prowlarr torrent indexer is synced as a Torznab indexer that
// points at Prowlarr's own Torznab address {prowlarr}/{id}/api, and a Prowlarr in the search mode returns its
// torrent releases with the swarm too.
// Fails if a torrent result is taken for a usenet one, the swarm is lost, a duplicate infohash is listed twice,
// the order is not the seeders, a magnet link or key is in the answer, or Prowlarr's torrent indexers are skipped.
func TestTorznabSearch(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	nz := &fakeIndexer{caps: capsDoc, results: map[string]string{"search": rssDoc(item{"n1", "Show.S01E01.1080p.NZB-GRP", 2_000_000_000, 7, time.Hour, 5040})}}
	r.add(t, "Usenet", "nz.test", nz, nil)
	big := tzItem{guid: "t1", title: "Show.S01E01.1080p.WEB-BIG", size: 3_000_000_000, seeders: 50, peers: 80, hash: hashA,
		magnet: magnetOf(hashA, "Big"), age: 2 * time.Hour, cat: 5040}
	small := tzItem{guid: "t2", title: "Show.S01E01.720p.WEB-SMALL", size: 1_000_000_000, seeders: 5, peers: 6, hash: hashB,
		torrentLink: "http://tz.test/dl/small.torrent?apikey=SECRETKEY&file=small", age: 3 * time.Hour, cat: 5040}
	noSwarm := tzItem{guid: "t3", title: "Show.S01E01.480p.WEB-NONE", size: 400_000_000, seeders: -1, peers: -1, magnet: magnetOf("cccccccccccccccccccccccccccccccccccccccc", "None"),
		hash: "cccccccccccccccccccccccccccccccccccccccc", age: 4 * time.Hour, cat: 5030}
	tz := r.torznab(t, "Tracker", "tz.test", big, small, noSwarm)
	// A second Torznab indexer lists the big release again under another guid and title, with a smaller swarm.
	dup := big
	dup.guid, dup.title, dup.seeders, dup.peers = "other-guid", "Show S01E01 1080p WEB BIG [other]", 40, 90
	r.torznab(t, "Tracker 2", "tz2.test", dup)

	q := Query{Q: "show", Sort: SortSeeders}
	if ve := q.Validate(); ve != nil {
		t.Fatal(ve)
	}
	out, err := r.svc.Search(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Indexers) != 3 {
		t.Fatalf("indexers: %+v", out.Indexers)
	}
	for _, st := range out.Indexers {
		if st.Status != StatusOK {
			t.Errorf("indexer %s: %+v", st.Name, st)
		}
	}
	if got := titles(out.Results); len(got) != 4 || got[0] != big.title || got[1] != small.title || got[2] != noSwarm.title || got[3] != "Show.S01E01.1080p.NZB-GRP" {
		t.Fatalf("one list, the largest swarm first, no swarm last, the duplicate infohash once: %v", got)
	}
	first := out.Results[0]
	if first.Protocol != ProtocolTorrent || first.Seeders == nil || *first.Seeders != 50 || first.Peers == nil || *first.Peers != 90 || len(first.Indexers) != 2 {
		t.Errorf("the shared release has the larger swarm and both indexers: %+v", first)
	}
	if out.Results[1].Seeders == nil || *out.Results[1].Seeders != 5 || *out.Results[1].Peers != 6 {
		t.Errorf("seeders and peers: %+v", out.Results[1])
	}
	if out.Results[2].Protocol != ProtocolTorrent || out.Results[2].Seeders != nil || out.Results[2].Peers != nil {
		t.Errorf("a torrent without a swarm figure shows none: %+v", out.Results[2])
	}
	if nzb := out.Results[3]; nzb.Protocol != ProtocolUsenet || nzb.Seeders != nil || nzb.Grabs != 7 {
		t.Errorf("the usenet result: %+v", nzb)
	}
	body, _ := json.Marshal(out)
	for _, leak := range []string{"SECRETKEY", "magnet:", "PASSKEY", ".torrent", hashB + "&"} {
		if strings.Contains(string(body), leak) {
			t.Errorf("%q is in the answer: %s", leak, body)
		}
	}
	// The id gives the grab what it needs.
	ref, ok := r.svc.Ref(first.ID)
	if !ok || ref.Protocol != ProtocolTorrent || ref.Magnet != big.magnet || ref.InfoHash != hashA || ref.Indexer != "Tracker" {
		t.Errorf("the magnet link of the big release: %+v %v", ref, ok)
	}
	ref, _ = r.svc.Ref(out.Results[1].ID)
	if ref.Protocol != ProtocolTorrent || ref.Magnet != "" || !strings.HasPrefix(ref.Link, "http://tz.test/dl/small.torrent?apikey=SECRETKEY") ||
		len(ref.TrustHosts) != 1 || ref.TrustHosts[0] != "tz.test:80" {
		t.Errorf("the .torrent address of the small release: %+v", ref)
	}
	if ref, _ = r.svc.Ref(out.Results[3].ID); ref.Protocol != ProtocolUsenet || ref.Magnet != "" {
		t.Errorf("the usenet ref: %+v", ref)
	}
	// The Torznab request is a Newznab-style one with the key as a parameter.
	if s := tz.lastSearch(); s.Get("t") != "search" || s.Get("q") != "show" || s.Get("apikey") != "SECRETKEY" {
		t.Errorf("the torznab request: %v", s)
	}
	// A size filter applies to torrents too.
	q = Query{Q: "show", MinSize: 2_500_000_000}
	_ = q.Validate()
	if out, _ = r.svc.Search(ctx, q); len(out.Results) != 1 || out.Results[0].Title != big.title {
		t.Errorf("min size: %v", titles(out.Results))
	}

	// A type that is neither Newznab nor Torznab is refused; the type of a stored indexer survives a read.
	if ve := (Indexer{Name: "x", URL: "http://x.test/api", Type: "rss"}).Validate(); ve == nil || ve.Field != "type" {
		t.Errorf("an unknown type: %v", ve)
	}
	list, _ := r.svc.Repo().List(ctx)
	types := map[string]string{}
	for _, ix := range list {
		types[ix.Name] = ix.Type
	}
	if types["Usenet"] != TypeNewznab || types["Tracker"] != TypeTorznab {
		t.Errorf("types: %v", types)
	}
}

// TestTorznabThroughProwlarr: Prowlarr's per-indexer Torznab address, a sync that brings torrent indexers in as
// Torznab indexers (and switches one off that turns into another protocol), and a Prowlarr in the search mode.
// Fails if a torrent indexer of Prowlarr is skipped or comes in as a Newznab one, the address is not
// {prowlarr}/{id}/api, a synced indexer is not searched with Prowlarr's key, or a release of Prowlarr's own search
// loses its protocol, seeders, leechers (peers are seeders plus leechers) or magnet link.
func TestTorznabThroughProwlarr(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	pz := &fakeIndexer{caps: capsDoc, results: map[string]string{"search": torzDoc(tzItem{guid: "p1", title: "Prowlarr.Torrent.S01E01", size: 900_000_000,
		seeders: 12, peers: 15, hash: hashA, torrentLink: "http://prowlarr:9696/7/download?apikey=PROWLARRKEY&link=abc&file=x", age: time.Hour, cat: 5040})}}
	r.fs.m["prowlarr:9696"] = pz
	fp := &fakeProwlarr{}
	fp.setList(pIndexer(3, "Usenet One", "usenet", false), pIndexer(7, "Torrent Seven", "torrent", true), pIndexer(8, "Off Torrent", "torrent", false), pIndexer(9, "Other", "unknown", true))
	cfg := cfgOf(ModeSync)
	s := New(Options{Repo: r.svc.Repo(), Fetcher: &splitFetcher{prowlarr: fp, rest: r.fs}, Now: func() time.Time { return t0 },
		Prowlarrs: func(context.Context) ([]ProwlarrConfig, error) { return []ProwlarrConfig{cfg}, nil }})
	res, err := s.SyncProwlarr(ctx, cfg)
	if err != nil || res.Added != 3 {
		t.Fatalf("sync: %+v %v", res, err)
	}
	m := byRemote(t, s)
	if m[7].Type != TypeTorznab || m[7].URL != prowlarrURL+"/7/api" || m[7].APIKey != "PROWLARRKEY" || !m[7].Enabled {
		t.Errorf("the torrent indexer: %+v", m[7])
	}
	if m[3].Type != TypeNewznab || m[8].Type != TypeTorznab || m[8].Enabled || m[8].DisabledReason != ReasonOff {
		t.Errorf("the others: %+v %+v", m[3], m[8])
	}
	if _, ok := m[9]; ok {
		t.Error("an indexer of an unknown protocol was added")
	}
	// The usenet one is off here, so only the torrent indexer answers.
	q := Query{Q: "prowlarr"}
	_ = q.Validate()
	out, err := s.Search(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	var got Result
	for _, x := range out.Results {
		got = x
	}
	if len(out.Results) != 1 || got.Protocol != ProtocolTorrent || *got.Seeders != 12 || *got.Peers != 15 {
		t.Fatalf("a search through the Torznab address of Prowlarr: %+v", out)
	}
	if ref, _ := s.Ref(got.ID); ref.Indexer != "Torrent Seven" || len(ref.TrustHosts) != 1 || ref.TrustHosts[0] != "prowlarr:9696" {
		t.Errorf("ref: %+v", ref)
	}
	if k := pz.lastSearch().Get("apikey"); k != "PROWLARRKEY" {
		t.Errorf("Prowlarr's key: %q", k)
	}
	// The same indexer turns into another protocol: it is switched off, not deleted.
	fp.setList(pIndexer(7, "Torrent Seven", "unknown", true))
	if res, err = s.SyncProwlarr(ctx, cfg); err != nil || m[7].ID != byRemote(t, s)[7].ID || byRemote(t, s)[7].Enabled {
		t.Errorf("an indexer of another protocol: %+v %v", byRemote(t, s)[7], err)
	}

	// Prowlarr's own search: torrent releases come with their swarm and are not skipped.
	fp2 := &fakeProwlarr{search: []byte(`[` +
		`{"guid":"g1","indexerId":4,"indexer":"Tracker","title":"A.Torrent.S01","size":5000,"protocol":"torrent","seeders":30,"leechers":12,"infoHash":"` + hashA + `",` +
		`"magnetUrl":"` + magnetOf(hashA, "A") + `","downloadUrl":"http://prowlarr:9696/4/download?apikey=PROWLARRKEY&link=x&file=a","categories":[{"id":5000,"name":"TV","subCategories":[]}]},` +
		`{"guid":"g2","indexerId":4,"indexer":"Tracker","title":"B.Torrent.S01","size":6000,"protocol":"torrent","seeders":3,"leechers":0,` +
		`"downloadUrl":"http://prowlarr:9696/4/download?apikey=PROWLARRKEY&link=y&file=b"},` +
		`{"guid":"g3","indexerId":2,"indexer":"Other","title":"C.Usenet.S01","size":7000,"protocol":"usenet","grabs":4,"downloadUrl":"http://prowlarr:9696/2/download?apikey=PROWLARRKEY&link=z"}]`)}
	ps := New(Options{Repo: r.svc.Repo(), Fetcher: fp2, Now: func() time.Time { return t0 },
		Prowlarrs: func(context.Context) ([]ProwlarrConfig, error) { return []ProwlarrConfig{cfgOf(ModeSearch)}, nil }})
	q = Query{Q: "s01", Sort: SortSeeders}
	_ = q.Validate()
	out, err = ps.Search(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	if got := titles(out.Results); len(got) != 3 || got[0] != "A.Torrent.S01" || got[1] != "B.Torrent.S01" || got[2] != "C.Usenet.S01" {
		t.Fatalf("results: %v", got)
	}
	a := out.Results[0]
	if a.Protocol != ProtocolTorrent || *a.Seeders != 30 || *a.Peers != 42 || out.Results[1].Protocol != ProtocolTorrent || *out.Results[1].Peers != 3 || out.Results[2].Protocol != ProtocolUsenet {
		t.Errorf("protocol and swarm: %+v", out.Results)
	}
	ref, _ := ps.Ref(a.ID)
	if ref.Magnet != magnetOf(hashA, "A") || ref.InfoHash != hashA || !strings.HasPrefix(ref.Link, "http://prowlarr:9696/4/download") || ref.Protocol != ProtocolTorrent {
		t.Errorf("a torrent of Prowlarr's own search: %+v", ref)
	}
	body, _ := json.Marshal(out)
	if strings.Contains(string(body), "PROWLARRKEY") || strings.Contains(string(body), "magnet:") {
		t.Errorf("a key or a magnet link is in the answer: %s", body)
	}
}
