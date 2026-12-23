package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	g "github.com/anacrolix/generics"
	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/storage"
)

// A torrent path for the qBittorrent-compatible API (GONZBD-231): a Torznab indexer with two torrent
// releases (an episode and a film), the torrent files, an HTTP tracker and a seeder that holds the data.
// Sonarr and Radarr search the indexer, download the torrent file from here and hand it to gonzbd, which
// fetches the data from the seeder through the tracker's answer. The indexer is Sonarr's and Radarr's:
// it is not part of gonzbd.

// torrentDef is one torrent release the fixtures serve.
type torrentDef struct {
	Title string
	Kind  string // "tv" or "movie"
	TVDB  int
	TMDB  int
	raw   []byte // the .torrent file
	hash  string
	// Size is the size the indexer advertises. It is above the minimum size per minute of the
	// applications' quality definitions, like that of the usenet releases; the files are small.
	Size int64
}

// The titles end in -GONZT so that they are not the usenet releases of the same episode and film.
var torrentDefs = []*torrentDef{
	{Title: "Breaking.Bad.S01E01.720p.WEB-DL.DD5.1.H.264-GONZT", Kind: "tv", TVDB: 81189, Size: 1 << 30},
	{Title: "Big.Buck.Bunny.2008.1080p.BluRay.x264-GONZT", Kind: "movie", TMDB: 10378, Size: 4 << 30},
}

// seeder serves the torrents: it holds each one's data below dir/<title>/<title>.mkv and listens on port.
type seeder struct {
	cl   *torrent.Client
	port int
}

func startSeeder(dir string, video []byte, port int, announce string) (*seeder, error) {
	cfg := torrent.NewDefaultClientConfig()
	cfg.NoDHT, cfg.NoDefaultPortForwarding, cfg.DisableIPv6, cfg.DisableWebseeds, cfg.Seed = true, true, true, true, true
	cfg.ListenPort = port
	cfg.DataDir = filepath.Join(dir, "unused")
	cfg.DefaultStorage = storage.NewFileOpts(storage.NewFileClientOpts{ClientBaseDir: dir, PieceCompletion: storage.NewMapPieceCompletion(), UsePartFiles: g.Some(false), DisableMmap: true})
	cl, err := torrent.NewClient(cfg)
	if err != nil {
		return nil, err
	}
	for _, d := range torrentDefs {
		root := filepath.Join(dir, d.Title)
		if err := os.MkdirAll(root, 0o755); err != nil { //nolint:gosec // fixtures
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(root, d.Title+".mkv"), video, 0o644); err != nil { //nolint:gosec // fixtures
			return nil, err
		}
		info := metainfo.Info{PieceLength: 256 << 10}
		if err := info.BuildFromFilePath(root); err != nil {
			return nil, err
		}
		ib, err := bencode.Marshal(info)
		if err != nil {
			return nil, err
		}
		mi := metainfo.MetaInfo{InfoBytes: ib, Announce: announce}
		if d.raw, err = bencode.Marshal(mi); err != nil {
			return nil, err
		}
		d.hash = mi.HashInfoBytes().HexString()
		if _, err := cl.AddTorrent(&mi); err != nil {
			return nil, err
		}
	}
	return &seeder{cl: cl, port: port}, nil
}

func (s *seeder) close() { s.cl.Close() }

// announce is the tracker: every announce is answered with the seeder, at the address the announce
// was sent to (the fixtures' own name on the test network).
func (f *fixtures) announce(w http.ResponseWriter, r *http.Request) {
	f.hit("announce")
	host, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = r.Host
	}
	var compact []byte
	if ips, err := net.LookupIP(host); err == nil {
		for _, ip := range ips {
			if a, ok := netip.AddrFromSlice(ip); ok && a.Unmap().Is4() {
				b := a.Unmap().As4()
				compact = append(compact, b[:]...)
				compact = binary.BigEndian.AppendUint16(compact, uint16(f.seedPort)) //nolint:gosec // a port number
				break
			}
		}
	}
	b, _ := bencode.Marshal(map[string]any{"interval": 60, "min interval": 1, "complete": 1, "incomplete": 0, "peers": compact})
	_, _ = w.Write(b)
}

func (f *fixtures) torrentFile(w http.ResponseWriter, r *http.Request) {
	title := strings.TrimSuffix(r.PathValue("name"), ".torrent")
	for _, d := range torrentDefs {
		if d.Title == title {
			f.hit("torrent")
			w.Header().Set("Content-Type", "application/x-bittorrent")
			w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", d.Title+".torrent"))
			_, _ = w.Write(d.raw)
			return
		}
	}
	http.NotFound(w, r)
}

// torznab answers the Torznab functions Sonarr and Radarr use, like newznab does for usenet releases: every
// search returns every torrent release of the matching kind.
func (f *fixtures) torznab(w http.ResponseWriter, r *http.Request) {
	t := r.URL.Query().Get("t")
	f.hit("torznab:" + t)
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	var kind string
	switch t {
	case "caps":
		_, _ = io.WriteString(w, caps)
		return
	case "tvsearch":
		kind = "tv"
	case "movie":
		kind = "movie"
	case "search":
	default:
		_, _ = io.WriteString(w, `<?xml version="1.0"?><error code="202" description="No such function"/>`)
		return
	}
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<rss version="2.0" xmlns:torznab="http://torznab.com/schemas/2015/feed" xmlns:atom="http://www.w3.org/2005/Atom"><channel>`)
	b.WriteString(`<title>gonzbd fixtures (torrents)</title><description>fixtures</description>`)
	list := append([]*torrentDef(nil), torrentDefs...)
	sort.SliceStable(list, func(i, j int) bool { return list[i].Title < list[j].Title })
	n := 0
	for _, d := range list {
		if kind != "" && d.Kind != kind {
			continue
		}
		n++
		link := f.base + "/torrent/" + url.PathEscape(d.Title) + ".torrent"
		cat, catName := "2040", "Movies &gt; HD"
		if d.Kind == "tv" {
			cat, catName = "5040", "TV &gt; HD"
		}
		fmt.Fprintf(&b, `<item><title>%s</title><guid isPermaLink="true">%s</guid><link>%s</link><comments>%s</comments>`+
			`<pubDate>%s</pubDate><category>%s</category><description>%s</description><size>%d</size>`+
			`<enclosure url="%s" length="%d" type="application/x-bittorrent"/>`+
			`<torznab:attr name="category" value="%s"/><torznab:attr name="seeders" value="12"/><torznab:attr name="peers" value="14"/>`+
			`<torznab:attr name="infohash" value="%s"/><torznab:attr name="size" value="%d"/>`,
			d.Title, xmlEsc(link), xmlEsc(link), xmlEsc(link), time.Now().UTC().Format(time.RFC1123Z), catName, d.Title, d.Size,
			xmlEsc(link), d.Size, cat, d.hash, d.Size)
		if d.TVDB != 0 {
			fmt.Fprintf(&b, `<torznab:attr name="tvdbid" value="%d"/>`, d.TVDB)
		}
		if d.TMDB != 0 {
			fmt.Fprintf(&b, `<torznab:attr name="tmdbid" value="%d"/>`, d.TMDB)
		}
		b.WriteString(`</item>`)
	}
	fmt.Fprintf(&b, `<torznab:response offset="0" total="%d"/>`, n)
	b.WriteString(`</channel></rss>`)
	_, _ = io.WriteString(w, b.String())
}
