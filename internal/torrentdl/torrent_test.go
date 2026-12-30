package torrentdl

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	g "github.com/anacrolix/generics"
	"github.com/anacrolix/torrent/metainfo"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/torrentnet"
)

// TestTorrentDownload: a torrent file and a magnet link download from a peer found through a tracker,
// every piece is verified before it counts, and the client exists only while the job runs.
func TestTorrentDownload(t *testing.T) {
	files := content{"disc/one.bin": payload(300<<10, 1), "two.bin": payload(170<<10, 2), "three.txt": payload(9, 3)}
	tr := newTracker(t)
	seedDir := t.TempDir()
	raw, ih := writeTree(t, seedDir, "pack", files, 64<<10, tr.announceURL())
	sd := startSeeder(t, seedDir, raw, seedOpts{})
	tr.setPeers(sd.addr())

	t.Run("torrent file", func(t *testing.T) {
		e := newEnv(t)
		d := e.downloader(nil)
		j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw, InfoHash: ih.HexString()})
		if d.Running() {
			t.Fatal("the torrent client runs before any torrent job")
		}
		var sawClient, sawMeta bool
		var lastDone, total int64
		req := e.request(j)
		req.Progress = func(p Progress) {
			sawClient = sawClient || d.Running()
			sawMeta = sawMeta || p.Metadata
			if p.BytesDone < lastDone {
				t.Errorf("progress went back: %d after %d", p.BytesDone, lastDone)
			}
			lastDone, total = p.BytesDone, p.BytesTotal
		}
		var used int64
		req.Usage = func(n int64) { used += n }
		res, err := d.Run(bounded(t, 90*time.Second), req)
		if err != nil {
			t.Fatal(err)
		}
		readTree(t, req.Dir, content{"disc/one.bin": files["disc/one.bin"], "two.bin": files["two.bin"], "three.txt": files["three.txt"]})
		want := int64(300<<10 + 170<<10 + 9)
		if res.Size != want || res.Files != 3 || res.InfoHash != ih.HexString() {
			t.Fatalf("result %+v", res)
		}
		if !sawClient || !sawMeta || lastDone != want || total != want {
			t.Fatalf("progress: client %v meta %v done %d total %d", sawClient, sawMeta, lastDone, total)
		}
		if d.Bytes() < want || used < want {
			t.Fatalf("bytes counted %d, usage %d, want at least %d", d.Bytes(), used, want)
		}
		if d.Running() {
			t.Fatal("the torrent client still runs after the last torrent job")
		}
		if _, err := os.Stat(d.statePath(j.ID)); err == nil {
			t.Fatal("the state file of a finished job is kept")
		}
		src, _ := e.jobs.TorrentSource(context.Background(), j.ID)
		if len(src.Files) != 3 || src.InfoHash != ih.HexString() {
			t.Fatalf("recorded files %+v", src)
		}
		if got, _ := e.jobs.Get(context.Background(), j.ID); got.Bytes != want {
			t.Fatalf("job size %d", got.Bytes)
		}
	})

	t.Run("magnet link", func(t *testing.T) {
		e := newEnv(t)
		d := e.downloader(nil)
		magnet := "magnet:?xt=urn:btih:" + ih.HexString() + "&dn=pack&tr=" + tr.announceURL()
		j := e.newJob(job.TorrentSource{Input: job.TorrentMagnet, Magnet: magnet, InfoHash: ih.HexString()})
		req := e.request(j)
		var waited bool
		req.Progress = func(p Progress) { waited = waited || !p.Metadata }
		if _, err := d.Run(bounded(t, 90*time.Second), req); err != nil {
			t.Fatal(err)
		}
		readTree(t, req.Dir, files)
		src, _ := e.jobs.TorrentSource(context.Background(), j.ID)
		if len(src.Torrent) == 0 || len(src.Files) != 3 {
			t.Fatalf("the metainfo of a magnet link is not recorded: %d bytes, %d files", len(src.Torrent), len(src.Files))
		}
		_ = waited
	})

	t.Run("no metadata", func(t *testing.T) {
		e := newEnv(t)
		d := e.downloader(func(o *Options) { o.MetadataTimeout = 400 * time.Millisecond })
		empty := newTracker(t)
		j := e.newJob(job.TorrentSource{Input: job.TorrentMagnet, Magnet: "magnet:?xt=urn:btih:" + strings.Repeat("ab", 20) + "&tr=" + empty.announceURL()})
		_, err := d.Run(bounded(t, 90*time.Second), e.request(j))
		var fe *FailError
		if !errors.As(err, &fe) || !strings.Contains(fe.Msg, "no metadata arrived") || fe.Reason != job.ReasonDownloadFailed {
			t.Fatalf("want a clear failure, got %v", err)
		}
		if d.Running() {
			t.Fatal("the client runs after a failed job")
		}
	})

	t.Run("pieces that fail the hash never count", func(t *testing.T) {
		sd.cl.Close()
		// A seeder whose data differs from the torrent but that says every piece is good.
		badDir := t.TempDir()
		bad := content{"disc/one.bin": append([]byte(nil), files["disc/one.bin"]...), "two.bin": files["two.bin"], "three.txt": files["three.txt"]}
		bad["disc/one.bin"][5] ^= 0xff
		writeTree(t, badDir, "pack", bad, 64<<10, tr.announceURL())
		all := newCompletion()
		for i := range metainfoPieces(t, raw) {
			_ = all.Set(metainfo.PieceKey{InfoHash: ih, Index: i}, g.Some(true))
		}
		liar := startSeeder(t, badDir, raw, seedOpts{completion: all})
		tr2 := newTracker(t)
		tr2.setPeers(liar.addr())
		raw2, _ := writeTree(t, t.TempDir(), "pack", files, 64<<10, tr2.announceURL())
		e := newEnv(t)
		d := e.downloader(nil)
		j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw2})
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		var last Progress
		req := e.request(j)
		req.Progress = func(p Progress) { last = p }
		_, err := d.Run(ctx, req)
		t.Logf("liar uploaded %d, last %+v err %v", liar.uploaded(), last, err)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("a download with a corrupt piece finished: %v", err)
		}
		if last.BytesDone >= last.BytesTotal || last.Verified >= last.Pieces {
			t.Fatalf("a corrupt piece was counted: %d of %d bytes, %d of %d pieces", last.BytesDone, last.BytesTotal, last.Verified, last.Pieces)
		}
	})
}

func metainfoPieces(t *testing.T, raw []byte) []struct{} {
	t.Helper()
	mi, err := metainfo.Load(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	info, _ := mi.UnmarshalInfo()
	return make([]struct{}, info.NumPieces())
}

// TestTorrentResume: the verified pieces are checkpointed to the state directory while the job runs,
// a restart (a new downloader) fetches only what was not verified, and a missing or inconsistent
// state is a full re-check of what is on disk.
func TestTorrentResume(t *testing.T) {
	files := content{"big.bin": payload(2<<20, 7)}
	const pl = 64 << 10
	tr := newTracker(t)
	seedDir := t.TempDir()
	raw, ih := writeTree(t, seedDir, "res", files, pl, tr.announceURL())
	sd := startSeeder(t, seedDir, raw, seedOpts{upLimit: 512 << 10})
	tr.setPeers(sd.addr())
	total := int64(2 << 20)

	e := newEnv(t)
	j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw})
	req := e.request(j)
	d1 := e.downloader(nil)
	ctx, cancel := context.WithCancel(context.Background())
	// Once a quarter is verified, wait for the bounded checkpoint to write it, then stop.
	go func() {
		deadline := time.Now().Add(15 * time.Second)
		for time.Now().Before(deadline) {
			if rec, ok := readState(d1.statePath(j.ID)); ok && rec.verifiedBytes(pl, total) >= total/4 {
				cancel()
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Error("no checkpoint of the verified pieces was written within its interval")
		cancel()
	}()
	if _, err := d1.Run(ctx, req); !errors.Is(err, context.Canceled) {
		t.Fatalf("first run: %v", err)
	}
	rec, ok := readState(d1.statePath(j.ID))
	if !ok || rec.InfoHash != ih.HexString() {
		t.Fatalf("no state in the state directory: %+v", rec)
	}
	have := rec.verifiedBytes(pl, total)
	if have < total/4 || have >= total {
		t.Fatalf("checkpointed %d of %d bytes", have, total)
	}
	up1 := sd.uploaded()

	// A restart: a new downloader with the same state directory.
	d2 := e.downloader(nil)
	req2 := e.request(j)
	if _, err := d2.Run(bounded(t, 90*time.Second), req2); err != nil {
		t.Fatal(err)
	}
	readTree(t, req2.Dir, files)
	if got := d2.Bytes(); got > total-have+4*pl {
		t.Fatalf("the restart downloaded %d bytes, %d were verified before it (of %d)", got, have, total)
	}
	if up := sd.uploaded() - up1; up > total-have+4*pl {
		t.Fatalf("the seeder sent %d bytes after the restart, %d were verified before it", up, have)
	}

	// The state is gone and the data is there: a re-check completes it without any peer.
	tr.setPeers()
	sd.cl.Close()
	if _, err := os.Stat(d2.statePath(j.ID)); err == nil {
		t.Fatal("state kept after the job finished")
	}
	d3 := e.downloader(nil)
	if _, err := d3.Run(bounded(t, 90*time.Second), e.request(j)); err != nil {
		t.Fatalf("re-check of complete data without state: %v", err)
	}
	if d3.Bytes() != 0 {
		t.Fatalf("the re-check downloaded %d bytes", d3.Bytes())
	}
}

// A state that claims everything but whose files are not there is not trusted: the pieces are fetched.
func TestTorrentResumeDistrustsInconsistentState(t *testing.T) {
	files := content{"big.bin": payload(1<<20, 9)}
	const pl = 64 << 10
	tr := newTracker(t)
	seedDir := t.TempDir()
	raw, ih := writeTree(t, seedDir, "inc", files, pl, tr.announceURL())
	sd := startSeeder(t, seedDir, raw, seedOpts{})
	tr.setPeers(sd.addr())

	e := newEnv(t)
	j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw})
	d := e.downloader(nil)
	req := e.request(j)
	// A full state and a file that is only half there.
	pieces := 1 << 20 / pl
	c := newCompletion()
	c.ih = ih
	for i := 0; i < pieces; i++ {
		_ = c.Set(metainfo.PieceKey{InfoHash: ih, Index: i}, g.Some(true))
	}
	if err := os.MkdirAll(d.o.StateDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := writeRecord(d.statePath(j.ID), c.snapshot(pieces)); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(req.Dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(req.Dir, "big.bin"), files["big.bin"][:512<<10], 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Run(bounded(t, 90*time.Second), req); err != nil {
		t.Fatal(err)
	}
	readTree(t, req.Dir, files)
	if d.Bytes() < 400<<10 {
		t.Fatalf("only %d bytes were downloaded: the state was trusted", d.Bytes())
	}
}

type stateRecord struct {
	record
	ok bool
}

func (s stateRecord) verifiedBytes(pl, total int64) int64 {
	c := newCompletion()
	c.loaded = &s.record
	var n int64
	bits, _ := decodeBits(s.Complete)
	for p := 0; p < s.Pieces; p++ {
		if bits[p/8]&(1<<(p%8)) != 0 {
			n += min(pl, total-int64(p)*pl)
		}
	}
	return n
}

func readState(path string) (stateRecord, bool) {
	c := newCompletion()
	c.load(path)
	if c.loaded == nil {
		return stateRecord{}, false
	}
	return stateRecord{record: *c.loaded, ok: true}, true
}

// TestTorrentFileSelection: only the selected files are downloaded, the others are not on disk, the
// job's size is that of the selection, an unknown index is refused, and a sequential job completes.
func TestTorrentFileSelection(t *testing.T) {
	files := content{"a.bin": payload(300<<10, 11), "b.bin": payload(200<<10+17, 12), "c.bin": payload(300<<10, 13)}
	tr := newTracker(t)
	seedDir := t.TempDir()
	raw, _ := writeTree(t, seedDir, "sel", files, 64<<10, tr.announceURL())
	sd := startSeeder(t, seedDir, raw, seedOpts{})
	tr.setPeers(sd.addr())

	t.Run("selected files only", func(t *testing.T) {
		e := newEnv(t)
		d := e.downloader(nil)
		j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw, Selected: []int{0, 2}})
		req := e.request(j)
		var last Progress
		req.Progress = func(p Progress) { last = p }
		res, err := d.Run(bounded(t, 90*time.Second), req)
		if err != nil {
			t.Fatal(err)
		}
		want := int64(600 << 10)
		if res.Size != want || res.Files != 2 || last.BytesTotal != want || last.FilesTotal != 2 {
			t.Fatalf("result %+v progress %+v", res, last)
		}
		readTree(t, req.Dir, content{"a.bin": files["a.bin"], "c.bin": files["c.bin"]})
		if _, err := os.Stat(filepath.Join(req.Dir, "b.bin")); err == nil {
			t.Fatal("an unselected file is on disk")
		}
		if got, _ := e.jobs.Get(context.Background(), j.ID); got.Bytes != want {
			t.Fatalf("job size %d, want the selection's %d", got.Bytes, want)
		}
		if d.Bytes() >= want+2*(64<<10) {
			t.Fatalf("%d bytes were fetched for a selection of %d", d.Bytes(), want)
		}
	})

	t.Run("unknown file", func(t *testing.T) {
		e := newEnv(t)
		j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw, Selected: []int{0, 9}})
		_, err := e.downloader(nil).Run(bounded(t, 90*time.Second), e.request(j))
		var fe *FailError
		if !errors.As(err, &fe) || !strings.Contains(fe.Msg, "file 9") {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("sequential", func(t *testing.T) {
		e := newEnv(t)
		d := e.downloader(nil)
		j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw, Sequential: true})
		req := e.request(j)
		if _, err := d.Run(bounded(t, 90*time.Second), req); err != nil {
			t.Fatal(err)
		}
		readTree(t, req.Dir, files)
	})

	t.Run("sequential plan", func(t *testing.T) {
		done := map[int]bool{0: true, 1: true, 4: true}
		got := sequentialPlan([]int{0, 1, 2, 3, 4, 5, 6}, func(p int) bool { return done[p] }, 3)
		if len(got) != 3 || got[0] != 2 || got[1] != 3 || got[2] != 5 {
			t.Fatalf("plan %v", got)
		}
		if w := window(64 << 10); w != 256 {
			t.Fatalf("window %d", w)
		}
		if w := window(16 << 20); w != 4 {
			t.Fatalf("window %d", w)
		}
	})
}

// TestTorrentLimits: the torrent limits slow a download down, the limit of all torrents and the limit
// of the job both apply, and the upload limit is the client's.
// TestTorrentLimitsHoldFromTheFirstByte: the limits of a job are applied before the torrent can
// receive anything, not at the first tick of the download loop. The loop's first tick comes after the
// files were selected, so a download that is fast (a seeder on the same host) could receive the
// first part of the file, or all of it, without a limit; on a slow, busy machine
// TestTorrentLimits/this_job saw a 384 KiB download limited to 128 KiB/s finish in 518 ms. Here the
// first read of the limits takes a second, which is the time a busy machine can take between the
// selection of the files and the first tick: nothing may arrive in it.
// Fails if the limits are first applied once the files are selected.
func TestTorrentLimitsHoldFromTheFirstByte(t *testing.T) {
	files := content{"l.bin": payload(384<<10, 21)}
	tr := newTracker(t)
	seedDir := t.TempDir()
	raw, _ := writeTree(t, seedDir, "lim", files, 32<<10, tr.announceURL())
	sd := startSeeder(t, seedDir, raw, seedOpts{})
	tr.setPeers(sd.addr())
	e := newEnv(t)
	d := e.downloader(nil)
	j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw})
	req := e.request(j)
	var first sync.Once
	req.Limits = func() Limits {
		first.Do(func() { time.Sleep(time.Second) })
		return Limits{Down: 128 << 10}
	}
	start := time.Now()
	if _, err := d.Run(bounded(t, 90*time.Second), req); err != nil {
		t.Fatal(err)
	}
	// 1 s of waiting for the limits, then (384-128) KiB at 128 KiB/s: about 3 s. Unlimited during the wait
	// it would be about 1 s.
	if el := time.Since(start); el < 2*time.Second {
		t.Fatalf("a 384 KiB download limited to 128 KiB/s took %s: the limit was not in force from the first byte", el)
	}
}

func TestTorrentLimits(t *testing.T) {
	files := content{"l.bin": payload(384<<10, 21)}
	tr := newTracker(t)
	seedDir := t.TempDir()
	raw, _ := writeTree(t, seedDir, "lim", files, 32<<10, tr.announceURL())
	sd := startSeeder(t, seedDir, raw, seedOpts{})
	tr.setPeers(sd.addr())
	timed := func(t *testing.T, l Limits) (time.Duration, *Downloader) {
		e := newEnv(t)
		d := e.downloader(nil)
		j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw})
		req := e.request(j)
		req.Limits = func() Limits { return l }
		start := time.Now()
		if _, err := d.Run(bounded(t, 90*time.Second), req); err != nil {
			t.Fatal(err)
		}
		readTree(t, req.Dir, files)
		if d.Bytes() < 384<<10 {
			t.Fatalf("bytes counted %d", d.Bytes())
		}
		return time.Since(start), d
	}
	free, _ := timed(t, Limits{})
	t.Run("all torrents", func(t *testing.T) {
		el, _ := timed(t, Limits{ClientDown: 128 << 10, ClientUp: 64 << 10})
		if el < 1500*time.Millisecond || el < free {
			t.Fatalf("limited to 128 KiB/s a 384 KiB download took %s (unlimited %s)", el, free)
		}
	})
	t.Run("this job", func(t *testing.T) {
		el, _ := timed(t, Limits{Down: 128 << 10})
		if el < 1500*time.Millisecond || el < free {
			t.Fatalf("limited to 128 KiB/s a 384 KiB download took %s (unlimited %s)", el, free)
		}
	})
	t.Run("upload limit", func(t *testing.T) {
		e := newEnv(t)
		d := e.downloader(nil)
		j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw})
		req := e.request(j)
		req.Limits = func() Limits { return Limits{ClientUp: 77 << 10} }
		var up float64
		req.Progress = func(Progress) {
			d.mu.Lock()
			if d.up != nil {
				up = float64(d.up.Limit())
			}
			d.mu.Unlock()
		}
		if _, err := d.Run(bounded(t, 90*time.Second), req); err != nil {
			t.Fatal(err)
		}
		if up != 77<<10 {
			t.Fatalf("the upload limiter was %v bytes/s, want %d", up, 77<<10)
		}
	})
}

func decodeBits(s string) ([]byte, error) { return base64Decode(s) }

// TestTorrentClientConfig: what the torrent client is allowed to do. DHT, peer exchange and the
// encrypted peer protocol are on; port mapping, web seeds, WebTorrent and local discovery are off; the
// library gets no storage of its own that would keep a database; the listening port, the bind address
// and the tracker dialer and proxy come from the options.
func TestTorrentClientConfig(t *testing.T) {
	refused := false
	d := New(Options{
		StateDir:   t.TempDir(),
		ListenPort: func() int { return 50123 },
		Network: Network{
			ListenHost: func(string) string { return "192.0.2.1" },
			Control:    func(context.Context, string, string, syscall.RawConn) error { refused = true; return errors.New("no") },
		},
	})
	cfg := d.config(torrentnet.Route{Mode: torrentnet.Direct})
	if cfg.NoDHT || cfg.DisablePEX || !cfg.HeaderObfuscationPolicy.Preferred || cfg.CryptoProvides == 0 {
		t.Errorf("DHT, peer exchange or encryption is off: %+v", cfg.HeaderObfuscationPolicy)
	}
	if !cfg.NoDefaultPortForwarding || !cfg.DisableWebseeds || !cfg.DisableWebtorrent || cfg.LocalServiceDiscovery != nil {
		t.Error("port mapping, web seeds, WebTorrent or local discovery is on")
	}
	if !cfg.Seed {
		t.Error("the client does not upload finished torrents: it must, for the ones Gonzo seeds (GONZBD-229)")
	}
	if cfg.ListenPort != 50123 || cfg.ListenHost("tcp") != "192.0.2.1" {
		t.Errorf("listen %q:%d", cfg.ListenHost("tcp"), cfg.ListenPort)
	}
	if _, err := cfg.TrackerDialContext(context.Background(), "tcp", "127.0.0.1:1"); err == nil || !refused {
		t.Error("trackers are not dialed under the configured address policy")
	}
	// The library opens no connection while the download limiter has no tokens, so an unlimited one needs
	// a burst: without it a magnet link never found a peer to ask for its metadata.
	if cfg.DownloadRateLimiter.Tokens() <= 0 || cfg.UploadRateLimiter.Tokens() <= 0 {
		t.Error("an unlimited limiter has no tokens")
	}
	if cfg.DefaultStorage == nil || cfg.DownloadRateLimiter == nil || cfg.UploadRateLimiter == nil {
		t.Error("no default storage or limiter")
	}
	if New(Options{StateDir: t.TempDir(), NoDHT: true}).config(torrentnet.Route{}).NoDHT != true {
		t.Error("NoDHT is ignored")
	}
}

// TestTorrentSweep: at start-up the state of a job that is over is removed and that of one that is
// still active stays; so does a half-written state.
func TestTorrentSweep(t *testing.T) {
	d := New(Options{StateDir: t.TempDir()})
	for _, n := range []string{"keep.pieces", "gone.pieces", ".pieces-123", "other.txt"} {
		if err := os.WriteFile(filepath.Join(d.o.StateDir, n), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	d.Sweep(func(id string) bool { return id == "keep" })
	ents, _ := os.ReadDir(d.o.StateDir)
	var left []string
	for _, e := range ents {
		left = append(left, e.Name())
	}
	if len(left) != 2 || left[0] != "keep.pieces" || left[1] != "other.txt" {
		t.Fatalf("left %v", left)
	}
	if err := d.Forget("keep"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(d.statePath("keep")); err == nil {
		t.Fatal("Forget kept the state")
	}
}
