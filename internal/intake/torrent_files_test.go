package intake

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/anacrolix/torrent/metainfo"

	"github.com/piwi3910/gonzbd/internal/unwanted"
)

// TestTorrentIntakeRules: a torrent that comes with no choice of files (the native API, a feed, a
// Torznab grab, Sonarr or Radarr) takes every file the unwanted-extension rules do not refuse, at once
// when its file list is known: a .torrent file, or a magnet link whose metadata was fetched before
// (GONZBD-250). A choice that was sent is kept as it is, and a torrent of nothing but unwanted files is
// refused.
func TestTorrentIntakeRules(t *testing.T) {
	rules := unwanted.Rules{Mode: unwanted.ModeBlock, Extensions: []string{"exe", "lnk"}, Action: unwanted.ActionPause}
	files := []metainfo.FileInfo{
		{Length: 100, Path: []string{"a.mkv"}}, {Length: 40, Path: []string{"setup.exe"}}, {Length: 60, Path: []string{"d", "c.srt"}},
	}
	ctx := context.Background()
	newRuleEnv := func(t *testing.T, r unwanted.Rules, cache map[string][]byte) *env {
		return newEnv(t, func(o *Options) {
			o.Torrents = true
			o.UnwantedRules = func(context.Context) unwanted.Rules { return r }
			o.TorrentMeta = func(ih string) ([]byte, bool) { b, ok := cache[ih]; return b, ok }
		})
	}

	t.Run("a torrent file without a choice", func(t *testing.T) {
		env := newRuleEnv(t, rules, nil)
		ids, err := env.svc.Submit(ctx, Submission{NZB: torrentFile(t, "Show", files), Filename: "Show.torrent", Kind: KindAuto, ViaAPI: true})
		if err != nil {
			t.Fatal(err)
		}
		j, _ := env.jobs.Get(ctx, ids[0])
		src, _ := env.jobs.TorrentSource(ctx, ids[0])
		if len(src.Selected) != 2 || src.Selected[0] != 0 || src.Selected[1] != 2 || j.Bytes != 160 || len(src.Files) != 3 {
			t.Fatalf("selected %v, size %d", src.Selected, j.Bytes)
		}
	})

	t.Run("a choice is kept", func(t *testing.T) {
		env := newRuleEnv(t, rules, nil)
		ids, err := env.svc.Submit(ctx, Submission{NZB: torrentFile(t, "Keep", files), Filename: "Keep.torrent", Kind: KindAuto, Files: []int{0, 1}})
		if err != nil {
			t.Fatal(err)
		}
		src, _ := env.jobs.TorrentSource(ctx, ids[0])
		if len(src.Selected) != 2 || src.Selected[1] != 1 {
			t.Fatalf("the choice was changed: %v", src.Selected)
		}
	})

	t.Run("without rules every file", func(t *testing.T) {
		env := newRuleEnv(t, unwanted.Rules{Mode: unwanted.ModeOff}, nil)
		ids, err := env.svc.Submit(ctx, Submission{NZB: torrentFile(t, "All", files), Filename: "All.torrent", Kind: KindAuto})
		if err != nil {
			t.Fatal(err)
		}
		src, _ := env.jobs.TorrentSource(ctx, ids[0])
		if src.Selected != nil {
			t.Fatalf("selected %v", src.Selected)
		}
	})

	t.Run("nothing wanted", func(t *testing.T) {
		env := newRuleEnv(t, unwanted.Rules{Mode: unwanted.ModeAllow, Extensions: []string{"flac"}, Action: unwanted.ActionPause}, nil)
		_, err := env.svc.Submit(ctx, Submission{NZB: torrentFile(t, "None", files), Filename: "None.torrent", Kind: KindAuto})
		var in *InputError
		if !errors.As(err, &in) || !strings.Contains(in.Title, "unwanted") {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("a magnet link whose metadata was fetched", func(t *testing.T) {
		raw := torrentFile(t, "Pack", files)
		mi, err := metainfo.Load(strings.NewReader(string(raw)))
		if err != nil {
			t.Fatal(err)
		}
		ih := mi.HashInfoBytes().HexString()
		env := newRuleEnv(t, rules, map[string][]byte{ih: raw})
		ids, err := env.svc.Submit(ctx, Submission{URL: "magnet:?xt=urn:btih:" + ih + "&dn=Pack", Kind: SubmitTorrent})
		if err != nil {
			t.Fatal(err)
		}
		j, _ := env.jobs.Get(ctx, ids[0])
		src, _ := env.jobs.TorrentSource(ctx, ids[0])
		if src.Input != "magnet" || src.Magnet == "" || len(src.Torrent) == 0 || len(src.Files) != 3 || len(src.Selected) != 2 || j.Bytes != 160 {
			t.Fatalf("source %+v size %d", src, j.Bytes)
		}
		// The choice that came with it is kept over the fetched list.
		other := newRuleEnv(t, rules, map[string][]byte{ih: raw})
		ids, err = other.svc.Submit(ctx, Submission{URL: "magnet:?xt=urn:btih:" + ih, Kind: SubmitTorrent, Files: []int{1}})
		if err != nil {
			t.Fatal(err)
		}
		kept, _ := other.jobs.TorrentSource(ctx, ids[0])
		if len(kept.Selected) != 1 || kept.Selected[0] != 1 {
			t.Fatalf("selected %v", kept.Selected)
		}
	})

	t.Run("a magnet link nobody looked at", func(t *testing.T) {
		env := newRuleEnv(t, rules, nil)
		ids, err := env.svc.Submit(ctx, Submission{URL: "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567&dn=Blind", Kind: SubmitTorrent})
		if err != nil {
			t.Fatal(err)
		}
		src, _ := env.jobs.TorrentSource(ctx, ids[0])
		if len(src.Torrent) != 0 || src.Selected != nil {
			t.Fatalf("source %+v", src)
		}
	})
}
