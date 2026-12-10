package nntptest

import (
	"bytes"
	"crypto/sha256"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/yenc"
)

func streamSpec() ReleaseSpec {
	return ReleaseSpec{
		Name: "Stream.Release", ArticleSize: 5000,
		Files: []FileSpec{{Name: "a.bin", Size: 23456}, {Name: "b.bin", Size: 100}},
	}
}

// TestStreamedReleaseRoundTrip fails if composed articles stop decoding to the
// exact bytes WriteFile reports, or the NZB stops matching the articles.
func TestStreamedReleaseRoundTrip(t *testing.T) {
	r := NewStreamedRelease(5, streamSpec(), 3)
	if r.Articles() != 5+1 {
		t.Fatalf("articles = %d", r.Articles())
	}
	for i, f := range r.Files() {
		var got []byte
		for p := 1; p <= r.Parts(i); p++ {
			id := r.ID(i, p)
			if !strings.Contains(string(r.NZB), ">"+id+"<") {
				t.Fatalf("NZB lacks %s", id)
			}
			body, ok := r.Article(id)
			if !ok {
				t.Fatalf("no article %s", id)
			}
			// Un-stuff dots the way a client connection does.
			body = bytes.ReplaceAll(body, []byte("\r\n.."), []byte("\r\n."))
			info, data, err := yenc.DecodeArticle(body, nil)
			if err != nil {
				t.Fatalf("decode %s: %v", id, err)
			}
			if info.Begin != int64(len(got))+1 || info.FileSize != int64(f.Size) {
				t.Fatalf("%s: info %+v after %d bytes", id, info, len(got))
			}
			got = append(got, data...)
		}
		var want bytes.Buffer
		if err := r.WriteFile(i, &want); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want.Bytes()) || sha256.Sum256(got) != r.SHA256(i) {
			t.Fatalf("file %s: decoded bytes differ from WriteFile", f.Name)
		}
	}
	for _, id := range []string{"", "x@nntptest", "s5.9.1@nntptest", "s5.0.99@nntptest", "s6.0.1@nntptest", "s5.0.1@other"} {
		if _, ok := r.Article(id); ok {
			t.Fatalf("unknown id %q served", id)
		}
	}
}

// TestStreamedReleaseDeterministic fails if a seed stops reproducing the same
// articles, or different seeds stop differing.
func TestStreamedReleaseDeterministic(t *testing.T) {
	a, b, c := NewStreamedRelease(1, streamSpec(), 0), NewStreamedRelease(1, streamSpec(), 0), NewStreamedRelease(2, streamSpec(), 0)
	if !bytes.Equal(a.NZB, b.NZB) {
		t.Fatal("same seed, different NZB")
	}
	x, _ := a.Article(a.ID(0, 2))
	y, _ := b.Article(b.ID(0, 2))
	if !bytes.Equal(x, y) {
		t.Fatal("same seed, different article")
	}
	if a.SHA256(0) == c.SHA256(0) {
		t.Fatal("different seeds, same file")
	}
}

// TestServerArticleFuncAndBytesSent fails if ArticleFunc articles stop being
// served, or BytesSent stops counting what was written to the client.
func TestServerArticleFuncAndBytesSent(t *testing.T) {
	r := NewStreamedRelease(5, streamSpec(), 2)
	s := NewServer(t, Options{ArticleFunc: r.Article})
	c := dialRaw(t, s)
	c.line()
	if l := c.cmd("BODY <" + r.ID(0, 1) + ">"); !strings.HasPrefix(l, "222") {
		t.Fatalf("BODY: %q", l)
	}
	for c.line() != "." {
	}
	if l := c.cmd("BODY <nope@nntptest>"); !strings.HasPrefix(l, "430") {
		t.Fatalf("unknown id: %q", l)
	}
	body, _ := r.Article(r.ID(0, 1))
	if got := s.Stats().BytesSent; got < int64(len(body)) {
		t.Fatalf("BytesSent = %d, want at least %d", got, len(body))
	}
}
