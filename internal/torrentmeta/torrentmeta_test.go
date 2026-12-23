package torrentmeta

import (
	"errors"
	"strings"
	"testing"

	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"
)

func build(t *testing.T, info metainfo.Info) []byte {
	t.Helper()
	info.PieceLength = 16384
	info.Pieces = make([]byte, 20*((info.TotalLength()+16383)/16384+1))
	ib, err := bencode.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	b, err := bencode.Marshal(metainfo.MetaInfo{InfoBytes: ib})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestUnsafePathsAreRefused(t *testing.T) {
	cases := map[string][]metainfo.FileInfo{
		"traversal": {{Length: 5, Path: []string{"a", "..", "b"}}},
		"dot":       {{Length: 5, Path: []string{"."}}},
		"separator": {{Length: 5, Path: []string{"a/b"}}},
		"backslash": {{Length: 5, Path: []string{`a\b`}}},
		"nul":       {{Length: 5, Path: []string{"a\x00b"}}},
		"empty":     {{Length: 5, Path: []string{""}}},
		"nopath":    {{Length: 5}},
		"symlink":   {{Length: 5, Path: []string{"l"}, ExtendedFileAttrs: metainfo.ExtendedFileAttrs{Attr: "l", SymlinkPath: []string{"/etc/passwd"}}}},
		"collision": {{Length: 5, Path: []string{"A"}}, {Length: 5, Path: []string{"a"}}},
		"filedir":   {{Length: 5, Path: []string{"a"}}, {Length: 5, Path: []string{"a", "b"}}},
	}
	for name, files := range cases {
		t.Run(name, func(t *testing.T) {
			raw := build(t, metainfo.Info{Name: "x", Files: files})
			if _, _, err := ParseTorrent(raw, Limits{}); err == nil {
				t.Fatal("an unsafe torrent was accepted")
			}
		})
	}
	raw := build(t, metainfo.Info{Name: "..", Length: 5})
	if _, _, err := ParseTorrent(raw, Limits{}); !errors.Is(err, ErrUnsafe) {
		t.Fatalf("a torrent named .. : %v", err)
	}
}

func TestLimitsAndListing(t *testing.T) {
	files := []metainfo.FileInfo{
		{Length: 10, Path: []string{"d", "one.bin"}},
		{Length: 20, Path: []string{".pad", "5"}, ExtendedFileAttrs: metainfo.ExtendedFileAttrs{Attr: "p"}},
		{Length: 30, Path: []string{"two.bin"}},
	}
	raw := build(t, metainfo.Info{Name: "pack", Files: files})
	_, sum, err := ParseTorrent(raw, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if len(sum.Files) != 2 || sum.Files[1].Index != 2 || sum.Files[1].Path != "two.bin" || sum.Total != 60 {
		t.Fatalf("listing %+v", sum)
	}
	if _, _, err := ParseTorrent(raw, Limits{MaxFiles: 2}); err == nil || !strings.Contains(err.Error(), "files") {
		t.Fatalf("file limit: %v", err)
	}
	if _, _, err := ParseTorrent(raw, Limits{MaxBytes: 50}); err == nil {
		t.Fatal("size limit not applied")
	}
	if _, _, err := ParseTorrent([]byte("not a torrent"), Limits{}); err == nil {
		t.Fatal("garbage accepted")
	}
}

func TestMagnet(t *testing.T) {
	m, err := ParseMagnet("magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567&dn=Name&tr=http%3A%2F%2Ft%2Fa%3Fpasskey%3Dsecret")
	if err != nil || m.InfoHash != "0123456789abcdef0123456789abcdef01234567" || m.Name != "Name" || len(m.Trackers) != 1 {
		t.Fatalf("%+v %v", m, err)
	}
	if strings.Contains(Redacted(m.InfoHash), "secret") {
		t.Fatal("redacted magnet keeps a tracker")
	}
	if _, err := ParseMagnet("magnet:?dn=x"); err == nil {
		t.Fatal("a magnet without a hash was accepted")
	}
	if got, err := CleanSelection([]int{3, 1, 3}); err != nil || len(got) != 2 || got[0] != 1 {
		t.Fatalf("%v %v", got, err)
	}
	if _, err := CleanSelection([]int{-1}); err == nil {
		t.Fatal("negative index")
	}
}
