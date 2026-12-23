package torrentdl

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/torrentdl/torrenttest"
)

// seedFixture downloads a torrent through Run (keeping its state) and returns what a seed needs.
type seedFixture struct {
	e     *env
	d     *Downloader
	j     job.Job
	req   Request
	raw   []byte
	files content
}

func newSeedFixture(t *testing.T, files content, selected []int) *seedFixture {
	t.Helper()
	tr := newTracker(t)
	seedDir := t.TempDir()
	raw, ih := writeTree(t, seedDir, "pack", files, 32<<10, tr.announceURL())
	sd := startSeeder(t, seedDir, raw, seedOpts{})
	tr.setPeers(sd.addr())
	e := newEnv(t)
	d := e.downloader(nil)
	j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw, InfoHash: ih.HexString(), Selected: selected})
	req := e.request(j)
	req.KeepState = true
	if _, err := d.Run(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	// The original seeder is gone: whatever a leecher gets comes from the client under test.
	tr.setPeers()
	sd.cl.Close()
	return &seedFixture{e: e, d: d, j: j, req: req, raw: raw, files: files}
}

// leech starts a leecher that downloads from the client the seed runs in.
func (f *seedFixture) leech(t *testing.T) *torrenttest.Leecher {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for f.d.LocalPort() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the torrent client did not start for the seed")
		}
		time.Sleep(10 * time.Millisecond)
	}
	return torrenttest.NewLeecher(t, f.raw, "127.0.0.1:"+strconv.Itoa(f.d.LocalPort()))
}

// startSeed runs Seed in the background and returns how to end it and read its result.
func (f *seedFixture) startSeed(t *testing.T, req SeedRequest) (stop func() SeedResult) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	var res SeedResult
	var err error
	done := make(chan struct{})
	go func() { defer close(done); res, err = f.d.Seed(ctx, req) }()
	var once sync.Once
	stop = func() SeedResult {
		once.Do(func() { cancel(); <-done })
		if err != nil && ctx.Err() == nil {
			t.Errorf("seed: %v", err)
		}
		return res
	}
	t.Cleanup(func() { stop() })
	return stop
}

// TestSeedUploads fails if a finished torrent does not upload from its files after its download ended,
// does not keep the client alive while it seeds (and stop it afterwards), counts nothing as uploaded,
// or hashes the files again when the state of the verified pieces is there to be trusted.
func TestSeedUploads(t *testing.T) {
	files := content{"a/one.bin": payload(300<<10, 11), "two.bin": payload(90<<10, 12)}
	f := newSeedFixture(t, files, nil)
	if f.d.Running() {
		t.Fatal("the client runs after the download ended")
	}
	if _, err := os.Stat(f.d.statePath(f.j.ID)); err != nil {
		t.Fatalf("the state of the verified pieces was not kept: %v", err)
	}
	base := f.d.Uploaded()
	var ticks atomic.Int32
	var lastStats atomic.Pointer[SeedStats]
	stop := f.startSeed(t, SeedRequest{JobID: f.j.ID, Dir: f.req.Dir, Uploaded: 1000, Interval: 20 * time.Millisecond,
		Tick: func(s SeedStats) bool { ticks.Add(1); lastStats.Store(&s); return false }})
	l := f.leech(t)
	if !l.Wait(20 * time.Second) {
		t.Fatalf("the leecher got %d bytes of %d from the seeding client", l.Have(), 390<<10)
	}
	if got := l.Read(t, "pack/a/one.bin"); string(got) != string(files["a/one.bin"]) {
		t.Fatal("the leecher's copy of a file differs")
	}
	if !f.d.Running() {
		t.Error("the client stopped while a torrent seeds")
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		if s := lastStats.Load(); s != nil && s.Uploaded >= 1000+390<<10 {
			if s.Size != 390<<10 {
				t.Errorf("size %d", s.Size)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the seed counted %+v as uploaded", lastStats.Load())
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got := f.d.Uploaded() - base; got < 390<<10 {
		t.Errorf("the protocol counted %d uploaded bytes", got)
	}
	res := stop()
	if res.Uploaded < 1000+390<<10 {
		t.Errorf("result %+v", res)
	}
	if f.d.Running() {
		t.Error("the client still runs after the last torrent stopped")
	}
}

// TestSeedUploadLimit fails if the upload of a seeding torrent ignores the limit of all torrents, or
// a limit that is lifted does not take effect while it seeds.
func TestSeedUploadLimit(t *testing.T) {
	data := payload(1<<20, 21)
	f := newSeedFixture(t, content{"big.bin": data}, nil)
	var limit atomic.Int64
	limit.Store(128 << 10)
	f.startSeed(t, SeedRequest{JobID: f.j.ID, Dir: f.req.Dir, Interval: 50 * time.Millisecond,
		Limits: func() Limits { n := limit.Load(); return Limits{ClientDown: n, ClientUp: n} }})
	l := f.leech(t)
	time.Sleep(2 * time.Second)
	// A burst of the limit's size, then the rate.
	if got := l.Have(); got > 128<<10*5 || got == 0 {
		t.Fatalf("after 2s at 128 KiB/s the leecher has %d bytes", got)
	}
	limit.Store(0)
	if !l.Wait(20 * time.Second) {
		t.Fatalf("lifting the limit did not speed the upload up: %d bytes", l.Have())
	}
}

// TestSeedFilesGone fails if a torrent whose files were removed seeds, or fails without saying so.
func TestSeedFilesGone(t *testing.T) {
	f := newSeedFixture(t, content{"x.bin": payload(70<<10, 31)}, nil)
	if err := os.Remove(filepath.Join(f.req.Dir, "x.bin")); err != nil {
		t.Fatal(err)
	}
	_, err := f.d.Seed(context.Background(), SeedRequest{JobID: f.j.ID, Dir: f.req.Dir})
	var fe *FailError
	if !errors.As(err, &fe) {
		t.Fatalf("got %v, want a FailError", err)
	}
	if f.d.Running() {
		t.Error("the client runs after the seed failed")
	}
}
