package torrentdl

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/torrentdl/torrenttest"
	"github.com/piwi3910/gonzo/internal/torrentnet"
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

func newSeedFixture(t *testing.T, files content, selected []int, tweak ...func(*Options)) *seedFixture {
	t.Helper()
	tr := newTracker(t)
	seedDir := t.TempDir()
	raw, ih := writeTree(t, seedDir, "pack", files, 32<<10, tr.announceURL())
	sd := startSeeder(t, seedDir, raw, seedOpts{})
	tr.setPeers(sd.addr())
	e := newEnv(t)
	var tw func(*Options)
	if len(tweak) > 0 {
		tw = tweak[0]
	}
	d := e.downloader(tw)
	j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw, InfoHash: ih.HexString(), Selected: selected})
	req := e.request(j)
	req.KeepState = true
	if _, err := d.Run(bounded(t, 90*time.Second), req); err != nil {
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

// TestSeedKillSwitch fails if a torrent that seeds uploads over any route while the network path is
// down (the kill switch closes the client and so ends the upload), if it does not resume by itself with
// a client of its own when the path is back, or if a change of the route (the client is made again) ends
// the seeding instead of continuing it (GONZBD-230 with GONZBD-229).
func TestSeedKillSwitch(t *testing.T) {
	data := payload(512<<10, 41)
	path := newFakePath(torrentnet.Route{Mode: torrentnet.Interface, Iface: "vpn0", IPv4: net.ParseIP("127.0.0.1").To4()})
	f := newSeedFixture(t, content{"big.bin": data}, nil, func(o *Options) { o.Path = path; o.PollInterval = 20 * time.Millisecond })
	var ticks atomic.Int32
	f.startSeed(t, SeedRequest{JobID: f.j.ID, Dir: f.req.Dir, Interval: 20 * time.Millisecond,
		Tick: func(SeedStats) bool { ticks.Add(1); return false }})
	waitFor := func(what string, cond func() bool) {
		t.Helper()
		deadline := time.Now().Add(20 * time.Second)
		for !cond() {
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s", what)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	waitFor("the client", f.d.Running)
	first := f.leech(t)
	if !first.Wait(20 * time.Second) {
		t.Fatalf("with the path up the peer got %d bytes", first.Have())
	}

	// The path goes down: the client closes, nothing listens and nothing uploads.
	oldPort := f.d.LocalPort()
	path.setDown("interface vpn0 is down")
	waitFor("the client to close", func() bool { return !f.d.Running() })
	// The seed books what was sent before the close just after it; wait for that, then nothing may change.
	time.Sleep(300 * time.Millisecond)
	sent := f.d.Uploaded()
	late := torrenttest.NewLeecher(t, f.raw, "127.0.0.1:"+strconv.Itoa(oldPort))
	time.Sleep(600 * time.Millisecond)
	if late.Have() != 0 || f.d.Uploaded() != sent || f.d.Running() {
		t.Fatalf("with the path down a peer got %d bytes, uploaded %d -> %d, running %v", late.Have(), sent, f.d.Uploaded(), f.d.Running())
	}

	// The path is back: the seeding resumes by itself, in a new client.
	path.setDown("")
	waitFor("the client to come back", f.d.Running)
	again := f.leech(t)
	if !again.Wait(20 * time.Second) {
		t.Fatalf("after the path came back the peer got %d bytes", again.Have())
	}

	// A change of the route restarts the client; the seeding goes on in the new one.
	path.setRoute(torrentnet.Route{Mode: torrentnet.Interface, Iface: "vpn1", IPv4: net.ParseIP("127.0.0.1").To4()})
	deadline := time.Now().Add(10 * time.Second)
	var third *torrenttest.Leecher
	for third == nil || !third.Wait(2*time.Second) {
		if time.Now().After(deadline) {
			t.Fatal("after the route changed the torrent no longer seeds")
		}
		if f.d.Running() {
			third = torrenttest.NewLeecher(t, f.raw, "127.0.0.1:"+strconv.Itoa(f.d.LocalPort()))
		}
	}
}
