package intake

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anacrolix/torrent/metainfo"

	"github.com/piwi3910/gonzo/internal/job"
)

// matchBy returns how the first match of a check was made, "" when there is none.
func matchBy(p Preview) string {
	if len(p.Matches) == 0 {
		return ""
	}
	return p.Matches[0].By
}

// TestDuplicateByInfoHash covers GONZBD-284: a torrent is recognised as a copy by its info hash,
// whether it comes as a file or as a magnet link, the refusal and the duplicate check both name the
// kind of match, and another torrent is not a copy of it.
// Fails if the same torrent can be added twice, if a magnet link of an added torrent file is not found
// (or the other way round), if the answer says "hash" (the NZB wording) or nothing instead of
// "info_hash", or if an unrelated torrent matches.
func TestDuplicateByInfoHash(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, func(o *Options) { o.Torrents = true })
	raw := torrentFile(t, "Show.S01", []metainfo.FileInfo{{Length: 100, Path: []string{"a.mkv"}}})
	ids, err := e.svc.Submit(ctx, Submission{NZB: raw, Filename: "Show.torrent", Kind: KindAuto})
	if err != nil || len(ids) != 1 {
		t.Fatalf("first: %v %v", ids, err)
	}
	src, err := e.jobs.TorrentSource(ctx, ids[0])
	if err != nil || src.InfoHash == "" {
		t.Fatalf("source: %+v %v", src, err)
	}
	magnet := "magnet:?xt=urn:btih:" + src.InfoHash + "&dn=Other.Name"

	t.Run("the refusal names the kind", func(t *testing.T) {
		for name, sub := range map[string]Submission{
			"the file again":   {NZB: raw, Filename: "Renamed.torrent", Kind: KindAuto},
			"as a magnet link": {URL: magnet, Kind: KindAuto},
		} {
			_, err := e.svc.Submit(ctx, sub)
			var dup *ErrDuplicate
			if !errors.As(err, &dup) || dup.By != job.DupByInfoHash || dup.ExistingID != ids[0] {
				t.Fatalf("%s: %v, want a duplicate by info hash of %s", name, err, ids[0])
			}
			if dup.Title() != "duplicate torrent" || !strings.Contains(dup.Error(), "by info hash") || strings.Contains(dup.Error(), "NZB") {
				t.Errorf("%s: title %q, message %q", name, dup.Title(), dup.Error())
			}
		}
	})

	t.Run("two copies in one request", func(t *testing.T) {
		_, err := e.svc.SubmitBatch(ctx, []Submission{
			{URL: "magnet:?xt=urn:btih:" + strings.Repeat("ab", 20), Kind: KindAuto},
			{URL: "magnet:?xt=urn:btih:" + strings.Repeat("AB", 20), Kind: KindAuto},
		})
		var dup *ErrDuplicate
		if !errors.As(err, &dup) || dup.By != job.DupByInfoHash {
			t.Fatalf("%v, want a duplicate by info hash", err)
		}
	})

	t.Run("the check says info_hash before anything is added", func(t *testing.T) {
		cands, err := e.jobs.DuplicateCandidates(ctx)
		if err != nil {
			t.Fatal(err)
		}
		file, err := e.svc.Inspect(ctx, Submission{NZB: raw, Filename: "Show.torrent"}, cands)
		if err != nil || matchBy(file) != job.DupByInfoHash || file.Matches[0].Job.ID != ids[0] {
			t.Fatalf("file: %+v %v", file, err)
		}
		link, err := e.svc.Inspect(ctx, Submission{URL: magnet}, cands)
		if err != nil || matchBy(link) != job.DupByInfoHash || link.Matches[0].Job.ID != ids[0] {
			t.Fatalf("magnet link: %+v %v", link, err)
		}
		other, err := e.svc.Inspect(ctx, Submission{URL: "magnet:?xt=urn:btih:" + strings.Repeat("cd", 20) + "&dn=Something.Else"}, cands)
		if err != nil || len(other.Matches) != 0 {
			t.Fatalf("another torrent: %+v %v", other, err)
		}
		if link.Key == "" || link.Hash != "" {
			t.Errorf("a torrent has a key for the check but no NZB hash: %+v", link)
		}
		if _, err := e.svc.Inspect(ctx, Submission{NZB: []byte("d4:infoe-not-a-torrent"), Filename: "x.torrent"}, cands); err == nil {
			t.Error("a file that is not a torrent was accepted")
		}
	})
}

// TestDuplicateByURL covers GONZBD-284: a web link is a copy of another when its normalised address is
// the same (scheme and host in lower case, default port and fragment left out), the refusal and the
// check name the kind of match "url", and a different file on the same server is not a copy.
// Fails if a link that differs only in the case of its host, its default port or its fragment is added
// again, if the answer names "hash" or "name" instead of "url", or if another path matches.
func TestDuplicateByURL(t *testing.T) {
	ctx := context.Background()
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("x")) })
	srv := httptest.NewServer(mux)
	defer srv.Close()
	e := newEnv(t, func(o *Options) { o.AllowPrivate = func(context.Context) bool { return true } })

	addr := srv.URL + "/files/movie.mkv"
	ids, err := e.svc.Submit(ctx, Submission{URL: addr, Kind: SubmitHTTP})
	if err != nil || len(ids) != 1 {
		t.Fatalf("first: %v %v", ids, err)
	}

	t.Run("the refusal names the kind", func(t *testing.T) {
		for name, u := range map[string]string{
			"the same address":   addr,
			"upper-case scheme":  strings.Replace(addr, "http://", "HTTP://", 1),
			"with a fragment":    addr + "#top",
			"with spaces around": "  " + addr + " ",
		} {
			_, err := e.svc.Submit(ctx, Submission{URL: u, Kind: SubmitHTTP})
			var dup *ErrDuplicate
			if !errors.As(err, &dup) || dup.By != job.DupByURL || dup.ExistingID != ids[0] {
				t.Fatalf("%s: %v, want a duplicate by address of %s", name, err, ids[0])
			}
			if dup.Title() != "duplicate address" || !strings.Contains(dup.Error(), "by address") {
				t.Errorf("%s: title %q, message %q", name, dup.Title(), dup.Error())
			}
		}
		if _, err := e.svc.Submit(ctx, Submission{URL: srv.URL + "/files/other.mkv", Kind: SubmitHTTP}); err != nil {
			t.Errorf("another file of the same server: %v", err)
		}
	})

	t.Run("the check says url before anything is added", func(t *testing.T) {
		cands, err := e.jobs.DuplicateCandidates(ctx)
		if err != nil {
			t.Fatal(err)
		}
		p, err := e.svc.Inspect(ctx, Submission{URL: addr + "#frag"}, cands)
		if err != nil || matchBy(p) != job.DupByURL || p.Matches[0].Job.ID != ids[0] {
			t.Fatalf("same address: %+v %v", p, err)
		}
		other, err := e.svc.Inspect(ctx, Submission{URL: srv.URL + "/files/third.mkv"}, cands)
		if err != nil || len(other.Matches) != 0 {
			t.Fatalf("another file: %+v %v", other, err)
		}
	})
}

func TestNormalizeURL(t *testing.T) {
	cases := map[string]string{
		"https://Files.Example.test:443/a/b.mkv#x": "https://files.example.test/a/b.mkv",
		"HTTP://host:80":                "http://host/",
		"http://host:8080/a?k=V&b=1":    "http://host:8080/a?k=V&b=1",
		"https://[::1]:443/x":           "https://[::1]/x",
		"https://host/A/B":              "https://host/A/B",
		" sftp://Nas.test/share/a.rar ": "sftp://nas.test/share/a.rar",
		"not a url":                     "not a url",
		"magnet:?xt=urn:btih:abc":       "magnet:?xt=urn:btih:abc",
	}
	for in, want := range cases {
		if got := job.NormalizeURL(in); got != want {
			t.Errorf("NormalizeURL(%q) = %q, want %q", in, got, want)
		}
	}
	if job.HTTPHash("https://H.test:443/a#x") != job.HTTPHash("https://h.test/a") {
		t.Error("two spellings of one address have two hashes")
	}
	if job.HTTPHash("https://h.test/a?x=1") == job.HTTPHash("https://h.test/a?x=2") {
		t.Error("the query names the file: two queries are two downloads")
	}
}

func TestDupReasonFor(t *testing.T) {
	cases := map[string]string{
		"":                                  job.DupByHash,
		"abcdef":                            job.DupByHash,
		job.TorrentHash("0123"):             job.DupByInfoHash,
		job.HTTPHash("https://h.test/a"):    job.DupByURL,
		job.RemoteHash("rs_1", "a/b"):       job.DupByURL,
		"debrid:" + strings.Repeat("a", 40): job.DupByInfoHash,
		"debrid:" + strings.Repeat("a", 64): job.DupByHash,
	}
	for in, want := range cases {
		if got := job.DupReasonFor(in); got != want {
			t.Errorf("DupReasonFor(%q) = %q, want %q", in, got, want)
		}
	}
}
