package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/anacrolix/torrent"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/seeding"
	"github.com/piwi3910/gonzbd/internal/stages"
	"github.com/piwi3910/gonzbd/internal/storage"
	"github.com/piwi3910/gonzbd/internal/torrentdl"
	"github.com/piwi3910/gonzbd/internal/torrentdl/torrenttest"
)

func inode(t *testing.T, p string) uint64 {
	t.Helper()
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	return fi.Sys().(*syscall.Stat_t).Ino
}

// TestTorrentPublishWhileSeeding fails if a finished torrent is not published through the real
// post-processing pipeline (extraction of its archive included) while its own files stay in the job's
// folder, byte for byte what the torrent names, and keep uploading to a peer afterwards; if the
// published copy of a file is not a hard link to the seeding file on one filesystem or not a copy when
// the publish crosses filesystems; if post-processing (verify, repair, clean-up of the archive, the work
// folders) touches the seeding files; or if the job is anything but completed once it is published.
func TestTorrentPublishWhileSeeding(t *testing.T) {
	movie := randBytes(7, 150_000)
	notes := []byte("notes\n")
	readme := randBytes(8, 3000)
	archive := zipOf(t, map[string][]byte{"inside/readme.txt": readme})

	for _, tc := range []struct {
		name      string
		sameFS    bool
		wantLinks bool
	}{
		{"hard link on one filesystem", true, true},
		{"copy across filesystems", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			var dl *torrentdl.Downloader
			var mgr *seeding.Manager
			e := newPPEnv(t, func(so *stages.Options) {
				dl = torrentdl.New(torrentdl.Options{
					Jobs: so.Jobs, StateDir: filepath.Join(filepath.Dir(so.IncompleteDir), "state", "torrent"), NoDHT: true, MetadataTimeout: 20 * time.Second,
					Network: torrentdl.Network{ListenHost: func(string) string { return "127.0.0.1" }},
					Client:  func(c *torrent.ClientConfig) { c.DisableIPv6 = true },
				})
				mgr = seeding.New(ctx, seeding.Options{
					Jobs: so.Jobs, Torrents: dl, Interval: 20 * time.Millisecond, RecordEvery: 50 * time.Millisecond,
					Folders: storage.NewFolders(storage.Settings{IncompleteDir: so.IncompleteDir, CompleteDir: so.CompleteDir}),
				})
				so.Seeding = mgr
				if !tc.sameFS {
					so.Publish.SameFS = func(string, string) (bool, error) { return false, nil }
				}
			})
			t.Cleanup(func() { cancel(); mgr.Wait() })

			sw := torrenttest.New(t, "Show", map[string][]byte{"movie.mkv": movie, "extras/notes.txt": notes, "pack.zip": archive}, 16<<10)
			src := job.TorrentSource{Input: job.TorrentFile, Torrent: sw.Torrent, InfoHash: sw.InfoHash}
			js, err := e.jobs.SubmitBatch(ctx, []job.NewJob{{Name: "Show", Kind: job.KindTorrent, Torrent: &src}})
			if err != nil {
				t.Fatal(err)
			}
			j := js[0]
			if j.State != job.Queued {
				t.Fatalf("a new torrent job is %s", j.State)
			}
			if err := e.jobs.Transition(ctx, j.ID, job.Downloading, ""); err != nil {
				t.Fatal(err)
			}
			dir := e.jobDir(j.ID)
			if _, err := dl.Run(ctx, torrentdl.Request{JobID: j.ID, Name: "Show", Dir: dir, KeepState: true, ProgressInterval: 20 * time.Millisecond, CheckpointInterval: 50 * time.Millisecond}); err != nil {
				t.Fatal(err)
			}
			sw.Stop() // from here on the only source of the data is gonzbd
			before := tree(t, dir)
			j, _ = e.jobs.Get(ctx, j.ID)

			got := e.process(j)
			if got.State != job.Completed {
				t.Fatalf("the job is %s: %s", got.State, got.Explanation)
			}
			out := e.output()
			published := tree(t, out)
			want := map[string][]byte{"movie.mkv": movie, "extras/notes.txt": notes, "inside/readme.txt": readme}
			for rel, b := range want {
				if !bytes.Equal(readFile(t, filepath.Join(out, filepath.FromSlash(rel))), b) {
					t.Errorf("published %s differs", rel)
				}
			}
			if _, ok := published["pack.zip"]; ok || len(published) != len(want) {
				t.Errorf("the published output is %v: the extracted archive must not be published", names(published))
			}
			// The seeding files are untouched, and nothing of post-processing is left in the folder.
			after := tree(t, dir)
			if len(after) != len(before) {
				t.Errorf("the job's folder holds %v, want %v", names(after), names(before))
			}
			for rel, h := range before {
				if after[rel] != h {
					t.Errorf("seeding file %s changed while the job was post-processed", rel)
				}
			}
			for _, d := range []string{stages.UnpackedDir, stages.StagingDir} {
				if _, err := os.Stat(filepath.Join(dir, d)); err == nil {
					t.Errorf("%s was left in the job's folder", d)
				}
			}
			linked := inode(t, filepath.Join(out, "movie.mkv")) == inode(t, filepath.Join(dir, "movie.mkv"))
			if linked != tc.wantLinks {
				t.Errorf("published file is a hard link to the seeding file: %v, want %v", linked, tc.wantLinks)
			}
			rec, err := e.jobs.Seed(ctx, j.ID)
			if err != nil || rec.State != job.SeedSeeding || rec.Size != got.Bytes || rec.Size == 0 {
				t.Fatalf("seeding record %+v (%v); the job has %d bytes", rec, err, got.Bytes)
			}
			// The seed starts in its own goroutine once the record is written (seeding.Begin), and
			// the download's session was released when Run returned: the client runs again as soon
			// as that goroutine opens its session, not at the moment process returns.
			waitFor(t, "the torrent client to run while the job seeds", 10*time.Second, dl.Running)
			// A peer gets the whole torrent, archive included, from the files that stayed.
			l := torrenttest.NewLeecher(t, sw.Torrent, "127.0.0.1:"+strconv.Itoa(dl.LocalPort()))
			if !l.Wait(30 * time.Second) {
				t.Fatalf("a peer got %d bytes of the torrent from the seeding files", l.Have())
			}
			if !bytes.Equal(l.Read(t, "Show/pack.zip"), archive) || !bytes.Equal(l.Read(t, "Show/movie.mkv"), movie) {
				t.Error("what the peer got differs from the torrent")
			}
			if live, ok := mgr.Live(j.ID); !ok || live.Size != rec.Size {
				t.Errorf("live state %+v %v", live, ok)
			}
		})
	}
}

func readFile(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(p) //nolint:gosec // test path
	if err != nil {
		t.Fatal(err)
	}
	return b
}
