package intake

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

// TestHTTPKindOfURL fails if a URL submitted as a web file, or with kind auto whose answer is not an
// NZB, does not become an http job (recorded durably, with its address kept apart from the redacted
// source), if an NZB answer or a URL without a kind stops being the NZB-URL path, or if a bad kind or
// checksum is accepted.
func TestHTTPKindOfURL(t *testing.T) {
	ctx := context.Background()
	nzbBody := nzbXML("u.bin", 500, "u1@x", "u2@x")
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	_, _ = zw.Write(nzbBody)
	_ = zw.Close()
	mux := http.NewServeMux()
	mux.HandleFunc("/getnzb/abc", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/x-nzb")
		_, _ = w.Write(nzbBody)
	})
	mux.HandleFunc("/generic/nzb-by-body", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(nzbBody)
	})
	mux.HandleFunc("/generic/gzipped", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(gz.Bytes())
	})
	mux.HandleFunc("/dl/named", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="x.nzb"`)
		_, _ = w.Write([]byte("not xml but named like an nzb"))
	})
	var fileHits atomic.Int32
	mux.HandleFunc("/files/movie.mkv", func(w http.ResponseWriter, _ *http.Request) {
		fileHits.Add(1)
		w.Header().Set("Content-Type", "video/x-matroska")
		_, _ = w.Write(bytes.Repeat([]byte{0x1a, 0x45, 0xdf, 0xa3}, 200))
	})
	mux.HandleFunc("/files/archive.zip", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(append([]byte("PK\x03\x04"), make([]byte, 100)...))
	})
	mux.HandleFunc("/error", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html>quota exceeded</html>"))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	e := newEnv(t, func(o *Options) { o.AllowPrivate = func(context.Context) bool { return true } })

	t.Run("explicit web file", func(t *testing.T) {
		url := srv.URL + "/files/movie.mkv?token=SECRETTOKEN"
		ids, err := e.svc.Submit(ctx, Submission{URL: url, Kind: SubmitHTTP, Checksum: "sha256:" + strings.Repeat("ab", 32), Category: "tv"})
		if err != nil || len(ids) != 1 {
			t.Fatalf("submit: %v %v", ids, err)
		}
		j, err := e.jobs.Get(ctx, ids[0])
		if err != nil {
			t.Fatal(err)
		}
		// Recorded durably, queued, and a web file.
		if j.Kind != job.KindHTTP || j.State != job.Queued || j.Name != "movie.mkv" || j.Category != "tv" {
			t.Fatalf("job = %+v", j)
		}
		if strings.Contains(j.Source, "SECRETTOKEN") || !strings.Contains(j.Source, "token=REDACTED") {
			t.Errorf("source %q must be the redacted address", j.Source)
		}
		src, err := e.jobs.HTTPSource(ctx, ids[0])
		if err != nil || src.URL != url || src.Checksum != "sha256:"+strings.Repeat("ab", 32) {
			t.Errorf("the downloader's source = %+v, %v", src, err)
		}
		if fileHits.Load() != 0 {
			t.Error("the address was fetched at submission: only the downloader fetches it")
		}
		// The same address again is a duplicate, as an NZB would be.
		if _, err := e.svc.Submit(ctx, Submission{URL: url, Kind: SubmitHTTP}); err == nil || !strings.Contains(err.Error(), "duplicate") {
			t.Errorf("a second submission of the address: %v, want a duplicate", err)
		}
	})

	t.Run("auto: a plain file becomes a web file", func(t *testing.T) {
		ids, err := e.svc.Submit(ctx, Submission{URL: srv.URL + "/files/archive.zip", Kind: KindAuto})
		if err != nil {
			t.Fatal(err)
		}
		j := waitState(t, e.jobs, ids[0], job.Queued)
		if j.Kind != job.KindHTTP {
			t.Fatalf("kind %s, want http", j.Kind)
		}
		if src, err := e.jobs.HTTPSource(ctx, ids[0]); err != nil || !strings.HasSuffix(src.URL, "/files/archive.zip") {
			t.Errorf("source %+v, %v", src, err)
		}
	})

	for _, c := range []struct{ name, path string }{
		{"content type", "/getnzb/abc"}, {"body", "/generic/nzb-by-body"}, {"gzipped body", "/generic/gzipped"},
	} {
		t.Run("auto: an NZB stays an NZB by "+c.name, func(t *testing.T) {
			ids, err := e.svc.Submit(ctx, Submission{URL: srv.URL + c.path, Kind: KindAuto, AllowDuplicate: true})
			if err != nil {
				t.Fatal(err)
			}
			j := waitState(t, e.jobs, ids[0], job.Queued)
			if j.Kind != job.KindNZB {
				t.Fatalf("kind %s, want nzb", j.Kind)
			}
			if raw, _ := e.jobs.NZB(ctx, ids[0]); len(raw) == 0 {
				t.Error("the NZB was not stored")
			}
		})
	}

	t.Run("auto: a name or an error page keeps the NZB path", func(t *testing.T) {
		for _, p := range []string{"/dl/named", "/error"} {
			ids, err := e.svc.Submit(ctx, Submission{URL: srv.URL + p, Kind: KindAuto})
			if err != nil {
				t.Fatal(err)
			}
			if j := waitState(t, e.jobs, ids[0], job.Failed); j.Kind != job.KindNZB {
				t.Errorf("%s became a %s job; it must fail as an NZB, as it always did", p, j.Kind)
			}
		}
	})

	t.Run("without a kind a URL is an NZB, whatever it serves", func(t *testing.T) {
		ids, err := e.svc.Submit(ctx, Submission{URL: srv.URL + "/files/movie.mkv"})
		if err != nil {
			t.Fatal(err)
		}
		if j := waitState(t, e.jobs, ids[0], job.Failed); j.Kind != job.KindNZB {
			t.Errorf("kind %s", j.Kind)
		}
	})

	t.Run("refusals", func(t *testing.T) {
		for name, sub := range map[string]Submission{
			"unknown kind":          {URL: "https://h.test/a", Kind: "ftp"},
			"web file from a file":  {Filename: "a.nzb", NZB: nzbXML("a", 1, "a@x"), Kind: SubmitHTTP},
			"web file from ftp":     {URL: "ftp://h.test/a", Kind: SubmitHTTP},
			"bad checksum":          {URL: "https://h.test/a", Kind: SubmitHTTP, Checksum: "sha256:zz"},
			"checksum of an NZB":    {URL: "https://h.test/a", Checksum: "sha256:" + strings.Repeat("0", 64)},
			"checksum of an upload": {Filename: "a.nzb", NZB: nzbXML("a", 1, "a@x"), Kind: KindAuto, Checksum: strings.Repeat("0", 64)},
		} {
			if _, err := e.svc.Submit(ctx, sub); err == nil {
				t.Errorf("%s was accepted", name)
			}
		}
		// A torrent is still refused, whatever the kind says.
		_, err := e.svc.Submit(ctx, Submission{URL: "magnet:?xt=urn:btih:abc", Kind: KindAuto})
		var in *InputError
		if !errors.As(err, &in) || in.Code != CodeKindNotSupported {
			t.Errorf("a magnet link with kind auto: %v", err)
		}
	})
}
