package intake

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"

	"github.com/piwi3910/gonzbd/internal/job"
)

func torrentFile(t *testing.T, name string, files []metainfo.FileInfo) []byte {
	t.Helper()
	info := metainfo.Info{Name: name, PieceLength: 16384, Files: files}
	if len(files) == 0 {
		info.Length = 100
	}
	info.Pieces = make([]byte, 20*8)
	ib, err := bencode.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	b, err := bencode.Marshal(metainfo.MetaInfo{InfoBytes: ib, Announce: "http://tracker.test/announce?passkey=secret"})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestTorrentIntake: with a torrent downloader a magnet link or a .torrent file from the web interface
// or the native API becomes a torrent job, the file selection is checked and sizes the job, an unsafe
// torrent is refused, the same info hash is a duplicate, no secret of a tracker is shown, and a route
// that takes NZBs only (the SABnzbd API, feeds, the watched folder) still refuses a torrent.
func TestTorrentIntake(t *testing.T) {
	env := newEnv(t, func(o *Options) { o.Torrents = true })
	ctx := context.Background()
	files := []metainfo.FileInfo{
		{Length: 100, Path: []string{"a.mkv"}}, {Length: 40, Path: []string{"b.nfo"}}, {Length: 60, Path: []string{"d", "c.srt"}},
	}
	raw := torrentFile(t, "Show.S01", files)

	t.Run("torrent file with a selection", func(t *testing.T) {
		ids, err := env.svc.Submit(ctx, Submission{NZB: raw, Filename: "Show.torrent", Kind: KindAuto, Files: []int{2, 0, 2}, Sequential: true})
		if err != nil || len(ids) != 1 {
			t.Fatalf("%v %v", ids, err)
		}
		j, _ := env.jobs.Get(ctx, ids[0])
		src, err := env.jobs.TorrentSource(ctx, ids[0])
		if err != nil {
			t.Fatal(err)
		}
		if j.Kind != job.KindTorrent || j.Name != "Show.S01" || j.Bytes != 160 || j.Source != "torrent file" {
			t.Errorf("job %+v", j)
		}
		if len(src.Selected) != 2 || src.Selected[0] != 0 || src.Selected[1] != 2 || !src.Sequential || len(src.Files) != 3 || src.InfoHash == "" {
			t.Errorf("source %+v", src)
		}
		// The same torrent again is the same download.
		_, err = env.svc.Submit(ctx, Submission{NZB: raw, Filename: "Show.torrent", Kind: SubmitTorrent})
		var dup *ErrDuplicate
		if !errors.As(err, &dup) {
			t.Errorf("the same info hash was accepted twice: %v", err)
		}
	})

	t.Run("magnet link", func(t *testing.T) {
		m := "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567&dn=Some.Release&tr=http%3A%2F%2Ft.test%2Fa%3Fpasskey%3Dsecret"
		ids, err := env.svc.Submit(ctx, Submission{URL: m, Kind: SubmitTorrent})
		if err != nil {
			t.Fatal(err)
		}
		j, _ := env.jobs.Get(ctx, ids[0])
		if j.Kind != job.KindTorrent || j.Name != "Some.Release" || strings.Contains(j.Source, "secret") || !strings.Contains(j.Source, "0123456789abcdef") {
			t.Errorf("job %+v", j)
		}
	})

	t.Run("refused", func(t *testing.T) {
		bad := torrentFile(t, "x", []metainfo.FileInfo{{Length: 5, Path: []string{"..", "evil"}}})
		cases := map[string]Submission{
			"unsafe path":     {NZB: bad, Filename: "x.torrent", Kind: KindAuto},
			"no such file":    {NZB: raw, Filename: "x.torrent", Kind: KindAuto, Files: []int{7}},
			"empty selection": {NZB: raw, Filename: "x.torrent", Kind: KindAuto, Files: []int{}},
			"bad magnet":      {URL: "magnet:?dn=nothing", Kind: KindAuto},
			"not a torrent":   {URL: "https://x.test/a", Kind: SubmitTorrent},
		}
		for name, sub := range cases {
			if _, err := env.svc.Submit(ctx, sub); err == nil {
				t.Errorf("%s: accepted", name)
			}
		}
	})

	t.Run("routes that take NZBs only", func(t *testing.T) {
		_, err := env.svc.Submit(ctx, Submission{URL: "magnet:?xt=urn:btih:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"})
		var in *InputError
		if !errors.As(err, &in) || in.Code != CodeKindNotSupported {
			t.Errorf("a magnet from an NZB-only route: %v", err)
		}
		_, err = env.svc.Submit(ctx, Submission{NZB: raw, Filename: "again.torrent"})
		if !errors.As(err, &in) || in.Code != CodeKindNotSupported {
			t.Errorf("a .torrent from an NZB-only route: %v", err)
		}
	})

	t.Run("without a torrent downloader", func(t *testing.T) {
		off := newEnv(t, nil)
		_, err := off.svc.Submit(ctx, Submission{NZB: raw, Filename: "x.torrent", Kind: KindAuto})
		var in *InputError
		if !errors.As(err, &in) || in.Code != CodeKindNotSupported {
			t.Errorf("got %v", err)
		}
	})
}
