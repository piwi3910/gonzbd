// Command newsd is the fixtures service of the Arr integration suite
// (GONZBD-64, GONZBD-206): a Usenet server holding a good release and releases
// that fail in different ways (a missing article, an archive nobody has the
// password for, an unwanted file) for a series and a movie, and an HTTP server with the NZBs and a minimal
// Newznab indexer that lists them. It runs in a container next to gonzbd,
// Sonarr and Radarr. For the qBittorrent-compatible API (GONZBD-231) it also
// serves two torrent releases: a Torznab indexer, the torrent files, an HTTP
// tracker and a seeder (torrent.go).
//
// The video inside the good releases is a short generated clip (ffmpeg) so
// Sonarr and Radarr can probe it and do not mistake it for a sample.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// releaseDef is one release the fixtures serve.
type releaseDef struct {
	Title string
	Kind  string // "tv" or "movie"
	// Broken: an article of the file is gone and there is no PAR2, so the job
	// fails with download.articles_missing.
	Broken bool
	// Encrypted: the release is a password protected RAR nobody gave the
	// password for, so the job fails with unpack.password_missing.
	Encrypted bool
	// Unwanted: the NZB also lists a .exe file. With the unwanted extension
	// list set to fail (the suite does that), the job fails with
	// unpack.unwanted_extension before anything is downloaded.
	Unwanted bool
	TVDB     int
	TMDB     int
	Size     int64 // size the indexer advertises
	rel      nntptest.Release
}

var releases = []*releaseDef{
	{Title: "Breaking.Bad.S01E01.720p.WEB-DL.DD5.1.H.264-GONZ", Kind: "tv", TVDB: 81189, Size: 1 << 30},
	{Title: "Breaking.Bad.S01E02.720p.WEB-DL.DD5.1.H.264-GONZ", Kind: "tv", TVDB: 81189, Size: 1 << 30, Broken: true},
	{Title: "Breaking.Bad.S01E03.720p.WEB-DL.DD5.1.H.264-GONZ", Kind: "tv", TVDB: 81189, Size: 1 << 30, Encrypted: true},
	{Title: "Breaking.Bad.S01E04.720p.WEB-DL.DD5.1.H.264-GONZ", Kind: "tv", TVDB: 81189, Size: 1 << 30, Unwanted: true},
	{Title: "Big.Buck.Bunny.2008.1080p.BluRay.x264-GONZ", Kind: "movie", TMDB: 10378, Size: 4 << 30},
	{Title: "Sintel.2010.1080p.BluRay.x264-GONZ", Kind: "movie", TMDB: 45745, Size: 4 << 30, Broken: true},
	{Title: "The.Matrix.1999.1080p.BluRay.x264-GONZ", Kind: "movie", TMDB: 603, Size: 4 << 30, Encrypted: true},
	{Title: "Fight.Club.1999.1080p.BluRay.x264-GONZ", Kind: "movie", TMDB: 550, Size: 4 << 30, Unwanted: true},
}

func main() {
	nntpAddr := flag.String("nntp", ":1119", "NNTP listen address")
	httpAddr := flag.String("http", ":8081", "HTTP listen address")
	baseURL := flag.String("base-url", "http://fixtures:8081", "URL the other containers reach the HTTP server at")
	latency := flag.Duration("latency", 700*time.Millisecond, "delay per NNTP response, so progress is observable")
	articleSize := flag.Int("article-size", 4000, "payload bytes per article")
	encrypted := flag.String("encrypted-rar", "/fixtures/rar5-enc-data.rar", "a RAR archive protected by a password the suite never gives")
	seedPort := flag.Int("seed-port", 6881, "port of the torrent seeder (GONZBD-231); 0 serves no torrents")
	flag.Parse()

	video, err := makeVideo()
	if err != nil {
		log.Fatalf("newsd: video: %v", err)
	}
	log.Printf("newsd: video is %d bytes", len(video))

	rar, err := os.ReadFile(*encrypted) //nolint:gosec // path given by the container's command line
	if err != nil {
		log.Fatalf("newsd: encrypted archive: %v", err)
	}

	articles := map[string][]byte{}
	missing := map[string]bool{}
	for i, d := range releases {
		name := d.Title + ".mkv"
		files := []nntptest.FileSpec{{Name: name, Data: video}}
		switch {
		case d.Encrypted:
			files = []nntptest.FileSpec{{Name: d.Title + ".rar", Data: rar}}
		case d.Unwanted:
			files = append(files, nntptest.FileSpec{Name: d.Title + ".exe", Data: []byte("MZ not a program, a fixture")})
		}
		d.rel = nntptest.GenerateRelease(int64(i+1), nntptest.ReleaseSpec{
			Name:        d.Title,
			Files:       files,
			ArticleSize: *articleSize,
		})
		for id, body := range d.rel.Articles {
			articles[id] = body
		}
		if d.Broken {
			// One article of a file without PAR2 cannot be repaired: the job
			// must fail and the application must notice.
			for id := range nntptest.DropArticles(d.rel, name, 2) {
				missing[id] = true
			}
		}
	}

	ns, err := nntptest.Listen(nntptest.Options{Articles: articles, Missing: missing, Latency: *latency})
	if err != nil {
		log.Fatalf("newsd: nntp: %v", err)
	}
	defer ns.Close()
	// nntptest binds loopback only; forward the container's interface to it.
	ln, err := net.Listen("tcp", *nntpAddr)
	if err != nil {
		log.Fatalf("newsd: %v", err)
	}
	go forward(ln, ns.Addr())

	f := &fixtures{base: *baseURL, hits: map[string]int{}, seedPort: *seedPort}
	if *seedPort > 0 {
		dir, err := os.MkdirTemp("", "seed")
		if err != nil {
			log.Fatalf("newsd: seeder dir: %v", err)
		}
		defer func() { _ = os.RemoveAll(dir) }()
		sd, err := startSeeder(dir, video, *seedPort, *baseURL+"/announce")
		if err != nil {
			log.Fatalf("newsd: seeder: %v", err)
		}
		defer sd.close()
		log.Printf("newsd: seeding %d torrents on %d", len(torrentDefs), *seedPort)
	}
	srv := &http.Server{Addr: *httpAddr, Handler: f.routes(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("newsd: http: %v", err)
		}
	}()
	log.Printf("newsd: nntp %s -> %s, http %s, %d releases", *nntpAddr, ns.Addr(), *httpAddr, len(releases))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	<-ctx.Done()
	_ = srv.Shutdown(context.Background())
}

// makeVideo renders a 700 second, tiny Matroska clip. Sonarr treats episodes
// under 10 minutes and Radarr films under 90 seconds as samples.
func makeVideo() ([]byte, error) {
	dir, err := os.MkdirTemp("", "newsd")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	out := filepath.Join(dir, "clip.mkv")
	cmd := exec.Command("ffmpeg", "-hide_banner", "-loglevel", "error", //nolint:gosec // fixed arguments
		"-f", "lavfi", "-i", "color=c=black:s=160x120:r=2",
		"-f", "lavfi", "-i", "anullsrc=r=8000:cl=mono",
		"-t", "700", "-c:v", "libx264", "-preset", "ultrafast", "-crf", "45",
		"-c:a", "aac", "-b:a", "8k", out)
	if b, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("ffmpeg: %w: %s", err, b)
	}
	return os.ReadFile(out) //nolint:gosec // file made above
}

func forward(ln net.Listener, target string) {
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		go func() {
			defer func() { _ = c.Close() }()
			u, err := net.Dial("tcp", target)
			if err != nil {
				return
			}
			defer func() { _ = u.Close() }()
			done := make(chan struct{}, 2)
			go func() { _, _ = io.Copy(u, c); done <- struct{}{} }()
			go func() { _, _ = io.Copy(c, u); done <- struct{}{} }()
			<-done
		}()
	}
}

type fixtures struct {
	base     string
	seedPort int
	mu       sync.Mutex
	hits     map[string]int
}

func (f *fixtures) hit(k string) {
	f.mu.Lock()
	f.hits[k]++
	f.mu.Unlock()
}

func (f *fixtures) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "ok") })
	mux.HandleFunc("GET /_stats", func(w http.ResponseWriter, _ *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(f.hits)
	})
	mux.HandleFunc("GET /nzb/{name}", f.nzb)
	mux.HandleFunc("GET /api", f.newznab)
	mux.HandleFunc("GET /torznab/api", f.torznab)
	mux.HandleFunc("GET /torrent/{name}", f.torrentFile)
	mux.HandleFunc("GET /announce", f.announce)
	return mux
}

func (f *fixtures) nzb(w http.ResponseWriter, r *http.Request) {
	title := strings.TrimSuffix(r.PathValue("name"), ".nzb")
	for _, d := range releases {
		if d.Title == title {
			f.hit("nzb")
			w.Header().Set("Content-Type", "application/x-nzb")
			w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", d.Title+".nzb"))
			_, _ = w.Write(d.rel.NZB)
			return
		}
	}
	http.NotFound(w, r)
}

const caps = `<?xml version="1.0" encoding="UTF-8"?>
<caps>
  <server version="1.0" title="gonzbd fixtures"/>
  <limits max="100" default="100"/>
  <searching>
    <search available="yes" supportedParams="q"/>
    <tv-search available="yes" supportedParams="q,season,ep,tvdbid,rid"/>
    <movie-search available="yes" supportedParams="q,imdbid,tmdbid"/>
  </searching>
  <categories>
    <category id="2000" name="Movies">
      <subcat id="2030" name="Movies/SD"/>
      <subcat id="2040" name="Movies/HD"/>
      <subcat id="2045" name="Movies/UHD"/>
      <subcat id="2050" name="Movies/BluRay"/>
    </category>
    <category id="5000" name="TV">
      <subcat id="5030" name="TV/SD"/>
      <subcat id="5040" name="TV/HD"/>
      <subcat id="5045" name="TV/UHD"/>
    </category>
  </categories>
</caps>`

// newznab answers the Newznab functions Sonarr and Radarr use. Every search
// returns every release of the matching kind: the applications decide what
// matches, so a wrong release being grabbed is a test failure, not a fixture
// feature.
func (f *fixtures) newznab(w http.ResponseWriter, r *http.Request) {
	t := r.URL.Query().Get("t")
	f.hit("newznab:" + t)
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
	b.WriteString(`<rss version="2.0" xmlns:newznab="http://www.newznab.com/DTD/2010/feeds/attributes/" xmlns:atom="http://www.w3.org/2005/Atom"><channel>`)
	b.WriteString(`<title>gonzbd fixtures</title><description>fixtures</description>`)
	list := append([]*releaseDef(nil), releases...)
	sort.SliceStable(list, func(i, j int) bool { return list[i].Title < list[j].Title })
	n := 0
	for _, d := range list {
		if kind != "" && d.Kind != kind {
			continue
		}
		n++
		link := f.base + "/nzb/" + url.PathEscape(d.Title) + ".nzb"
		cat, catName := "2040", "Movies &gt; HD"
		if d.Kind == "tv" {
			cat, catName = "5040", "TV &gt; HD"
		}
		fmt.Fprintf(&b, `<item><title>%s</title><guid isPermaLink="true">%s</guid><link>%s</link><comments>%s</comments>`+
			`<pubDate>%s</pubDate><category>%s</category><description>%s</description>`+
			`<enclosure url="%s" length="%d" type="application/x-nzb"/>`+
			`<newznab:attr name="category" value="%s"/><newznab:attr name="size" value="%d"/>`,
			d.Title, xmlEsc(link), xmlEsc(link), xmlEsc(link), time.Now().UTC().Format(time.RFC1123Z), catName, d.Title, xmlEsc(link), d.Size, cat, d.Size)
		if d.TVDB != 0 {
			fmt.Fprintf(&b, `<newznab:attr name="tvdbid" value="%d"/>`, d.TVDB)
		}
		if d.TMDB != 0 {
			fmt.Fprintf(&b, `<newznab:attr name="tmdbid" value="%d"/>`, d.TMDB)
		}
		b.WriteString(`</item>`)
	}
	fmt.Fprintf(&b, `<newznab:response offset="0" total="%d"/>`, n)
	b.WriteString(`</channel></rss>`)
	_, _ = io.WriteString(w, b.String())
}

func xmlEsc(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}
