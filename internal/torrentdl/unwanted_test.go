package torrentdl

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/unwanted"
)

// TestTorrentUnwantedRule: a torrent job that names no files (a magnet link added through the API, by
// Sonarr or Radarr, from a feed) takes every file that the unwanted-extension rules do not refuse: the
// refused ones are never fetched, the choice is recorded on the job, and a torrent of nothing but
// unwanted files fails clearly. A job that names its files keeps them.
func TestTorrentUnwantedRule(t *testing.T) {
	files := content{"Show.S01E01.mkv": payload(200<<10, 31), "setup.exe": payload(70<<10, 32), "notes.txt": payload(5, 33)}
	tr := newTracker(t)
	seedDir := t.TempDir()
	raw, ih := writeTree(t, seedDir, "rel", files, 64<<10, tr.announceURL())
	sd := startSeeder(t, seedDir, raw, seedOpts{})
	tr.setPeers(sd.addr())
	magnet := "magnet:?xt=urn:btih:" + ih.HexString() + "&dn=rel&tr=" + tr.announceURL()
	block := unwanted.Rules{Mode: unwanted.ModeBlock, Extensions: []string{"exe"}, Action: unwanted.ActionPause}
	rules := func(r unwanted.Rules) func(context.Context) func(string) bool {
		return func(context.Context) func(string) bool { return r.UnwantedListed }
	}

	t.Run("a magnet link without a choice", func(t *testing.T) {
		e := newEnv(t)
		d := e.downloader(func(o *Options) { o.Unwanted = rules(block) })
		j := e.newJob(job.TorrentSource{Input: job.TorrentMagnet, Magnet: magnet, InfoHash: ih.HexString()})
		req := e.request(j)
		if _, err := d.Run(context.Background(), req); err != nil {
			t.Fatal(err)
		}
		readTree(t, req.Dir, content{"Show.S01E01.mkv": files["Show.S01E01.mkv"], "notes.txt": files["notes.txt"]})
		if _, err := os.Stat(filepath.Join(req.Dir, "setup.exe")); err == nil {
			t.Fatal("an unwanted file was downloaded")
		}
		src, _ := e.jobs.TorrentSource(context.Background(), j.ID)
		if len(src.Selected) != 2 || len(src.Files) != 3 {
			t.Fatalf("the choice is not recorded: %+v", src.Selected)
		}
	})

	t.Run("a choice is kept", func(t *testing.T) {
		e := newEnv(t)
		d := e.downloader(func(o *Options) { o.Unwanted = rules(block) })
		j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw, Selected: []int{0, 1, 2}})
		req := e.request(j)
		if _, err := d.Run(context.Background(), req); err != nil {
			t.Fatal(err)
		}
		readTree(t, req.Dir, files)
	})

	t.Run("nothing wanted", func(t *testing.T) {
		e := newEnv(t)
		allow := unwanted.Rules{Mode: unwanted.ModeAllow, Extensions: []string{"flac"}, Action: unwanted.ActionPause}
		d := e.downloader(func(o *Options) { o.Unwanted = rules(allow) })
		j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw})
		_, err := d.Run(context.Background(), e.request(j))
		var fe *FailError
		if !errors.As(err, &fe) || !strings.Contains(fe.Msg, "unwanted") {
			t.Fatalf("got %v", err)
		}
	})
}
