package intake

import (
	"errors"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

// TestDetectKind fails if a magnet link, a .torrent URL, file or content, or a remote URL is taken for
// an NZB, or if an http(s) URL or an NZB in any container is taken for something else.
func TestDetectKind(t *testing.T) {
	torrent := []byte("d8:announce20:http://tracker.test/a4:infod6:lengthi3e4:name1:xee")
	cases := []struct {
		name string
		sub  Submission
		want job.Kind
	}{
		{"nzb file", Submission{Filename: "a.nzb", NZB: []byte("<?xml version=\"1.0\"?><nzb/>")}, job.KindNZB},
		{"gzip nzb", Submission{Filename: "a.nzb.gz", NZB: []byte{0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 0}}, job.KindNZB},
		{"http url", Submission{URL: "https://indexer.test/getnzb/abc?apikey=k"}, job.KindNZB},
		{"http url with other extension", Submission{URL: "https://host.test/files/movie.mkv"}, job.KindNZB},
		{"magnet", Submission{URL: "magnet:?xt=urn:btih:abc"}, job.KindTorrent},
		{"magnet upper case", Submission{URL: "  MAGNET:?xt=urn:btih:abc"}, job.KindTorrent},
		{"torrent url", Submission{URL: "https://t.test/a/b.TORRENT?pk=1"}, job.KindTorrent},
		{"torrent file", Submission{Filename: "a.torrent", NZB: []byte("x")}, job.KindTorrent},
		{"torrent content under an nzb name", Submission{Filename: "a.nzb", NZB: torrent}, job.KindTorrent},
		{"ftp", Submission{URL: "ftp://h.test/a"}, job.KindRemote},
		{"sftp", Submission{URL: "sftp://h.test/a"}, job.KindRemote},
		{"s3", Submission{URL: "s3://bucket/key"}, job.KindRemote},
		{"webdavs", Submission{URL: "webdavs://h.test/a"}, job.KindRemote},
	}
	for _, c := range cases {
		if got := DetectKind(c.sub); got != c.want {
			t.Errorf("%s: DetectKind = %q, want %q", c.name, got, c.want)
		}
	}
}

// TestCheckKindsRefusesWithoutDownloader fails if a kind without a downloader is let through, or the
// refusal carries no machine code or repeats the URL.
func TestCheckKindsRefusesWithoutDownloader(t *testing.T) {
	if err := CheckKinds([]Submission{{URL: "https://x.test/a"}, {Filename: "a.nzb", NZB: []byte("<nzb/>")}}); err != nil {
		t.Fatalf("NZB submissions refused: %v", err)
	}
	err := CheckKinds([]Submission{{URL: "https://x.test/a"}, {URL: "magnet:?xt=urn:btih:secret-hash"}})
	var in *InputError
	if !errors.As(err, &in) || in.Code != CodeKindNotSupported || in.Forbidden {
		t.Fatalf("err = %#v", err)
	}
	if !errors.Is(err, ErrInvalid) {
		t.Error("the refusal is not an invalid submission")
	}
	for _, s := range []string{in.Title, in.Detail} {
		if strings.Contains(s, "secret-hash") {
			t.Errorf("the refusal repeats the link: %q", s)
		}
	}
}
