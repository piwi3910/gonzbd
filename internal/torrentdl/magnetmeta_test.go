package torrentdl

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/torrentnet"
)

// TestMagnetMetadataBeforeStart: the file list of a magnet link is fetched before any job exists, with
// the torrent client of the session model and no payload: not one piece is requested from the seeder and
// nothing is written, the client stops again when the list is there (and on a timeout, a cancel, or while
// the network path is down), and the job that the user confirms starts from the fetched metadata with the
// files chosen, without fetching the list again.
func TestMagnetMetadataBeforeStart(t *testing.T) {
	files := content{"disc/one.bin": payload(300<<10, 21), "two.bin": payload(170<<10, 22), "three.txt": payload(9, 23)}
	tr := newTracker(t)
	seedDir := t.TempDir()
	raw, ih := writeTree(t, seedDir, "pack", files, 64<<10, tr.announceURL())
	sd := startSeeder(t, seedDir, raw, seedOpts{})
	tr.setPeers(sd.addr())
	magnet := "magnet:?xt=urn:btih:" + ih.HexString() + "&dn=pack&tr=" + tr.announceURL()

	e := newEnv(t)
	d := e.downloader(nil)

	pv, err := d.Metadata(context.Background(), magnet)
	if err != nil {
		t.Fatal(err)
	}
	if pv.Summary.InfoHash != ih.HexString() || len(pv.Summary.Files) != 3 || pv.Summary.Total != int64(300<<10+170<<10+9) || pv.Summary.Name != "pack" {
		t.Fatalf("summary %+v", pv.Summary)
	}
	if d.Running() {
		t.Fatal("the torrent client still runs after the metadata arrived")
	}
	time.Sleep(300 * time.Millisecond) // a request for a piece would be answered by now
	if n := sd.uploaded(); n != 0 {
		t.Fatalf("the seeder sent %d payload bytes before the user confirmed", n)
	}
	if _, err := os.Stat(e.dir); err == nil {
		t.Fatal("a folder was made for a torrent nobody confirmed")
	}
	if got, ok := d.CachedMetadata(ih.HexString()); !ok || string(got) != string(pv.Torrent) {
		t.Fatalf("the fetched metadata is not kept for the job: %v", ok)
	}

	// Confirmed: the job takes the metadata that was fetched and the files that were chosen.
	var chosen []int
	for _, f := range pv.Summary.Files {
		if f.Path != "two.bin" {
			chosen = append(chosen, f.Index)
		}
	}
	j := e.newJob(job.TorrentSource{Input: job.TorrentMagnet, Magnet: magnet, InfoHash: ih.HexString(), Torrent: pv.Torrent, Selected: chosen})
	req := e.request(j)
	if _, err := d.Run(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	readTree(t, req.Dir, content{"disc/one.bin": files["disc/one.bin"], "three.txt": files["three.txt"]})
	if _, err := os.Stat(filepath.Join(req.Dir, "two.bin")); err == nil {
		t.Fatal("a file that was not chosen is on disk")
	}
	if n := sd.uploaded(); n < int64(300<<10) || n >= int64(300<<10+170<<10) {
		t.Fatalf("the seeder sent %d bytes for a choice of %d", n, 300<<10+9)
	}

	t.Run("no metadata within the timeout", func(t *testing.T) {
		d := newEnv(t).downloader(func(o *Options) { o.MetadataTimeout = 400 * time.Millisecond })
		empty := newTracker(t)
		_, err := d.Metadata(context.Background(), "magnet:?xt=urn:btih:"+strings.Repeat("cd", 20)+"&tr="+empty.announceURL())
		if !errors.Is(err, ErrNoMetadata) {
			t.Fatalf("got %v", err)
		}
		if d.Running() {
			t.Fatal("the client runs after the timeout")
		}
	})

	t.Run("cancelled", func(t *testing.T) {
		d := newEnv(t).downloader(nil)
		empty := newTracker(t)
		ctx, cancel := context.WithCancel(context.Background())
		go func() { time.Sleep(200 * time.Millisecond); cancel() }()
		_, err := d.Metadata(ctx, "magnet:?xt=urn:btih:"+strings.Repeat("ef", 20)+"&tr="+empty.announceURL())
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v", err)
		}
		if d.Running() {
			t.Fatal("the client runs after the cancel")
		}
	})

	t.Run("network path down", func(t *testing.T) {
		path := newFakePath(torrentnet.Route{Mode: torrentnet.Direct})
		path.setDown("the VPN interface is gone")
		d := newEnv(t).downloader(func(o *Options) { o.Path = path })
		quiet := newTracker(t)
		_, err := d.Metadata(context.Background(), "magnet:?xt=urn:btih:"+ih.HexString()+"&tr="+quiet.announceURL())
		var held *HeldError
		if !errors.As(err, &held) || !strings.Contains(held.Reason, "VPN") {
			t.Fatalf("got %v", err)
		}
		if d.Running() {
			t.Fatal("the client started with the path down")
		}
		quiet.mu.Lock()
		seen := len(quiet.remotes)
		quiet.mu.Unlock()
		if seen != 0 {
			t.Fatalf("the tracker saw %d announces with the path down", seen)
		}
	})

	t.Run("not a magnet link", func(t *testing.T) {
		if _, err := newEnv(t).downloader(nil).Metadata(context.Background(), "http://example.test/x"); err == nil {
			t.Fatal("accepted")
		}
	})
}
