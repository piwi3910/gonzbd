package intake

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/anacrolix/torrent/metainfo"

	"github.com/piwi3910/gonzo/internal/job"
)

const (
	hashA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	hashB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	hashC = "cccccccccccccccccccccccccccccccccccccccc"
	hashD = "dddddddddddddddddddddddddddddddddddddddd"
)

const metaEight = `<?xml version="1.0" encoding="UTF-8"?>
<metalink xmlns="urn:ietf:params:xml:ns:metalink">
 <file name="eight.iso"><size>10</size><url>https://mirror-a.example/eight.iso</url></file>
</metalink>`

func magnetOf(hash, name string) string { return "magnet:?xt=urn:btih:" + hash + "&dn=" + name }

type rejections struct {
	mu sync.Mutex
	m  map[string]string
}

func (r *rejections) add(file, reason string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.m == nil {
		r.m = map[string]string{}
	}
	r.m[file] = reason
}

func (r *rejections) get(file string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.m[file]
}

func watchEnv(t *testing.T) (*env, string, *Watcher, *rejections) {
	t.Helper()
	e := newEnv(t, func(o *Options) {
		o.Torrents = true
		o.AllowPrivate = func(context.Context) bool { return true }
	})
	if err := e.cats.Put(context.Background(), categoriesTV()); err != nil {
		t.Fatal(err)
	}
	watch := filepath.Join(t.TempDir(), "watch")
	rej := &rejections{}
	w := NewWatcher(WatchOptions{Dir: watch, Submit: e.svc, Logger: e.svc.log, OnRejected: rej.add})
	return e, watch, w, rej
}

// TestWatchFolderTakesEveryKind covers GONZBD-291.
// Fails if: a .torrent, .magnet, .metalink, .meta4, .url or .txt file dropped in the folder or in a
// category sub-folder does not become a job of the right kind and category, is not moved to
// .processed, a file that holds none of what its name says is not moved to .failed with its reason
// beside it and in the activity callback, or a file of an unknown kind is touched.
func TestWatchFolderTakesEveryKind(t *testing.T) {
	ctx := context.Background()
	e, watch, w, rej := watchEnv(t)
	web := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
		_, _ = rw.Write(append([]byte("PK\x03\x04"), make([]byte, 100)...))
	}))
	t.Cleanup(web.Close)

	tor := torrentFile(t, "Show.S01", []metainfo.FileInfo{{Length: 100, Path: []string{"a.mkv"}}})
	meta := []byte(strings.ReplaceAll(metaTwoFiles, "?token=SECRETTOKEN", ""))
	good := map[string][]byte{ // file -> content
		"One.torrent":      tor,
		"tv/Two.torrent":   torrentFile(t, "Show.S02", []metainfo.FileInfo{{Length: 100, Path: []string{"b.mkv"}}}),
		"Three.magnet":     []byte(magnetOf(hashA, "Three") + "\n"),
		"tv/Four.magnet":   []byte("\xef\xbb\xbf" + magnetOf(hashB, "Four") + "\r\n"),
		"Five.url":         []byte("[InternetShortcut]\r\nURL=" + magnetOf(hashC, "Five") + "\r\n"),
		"tv/Six.txt":       []byte("# my links\n\n" + magnetOf(hashD, "Six") + "\n" + web.URL + "/files/archive.zip\n"),
		"Seven.metalink":   meta,
		"tv/Eight.meta4":   []byte(metaEight),
		"tv/Nine.nzb":      nzbXML("n.bin", 100, "n1@x"),
		"Seven.url.ignore": []byte("unknown kind"),
	}
	for p, b := range good {
		writeFile(t, filepath.Join(watch, p), b)
	}
	bad := map[string]string{ // file -> part of the reason
		"Bad.torrent":     "not a torrent file",
		"Bad.magnet":      "does not hold a magnet link",
		"Two.magnet":      "holds one magnet link",
		"Bad.url":         "no [InternetShortcut] section",
		"NoURL.url":       "no URL line",
		"Notes.txt":       "not an address",
		"tv/Ftp2.txt":     "unsupported address scheme",
		"Bad.metalink":    "", // any reason
		"Binary.txt":      "not a text file",
		"Empty.txt":       "holds no link",
		"tv/Mixed.magnet": "holds one magnet link",
	}
	content := map[string][]byte{
		"Bad.torrent":     []byte("this is not a torrent"),
		"Bad.magnet":      []byte("just some words"),
		"Two.magnet":      []byte(magnetOf(hashA, "x") + "\n" + magnetOf(hashB, "y")),
		"Bad.url":         []byte("URL=https://example.com/a"),
		"NoURL.url":       []byte("[InternetShortcut]\nIconIndex=0\n"),
		"Notes.txt":       []byte("remember to buy milk\n"),
		"tv/Ftp2.txt":     []byte("gopher://example.com/x\n"),
		"Bad.metalink":    []byte("<html>not a metalink</html>"),
		"Binary.txt":      {0, 1, 2, 3},
		"Empty.txt":       []byte("# only a comment\n\n"),
		"tv/Mixed.magnet": []byte(magnetOf(hashA, "x") + "\nhttps://example.com/y"),
	}
	for p := range bad {
		writeFile(t, filepath.Join(watch, p), content[p])
	}
	scanTwice(t, w)

	// Jobs.
	jobs, err := e.jobs.List(ctx, job.ListFilter{})
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]job.Job{}
	for _, j := range jobs {
		byName[j.Name] = j
	}
	type want struct {
		kind job.Kind
		cat  string
	}
	for name, wt := range map[string]want{
		"Show.S01": {job.KindTorrent, ""}, "Show.S02": {job.KindTorrent, "tv"},
		"Three": {job.KindTorrent, ""}, "Four": {job.KindTorrent, "tv"},
		"Five": {job.KindTorrent, ""}, "Six": {job.KindTorrent, "tv"},
		"one.iso": {job.KindHTTP, ""}, "two.bin": {job.KindHTTP, ""},
		"eight.iso": {job.KindHTTP, "tv"}, "Nine": {job.KindNZB, "tv"},
	} {
		j, ok := byName[name]
		if !ok {
			t.Errorf("no job %q (jobs: %v)", name, jobNames(jobs))
			continue
		}
		if j.Kind != wt.kind || j.Category != wt.cat {
			t.Errorf("job %q is %s in %q, want %s in %q", name, j.Kind, j.Category, wt.kind, wt.cat)
		}
	}
	// The web link of Six.txt is a job of its own, and the server's answer (not an NZB) makes it a web file
	// (Kind auto, as in Add download).
	deadline := time.Now().Add(10 * time.Second)
	for {
		jobs, _ = e.jobs.List(ctx, job.ListFilter{})
		isWeb := false
		for _, j := range jobs {
			isWeb = isWeb || (j.Kind == job.KindHTTP && strings.Contains(j.Source, web.URL))
		}
		if isWeb || time.Now().After(deadline) {
			if !isWeb {
				t.Errorf("the web link did not become a web file job: %v", jobNames(jobs))
			}
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	// The web link of Six.txt is a job of its own, in the category of the folder.
	web1 := 0
	for _, j := range jobs {
		if strings.Contains(j.Source, web.URL) || strings.Contains(j.Name, "archive.zip") {
			web1++
			if j.Category != "tv" {
				t.Errorf("the web link is in %q, want tv", j.Category)
			}
		}
	}
	if web1 != 1 {
		t.Errorf("%d jobs from the web link, want 1 (jobs: %v)", web1, jobNames(jobs))
	}

	// Files moved.
	for p := range good {
		if p == "Seven.url.ignore" {
			if !exists(filepath.Join(watch, p)) {
				t.Errorf("a file of an unknown kind was touched")
			}
			continue
		}
		if exists(filepath.Join(watch, p)) {
			t.Errorf("%s was left in the watched folder", p)
		}
		if !exists(filepath.Join(watch, ProcessedDir, filepath.Base(p))) {
			r, _ := os.ReadFile(filepath.Join(watch, FailedDir, filepath.Base(p)+".reason.txt")) //nolint:gosec // test file
			t.Errorf("%s is not in .processed (failed: %q)", p, r)
		}
	}
	for p, part := range bad {
		base := filepath.Base(p)
		if exists(filepath.Join(watch, p)) {
			t.Errorf("%s was left in the watched folder", p)
		}
		reason, err := os.ReadFile(filepath.Join(watch, FailedDir, base+".reason.txt")) //nolint:gosec // test file
		if err != nil {
			t.Errorf("%s: no reason file in .failed: %v", p, err)
			continue
		}
		if !strings.Contains(string(reason), part) || len(strings.TrimSpace(string(reason))) == 0 {
			t.Errorf("%s: reason %q, want it to say %q", p, reason, part)
		}
		if rej.get(base) == "" {
			t.Errorf("%s: no activity entry", p)
		}
	}
}

func jobNames(jobs []job.Job) []string {
	out := make([]string, len(jobs))
	for i, j := range jobs {
		out[i] = j.Name + "/" + string(j.Kind)
	}
	return out
}

// TestWatchFolderDuplicatePerKind covers GONZBD-291: a download dropped twice is a duplicate by the
// rule of its kind, as in Add download.
// Fails if: an NZB, a torrent file, a magnet link, a Metalink or a link is taken twice, a magnet link
// is not matched to the .torrent file of the same info hash (or the other way round), or the
// duplicate is not moved to .failed naming the job it copies.
func TestWatchFolderDuplicatePerKind(t *testing.T) {
	ctx := context.Background()
	e, watch, w, rej := watchEnv(t)
	tor := torrentFile(t, "Show.S01", []metainfo.FileInfo{{Length: 100, Path: []string{"a.mkv"}}})
	ids, err := e.svc.Submit(ctx, Submission{NZB: tor, Filename: "x.torrent", Kind: KindAuto})
	if err != nil {
		t.Fatal(err)
	}
	src, err := e.jobs.TorrentSource(ctx, ids[0])
	if err != nil {
		t.Fatal(err)
	}
	meta := []byte(strings.ReplaceAll(metaTwoFiles, "?token=SECRETTOKEN", ""))
	nzb := nzbXML("d.bin", 100, "d1@x")

	first := map[string][]byte{
		"a.nzb": nzb, "b.magnet": []byte(magnetOf(hashA, "B")), "c.metalink": meta,
		"d.url": []byte("[InternetShortcut]\nURL=" + magnetOf(hashB, "D")),
	}
	for p, b := range first {
		writeFile(t, filepath.Join(watch, p), b)
	}
	scanTwice(t, w)
	count := func() int { n, _ := e.jobs.Count(ctx, job.ListFilter{}); return n }
	before := count()
	if before != 1+1+1+2+1 {
		t.Fatalf("%d jobs after the first drop, want 6", before)
	}

	again := map[string][]byte{
		"a2.nzb":      nzb,
		"b2.magnet":   []byte(magnetOf(hashA, "Renamed")),
		"b3.txt":      []byte(magnetOf(hashA, "AsList") + "\n"),
		"c2.meta4":    meta,
		"d2.url":      []byte("[InternetShortcut]\nURL=" + magnetOf(hashB, "D2")),
		"tor.torrent": tor,
		"tor.magnet":  []byte(magnetOf(src.InfoHash, "OfTheFile")),
	}
	for p, b := range again {
		writeFile(t, filepath.Join(watch, p), b)
	}
	scanTwice(t, w)
	if n := count(); n != before {
		t.Fatalf("%d jobs after the second drop, want %d: a duplicate became a job", n, before)
	}
	for p := range again {
		reason, err := os.ReadFile(filepath.Join(watch, FailedDir, p+".reason.txt")) //nolint:gosec // test file
		if err != nil {
			t.Errorf("%s is not in .failed: %v", p, err)
			continue
		}
		if !strings.Contains(string(reason), "duplicate") {
			t.Errorf("%s: reason %q does not say duplicate", p, reason)
		}
		if !strings.Contains(rej.get(p), "duplicate") {
			t.Errorf("%s: activity %q", p, rej.get(p))
		}
	}
}
