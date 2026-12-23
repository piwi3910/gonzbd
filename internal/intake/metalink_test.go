package intake

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

var metaTwoFiles = `<?xml version="1.0" encoding="UTF-8"?>
<metalink xmlns="urn:ietf:params:xml:ns:metalink">
 <file name="one.iso"><size>10</size><hash type="sha-256">` + strings.Repeat("a", 64) + `</hash>
  <url priority="2">https://mirror-b.example/one.iso?token=SECRETTOKEN</url>
  <url priority="1">https://mirror-a.example/one.iso</url>
  <url priority="1">ftp://old.example/one.iso</url>
  <metaurl mediatype="torrent" priority="3">https://t.example/one.torrent</metaurl>
 </file>
 <file name="sub/dir/two.bin"><size>5</size><url>https://mirror-a.example/two.bin</url></file>
</metalink>`

// TestMetalinkIntake fails if a Metalink upload or link does not become one web file job per file with
// its mirrors, priorities and hashes kept apart from the redacted source, if the SABnzbd-style routes
// (no kind) accept it, if a Metalink that cannot be downloaded faithfully is accepted, or if a file
// name that leaves its folder gets through.
func TestMetalinkIntake(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, func(o *Options) { o.AllowPrivate = func(context.Context) bool { return true } })

	t.Run("detected", func(t *testing.T) {
		for _, c := range []struct {
			sub  Submission
			want job.Kind
		}{
			{Submission{NZB: []byte("x"), Filename: "files.meta4"}, job.KindHTTP},
			{Submission{NZB: []byte("x"), Filename: "files.METALINK"}, job.KindHTTP},
			{Submission{NZB: []byte(metaTwoFiles), Filename: "renamed.xml"}, job.KindHTTP},
			{Submission{URL: "https://x.example/get/files.meta4?k=1"}, job.KindHTTP},
			{Submission{URL: "https://x.example/get/files.nzb"}, job.KindNZB},
			{Submission{NZB: []byte("<nzb/>"), Filename: "a.nzb"}, job.KindNZB},
		} {
			if got := DetectKind(c.sub); got != c.want {
				t.Errorf("DetectKind(%q %q) = %v, want %v", c.sub.Filename, c.sub.URL, got, c.want)
			}
		}
	})

	t.Run("upload makes a job per file", func(t *testing.T) {
		ids, err := e.svc.Submit(ctx, Submission{NZB: []byte(metaTwoFiles), Filename: "files.meta4", Kind: KindAuto, Category: "tv"})
		if err != nil || len(ids) != 2 {
			t.Fatalf("submit: %v %v", ids, err)
		}
		j1, _ := e.jobs.Get(ctx, ids[0])
		j2, _ := e.jobs.Get(ctx, ids[1])
		if j1.Kind != job.KindHTTP || j1.Name != "one.iso" || j2.Name != "two.bin" || j1.Category != "tv" {
			t.Fatalf("jobs = %+v %+v", j1, j2)
		}
		if strings.Contains(j1.Source, "SECRETTOKEN") || strings.Contains(j1.Source, "mirror-b") {
			t.Errorf("source %q must be the redacted best mirror", j1.Source)
		}
		src, err := e.jobs.HTTPSource(ctx, ids[0])
		if err != nil || src.URL != "https://mirror-a.example/one.iso" || !strings.HasPrefix(src.Checksum, "sha256:aa") {
			t.Fatalf("source = %+v, %v", src, err)
		}
		for _, want := range []string{"mirror-b.example", `"priority":2`, "SECRETTOKEN"} {
			if !strings.Contains(src.Metalink, want) {
				t.Errorf("the stored mirrors %q lack %q", src.Metalink, want)
			}
		}
		if strings.Contains(src.Metalink, "ftp://") || strings.Contains(src.Metalink, "torrent") {
			t.Errorf("an ftp or torrent source was kept: %s", src.Metalink)
		}
	})

	t.Run("a link to a Metalink", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/metalink4+xml")
			_, _ = w.Write([]byte(strings.Replace(metaTwoFiles, `<file name="sub/dir/two.bin"><size>5</size><url>https://mirror-a.example/two.bin</url></file>`, "", 1)))
		}))
		defer srv.Close()
		ids, err := e.svc.Submit(ctx, Submission{URL: srv.URL + "/dl/files.meta4", Kind: SubmitHTTP, AllowDuplicate: true})
		if err != nil || len(ids) != 1 {
			t.Fatalf("submit: %v %v", ids, err)
		}
		if j, _ := e.jobs.Get(ctx, ids[0]); j.Kind != job.KindHTTP || j.Name != "one.iso" {
			t.Errorf("job = %+v", j)
		}
	})

	t.Run("not through the NZB-only routes", func(t *testing.T) {
		_, err := e.svc.Submit(ctx, Submission{NZB: []byte(metaTwoFiles), Filename: "files.meta4"})
		var in *InputError
		if !errors.As(err, &in) || !strings.Contains(in.Title, "Metalink") {
			t.Errorf("a Metalink without the kind was not refused: %v", err)
		}
		_, err = e.svc.Submit(ctx, Submission{URL: "https://x.example/files.meta4"})
		if !errors.As(err, &in) {
			t.Errorf("a Metalink link without the kind was not refused: %v", err)
		}
	})

	t.Run("refused", func(t *testing.T) {
		cases := map[string]string{
			"no http mirror":    `<metalink xmlns="urn:ietf:params:xml:ns:metalink"><file name="a.bin"><url>ftp://x.example/a.bin</url><metaurl mediatype="torrent">https://t.example/a.torrent</metaurl></file></metalink>`,
			"escaping name":     `<metalink xmlns="urn:ietf:params:xml:ns:metalink"><file name="../../etc/cron.d/x"><url>https://x.example/a.bin</url></file></metalink>`,
			"absolute name":     `<metalink xmlns="urn:ietf:params:xml:ns:metalink"><file name="/etc/passwd"><url>https://x.example/a.bin</url></file></metalink>`,
			"unverifiable hash": `<metalink xmlns="urn:ietf:params:xml:ns:metalink"><file name="a.bin"><hash type="sha3-512">` + strings.Repeat("a", 128) + `</hash><url>https://x.example/a.bin</url></file></metalink>`,
			"not a metalink":    `<?xml version="1.0"?><nzb xmlns="x"></nzb><!-- .meta4 -->`,
			"doctype":           `<?xml version="1.0"?><!DOCTYPE metalink [<!ENTITY a "b">]><metalink xmlns="urn:ietf:params:xml:ns:metalink"><file name="a"><url>https://x.example/a</url></file></metalink>`,
		}
		for name, doc := range cases {
			_, err := e.svc.Submit(ctx, Submission{NZB: []byte(doc), Filename: "x.meta4", Kind: KindAuto})
			var in *InputError
			if !errors.As(err, &in) {
				t.Errorf("%s: err = %v, want a refusal", name, err)
			}
		}
	})
}
