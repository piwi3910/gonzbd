package torrentdl

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/torrentmeta"
	"github.com/piwi3910/gonzo/internal/torrentnet"
)

// startRun runs the job in the background; the returned stop ends it and returns its error.
func startRun(t *testing.T, d *Downloader, req Request) (stop func() error) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { _, err := d.Run(ctx, req); done <- err }()
	t.Cleanup(func() { cancel(); <-done }) //nolint:errcheck // the run's error is the test's business, not the cleanup's
	return func() error {
		cancel()
		select {
		case err := <-done:
			done <- err
			return err
		case <-time.After(20 * time.Second):
			t.Fatal("the run did not end within 20s after it was cancelled")
			return nil
		}
	}
}

// tracker returns the entry of the listing for the address (redacted form), or false.
func findTracker(list []Tracker, url string) (Tracker, bool) {
	for _, tr := range list {
		if tr.URL == torrentmeta.Redact(url) {
			return tr, true
		}
	}
	return Tracker{}, false
}

func trackerIs(t *testing.T, d *Downloader, id, url string, want TrackerStatus) func() bool {
	return func() bool {
		list, err := d.Trackers(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		tr, ok := findTracker(list, url)
		return ok && tr.Status == want
	}
}

// TestTorrentTrackerEdit: the tracker list of a running torrent can be changed: a tracker added is asked
// for peers at once, an edited one replaces the old address, a removed one is gone, a re-announce asks
// again, a bad address is refused and changes nothing, the list is what the job keeps and the next run
// starts with it, and the listing says what became of each tracker.
func TestTorrentTrackerEdit(t *testing.T) {
	files := content{"big.bin": payload(1<<20, 21)}
	trA, trB, trC := newTracker(t), newTracker(t), newTracker(t)
	seedDir := t.TempDir()
	raw, ih := writeTree(t, seedDir, "trk", files, 64<<10, trA.announceURL())
	sd := startSeeder(t, seedDir, raw, seedOpts{upLimit: 32 << 10, quiet: true})
	for _, tr := range []*tracker{trA, trB, trC} {
		tr.setPeers(sd.addr())
	}
	ctx := bounded(t, 90*time.Second)
	e := newEnv(t)
	d := e.downloader(nil)
	j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw, InfoHash: ih.HexString()})
	stop := startRun(t, d, e.request(j))

	waitUntil(t, ctx, "the torrent's own tracker to work", trackerIs(t, d, j.ID, trA.announceURL(), TrackerWorking))
	list, _ := d.Trackers(ctx, j.ID)
	if a, _ := findTracker(list, trA.announceURL()); a.Tier != 0 || a.Peers < 1 || a.ID == "" || a.Seeds != 1 || a.Leeches != 0 {
		t.Fatalf("tracker A: %+v (the test tracker answers one seeder, no leecher and the seeder as the peer)", a)
	}

	add := func(url string) error {
		return d.EditTrackers(ctx, j.ID, func(t torrentmeta.Tiers) (torrentmeta.Tiers, error) { return t.Add(url, 0) })
	}
	if err := add(trB.announceURL()); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, ctx, "the added tracker to be asked", func() bool { return trB.announces() >= 1 })
	waitUntil(t, ctx, "the added tracker to work", trackerIs(t, d, j.ID, trB.announceURL(), TrackerWorking))

	before := trB.announces()
	if !d.Reannounce(j.ID) {
		t.Fatal("a running torrent cannot be re-announced")
	}
	// The seeder is slow enough that no announce of the torrent's own is due: this one is the user's.
	soon, cancelSoon := context.WithTimeout(ctx, 5*time.Second)
	defer cancelSoon()
	waitUntil(t, soon, "the re-announce to reach the tracker", func() bool { return trB.announces() > before })

	if err := d.EditTrackers(ctx, j.ID, func(t torrentmeta.Tiers) (torrentmeta.Tiers, error) {
		return t.Edit(trB.announceURL(), trC.announceURL())
	}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, ctx, "the edited address to be asked", func() bool { return trC.announces() >= 1 })
	list, _ = d.Trackers(ctx, j.ID)
	if _, ok := findTracker(list, trB.announceURL()); ok || len(list) != 2 {
		t.Fatalf("the old address is still listed: %+v", list)
	}

	if err := add("ftp://tracker.example/announce"); !errors.Is(err, torrentmeta.ErrTrackerInvalid) {
		t.Fatalf("a bad address: %v", err)
	}
	if err := d.EditTrackers(ctx, j.ID, func(t torrentmeta.Tiers) (torrentmeta.Tiers, error) { return t.Remove(trA.announceURL()) }); err != nil {
		t.Fatal(err)
	}
	list, _ = d.Trackers(ctx, j.ID)
	if len(list) != 1 || list[0].URL != torrentmeta.Redact(trC.announceURL()) {
		t.Fatalf("after the removal: %+v", list)
	}
	src, err := e.jobs.TorrentSource(ctx, j.ID)
	if err != nil || len(src.Trackers) != 1 || len(src.Trackers[0]) != 1 || src.Trackers[0][0] != trC.announceURL() {
		t.Fatalf("what the job keeps: %+v %v", src.Trackers, err)
	}

	// The next run (a restart) starts with the list the user made, not the one the torrent names.
	if err := stop(); !errors.Is(err, context.Canceled) {
		t.Fatalf("first run: %v", err)
	}
	trC.mu.Lock()
	trC.remotes = nil
	trC.mu.Unlock()
	d2 := e.downloader(nil)
	startRun(t, d2, e.request(j))
	waitUntil(t, ctx, "the saved tracker to be asked after the restart", func() bool { return trC.announces() >= 1 })
	list, _ = d2.Trackers(ctx, j.ID)
	if len(list) != 1 || list[0].URL != torrentmeta.Redact(trC.announceURL()) {
		t.Fatalf("after the restart: %+v", list)
	}
}

// TestTorrentTrackerStatus: an unreachable tracker is listed with its error, the passkey of a private
// tracker is in neither the address nor the message, and the list of a job that does not run comes from
// what the job keeps.
func TestTorrentTrackerStatus(t *testing.T) {
	const pk = "0123456789abcdef0123456789abcdef"
	files := content{"big.bin": payload(256<<10, 22)}
	tr := newTracker(t)
	seedDir := t.TempDir()
	raw, ih := writeTree(t, seedDir, "trk", files, 64<<10, tr.announceURL())
	sd := startSeeder(t, seedDir, raw, seedOpts{upLimit: 32 << 10, quiet: true})
	tr.setPeers(sd.addr())
	ctx := bounded(t, 60*time.Second)
	e := newEnv(t)
	d := e.downloader(nil)
	dead := "http://127.0.0.1:1/" + pk + "/announce?passkey=" + pk
	j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw, InfoHash: ih.HexString(), Trackers: [][]string{{tr.announceURL()}, {dead}}})

	list, err := d.Trackers(ctx, j.ID)
	if err != nil || len(list) != 2 || list[1].Tier != 1 || list[1].Status != TrackerNotContacted || strings.Contains(list[1].URL, pk) {
		t.Fatalf("a job that does not run: %+v %v", list, err)
	}
	startRun(t, d, e.request(j))
	waitUntil(t, ctx, "the dead tracker to fail", trackerIs(t, d, j.ID, dead, TrackerError))
	list, _ = d.Trackers(ctx, j.ID)
	for _, tk := range list {
		if strings.Contains(tk.URL, pk) || strings.Contains(tk.Message, pk) {
			t.Fatalf("a passkey is shown: %+v", tk)
		}
	}
	if tk, _ := findTracker(list, dead); tk.Message == "" {
		t.Fatalf("an error without a message: %+v", tk)
	}
}

// TestTorrentPerTaskLimits: a torrent's own upload limit and maximum of peers are applied live and are
// never above the limits of the client (the protocol's, which the global limit is part of), the download
// is held to the lowest of the limits the job is under, and removing the limits puts the client's back.
func TestTorrentPerTaskLimits(t *testing.T) {
	t.Run("the lowest limit wins", func(t *testing.T) {
		for _, c := range []struct {
			l        Limits
			up       int64
			peers    int
			wantDown int64
			wantUp   int64
			wantPeer int
		}{
			{Limits{}, 0, 0, 0, 0, 50},
			{Limits{Down: 300, ClientDown: 500, ClientUp: 200}, 300, 7, 300, 200, 7},
			{Limits{Down: 900, ClientDown: 500, ClientUp: 200}, 100, 0, 500, 100, 50},
			{Limits{Down: 0, ClientDown: 0, ClientUp: 0}, 100, 3, 0, 100, 3},
			{Limits{Down: 0, ClientDown: 400, ClientUp: 0}, 0, 0, 400, 0, 50},
		} {
			got := effectiveLimits(c.l, c.up, c.peers, 50)
			if got.Down != c.wantDown || got.Up != c.wantUp || got.Peers != c.wantPeer {
				t.Errorf("effectiveLimits(%+v, up %d, peers %d) = %+v", c.l, c.up, c.peers, got)
			}
		}
	})

	files := content{"big.bin": payload(1<<20, 23)}
	tr := newTracker(t)
	seedDir := t.TempDir()
	raw, ih := writeTree(t, seedDir, "lim", files, 64<<10, tr.announceURL())
	sd := startSeeder(t, seedDir, raw, seedOpts{upLimit: 64 << 10, quiet: true})
	tr.setPeers(sd.addr())

	t.Run("applied live and kept under the client's", func(t *testing.T) {
		ctx := bounded(t, 60*time.Second)
		e := newEnv(t)
		d := e.downloader(nil)
		j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw, InfoHash: ih.HexString(), UpLimit: 300 << 10, MaxPeers: 9})
		req := e.request(j)
		req.Limits = func() Limits { return Limits{ClientDown: 900 << 10, ClientUp: 200 << 10} }
		startRun(t, d, req)
		applied := func() Applied { a, _ := d.Applied(j.ID); return a }
		waitUntil(t, ctx, "the limits the job kept", func() bool {
			a := applied()
			return a.Up == 200<<10 && a.Peers == 9 && a.Down == 900<<10
		})
		if err := d.SetJobLimits(ctx, j.ID, 100<<10, 3); err != nil {
			t.Fatal(err)
		}
		waitUntil(t, ctx, "a lower upload limit and fewer peers", func() bool { a := applied(); return a.Up == 100<<10 && a.Peers == 3 })
		if err := d.SetJobLimits(ctx, j.ID, 0, 0); err != nil {
			t.Fatal(err)
		}
		waitUntil(t, ctx, "the client's limit back", func() bool { a := applied(); return a.Up == 200<<10 && a.Peers == 50 })
		src, _ := e.jobs.TorrentSource(ctx, j.ID)
		if src.UpLimit != 0 || src.MaxPeers != 0 {
			t.Fatalf("what the job keeps: %+v", src)
		}
		if err := d.SetJobLimits(ctx, j.ID, -1, 0); err == nil {
			t.Fatal("a negative limit was accepted")
		}
		if err := d.SetJobLimits(ctx, j.ID, 0, 100000); err == nil {
			t.Fatal("an absurd number of peers was accepted")
		}
	})

	t.Run("the download is held to the limit", func(t *testing.T) {
		// A seeder without a limit: the time is the limit's.
		fast := t.TempDir()
		trF := newTracker(t)
		rawF, ihF := writeTree(t, fast, "lim", files, 64<<10, trF.announceURL())
		sdF := startSeeder(t, fast, rawF, seedOpts{quiet: true})
		trF.setPeers(sdF.addr())
		e := newEnv(t)
		d := e.downloader(nil)
		j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: rawF, InfoHash: ihF.HexString()})
		req := e.request(j)
		req.Limits = func() Limits { return Limits{Down: 200 << 10, ClientDown: 5 << 20} }
		start := time.Now()
		if _, err := d.Run(bounded(t, 60*time.Second), req); err != nil {
			t.Fatal(err)
		}
		// 1 MiB at 200 KiB/s after a burst of 200 KiB takes four seconds; unlimited it takes well under one.
		if took := time.Since(start); took < 2*time.Second {
			t.Fatalf("1 MiB came in %s under a limit of 200 KiB/s", took)
		}
	})
}

// TestTorrentFilePriority: a file has a priority (skip, low, normal, high) that can change while the
// torrent downloads; the pieces of a file with a higher priority are requested first, a skipped file is
// not downloaded and leaves the selection, and the choice is what the job keeps.
func TestTorrentFilePriority(t *testing.T) {
	const pl = 64 << 10
	files := content{"a.bin": payload(8*pl, 31), "b.bin": payload(8*pl, 32)}
	pieceFile := func(p int) string {
		if p < 8 {
			return "a"
		}
		return "b"
	}

	t.Run("higher priority is requested first", func(t *testing.T) {
		tr := newTracker(t)
		seedDir := t.TempDir()
		raw, ih := writeTree(t, seedDir, "pri", files, pl, tr.announceURL())
		reqs := &requestLog{}
		sd := startSeeder(t, seedDir, raw, seedOpts{requests: reqs})
		tr.setPeers(sd.addr())
		e := newEnv(t)
		d := e.downloader(nil)
		// a is low and b high: b is asked for first although a comes first in the torrent.
		j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw, InfoHash: ih.HexString(), Priorities: map[int]string{0: job.FilePrioLow, 1: job.FilePrioHigh}})
		if _, err := d.Run(bounded(t, 60*time.Second), e.request(j)); err != nil {
			t.Fatal(err)
		}
		firstA, lastB := -1, -1
		seen := map[int]bool{}
		for i, p := range reqs.snapshot() {
			if seen[p] {
				continue
			}
			seen[p] = true
			if pieceFile(p) == "a" && firstA < 0 {
				firstA = i
			}
			if pieceFile(p) == "b" {
				lastB = i
			}
		}
		if firstA < 0 || lastB < 0 || lastB > firstA {
			t.Fatalf("the pieces of the high priority file were not all requested before those of the low one: first a at %d, last b at %d (%v)", firstA, lastB, reqs.snapshot())
		}
	})

	t.Run("changed while it downloads", func(t *testing.T) {
		big := content{"a.bin": payload(48*pl, 33), "b.bin": payload(48*pl, 34), "c.bin": payload(48*pl, 35)}
		tr := newTracker(t)
		seedDir := t.TempDir()
		raw, ih := writeTree(t, seedDir, "pri", big, pl, tr.announceURL())
		reqs := &requestLog{}
		// TCP only: a uTP connection over loopback on a loaded runner can sit in its retransmit back-off for
		// far longer than this test waits (see TestTorrentKillSwitch), and nothing here is about uTP.
		sd := startSeeder(t, seedDir, raw, seedOpts{upLimit: 768 << 10, requests: reqs, transport: "tcp"})
		tr.setPeers(sd.addr())
		ctx := bounded(t, 90*time.Second)
		e := newEnv(t)
		d := e.downloader(nil)
		j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw, InfoHash: ih.HexString()})
		req := e.request(j)
		var last Progress
		var res Result
		done := make(chan error, 1)
		var mu = make(chan struct{}, 1)
		mu <- struct{}{}
		req.Progress = func(p Progress) { <-mu; last = p; mu <- struct{}{} }
		ended := make(chan struct{})
		go func() { var err error; res, err = d.Run(ctx, req); done <- err; close(ended) }()
		// A wait that gives up says where the download stood: whether the two clients ever met, and what moved.
		defer func() {
			if t.Failed() {
				ls, ok := d.LiveStats(j.ID)
				t.Logf("live %+v (running %v), the seeder's torrent %+v, %d announces", ls, ok, sd.t.Stats().ConnStats, tr.announces())
			}
		}()
		// Run returns only when the download is over, which is after these waits: if it has returned, what
		// they wait for will never come (FileProgress is empty once the job is not running).
		wait := func(what string, cond func() bool) {
			t.Helper()
			waitUntil(t, ctx, what, func() bool {
				select {
				case <-ended:
					t.Fatalf("the run ended while the test waited for %s", what)
				default:
				}
				return cond()
			})
		}
		wait("the download to be under way", func() bool { return d.FileProgress(j.ID)[0] > 4*pl })
		// The live numbers of the running torrent: its seeder is a peer and the map covers the wanted pieces.
		wait("the live numbers", func() bool { ls, ok := d.LiveStats(j.ID); return ok && ls.Peers > 0 && ls.PiecesDone > 0 })
		if ls, _ := d.LiveStats(j.ID); ls.Pieces != 144 || len(ls.Map) == 0 || ls.Map[0] < 0 || ls.Downloaded <= 0 {
			t.Fatalf("live %+v", ls)
		}
		cut := len(reqs.snapshot())
		known := map[int]bool{}
		for _, p := range reqs.snapshot() {
			known[p] = true
		}
		// c becomes high, b is skipped.
		if err := d.SetFilePriorities(ctx, j.ID, map[int]FilePriority{2: PrioHigh, 1: PrioSkip}); err != nil {
			t.Fatal(err)
		}
		// Requests the client sent before the change are still on their way to the seeder (the library keeps
		// a window of them in flight, which the seeder reads after the change). They come first on the one
		// connection, so the first piece of c marks the first pick made after the change, and from there
		// on every new pick must be a piece of c: it is the high priority file, and a and b are not.
		isC := func(p int) bool { return p >= 96 && p < 144 }
		fresh := func() []int {
			var out []int
			seen := map[int]bool{}
			for _, p := range reqs.snapshot()[cut:] {
				if !known[p] && !seen[p] {
					seen[p] = true
					out = append(out, p)
				}
			}
			return out
		}
		const picks = 8
		afterC := func() []int {
			f := fresh()
			for i, p := range f {
				if isC(p) {
					return f[i:]
				}
			}
			return nil
		}
		waitUntil(t, ctx, "the picks made after the change", func() bool { return len(afterC()) >= picks })
		for _, p := range afterC()[:picks] {
			if !isC(p) {
				t.Fatalf("a piece of a or b (%d) was picked after the first piece of c: %v", p, afterC())
			}
		}
		src, _ := e.jobs.TorrentSource(ctx, j.ID)
		if len(src.Selected) != 2 || src.Selected[0] != 0 || src.Selected[1] != 2 || src.Priorities[2] != job.FilePrioHigh || len(src.Priorities) != 1 {
			t.Fatalf("what the job keeps: selected %v priorities %v", src.Selected, src.Priorities)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		<-mu
		defer func() { mu <- struct{}{} }()
		if res.Files != 2 || res.Size != int64(96*pl) || last.BytesTotal != int64(96*pl) {
			t.Fatalf("result %+v, progress %+v: the skipped file is still counted", res, last)
		}
		if got, _ := e.jobs.Get(ctx, j.ID); got.Bytes != int64(96*pl) {
			t.Fatalf("job size %d", got.Bytes)
		}
	})

	t.Run("refusals", func(t *testing.T) {
		tr := newTracker(t)
		seedDir := t.TempDir()
		raw, ih := writeTree(t, seedDir, "pri", files, pl, tr.announceURL())
		ctx := bounded(t, 30*time.Second)
		e := newEnv(t)
		d := e.downloader(nil)
		src := job.TorrentSource{Input: job.TorrentFile, Torrent: raw, InfoHash: ih.HexString(), Files: []job.TorrentFileInfo{{Index: 0, Path: "pri/a.bin", Size: 8 * pl}, {Index: 1, Path: "pri/b.bin", Size: 8 * pl}}}
		j := e.newJob(src)
		// A job that does not run: the choice is recorded, nothing else.
		if err := d.SetFilePriorities(ctx, j.ID, map[int]FilePriority{0: PrioSkip}); err != nil {
			t.Fatal(err)
		}
		got, _ := e.jobs.TorrentSource(ctx, j.ID)
		if len(got.Selected) != 1 || got.Selected[0] != 1 {
			t.Fatalf("selected %v", got.Selected)
		}
		if err := d.SetFilePriorities(ctx, j.ID, map[int]FilePriority{1: PrioSkip}); !errors.Is(err, ErrAllSkipped) {
			t.Fatalf("skipping every file: %v", err)
		}
		if err := d.SetFilePriorities(ctx, j.ID, map[int]FilePriority{7: PrioHigh}); !errors.Is(err, ErrNoSuchFile) {
			t.Fatalf("a file that is not there: %v", err)
		}
		if err := d.SetFilePriorities(ctx, j.ID, map[int]FilePriority{0: "urgent"}); !errors.Is(err, ErrNoSuchPriority) {
			t.Fatalf("a priority that is not one: %v", err)
		}
		// Back to normal brings the file back into the selection.
		if err := d.SetFilePriorities(ctx, j.ID, map[int]FilePriority{0: PrioNormal}); err != nil {
			t.Fatal(err)
		}
		got, _ = e.jobs.TorrentSource(ctx, j.ID)
		if len(got.Selected) != 2 || len(got.Priorities) != 0 {
			t.Fatalf("selected %v priorities %v", got.Selected, got.Priorities)
		}
		// A magnet link before its metadata: the files are not known.
		m := e.newJob(job.TorrentSource{Input: job.TorrentMagnet, Magnet: "magnet:?xt=urn:btih:" + ih.HexString()})
		if err := d.SetFilePriorities(ctx, m.ID, map[int]FilePriority{0: PrioHigh}); !errors.Is(err, ErrFilesUnknown) {
			t.Fatalf("before the metadata: %v", err)
		}
	})
}

// TestTorrentTrackerEditOverSocks5: a tracker added to a running torrent on the SOCKS5 route is asked
// through the proxy (the edit opens no other way out), and a UDP tracker, which the proxy cannot carry, is
// listed as one that cannot be reached instead of as one nobody asked yet.
func TestTorrentTrackerEditOverSocks5(t *testing.T) {
	files := content{"big.bin": payload(512<<10, 24)}
	trA, trB := newTracker(t), newTracker(t)
	seedDir := t.TempDir()
	raw, ih := writeTree(t, seedDir, "trk", files, 64<<10, trA.announceURL())
	sd := startSeeder(t, seedDir, raw, seedOpts{upLimit: 32 << 10, quiet: true})
	trA.setPeers(sd.addr())
	trB.setPeers(sd.addr())
	proxy := startSocks(t, "gonz", "secret")
	ctx := bounded(t, 60*time.Second)
	e := newEnv(t)
	d := e.downloader(func(o *Options) {
		o.Path = newFakePath(torrentnet.Route{Mode: torrentnet.SOCKS5, Proxy: proxy.url()})
		o.PollInterval = 20 * time.Millisecond
	})
	j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw, InfoHash: ih.HexString()})
	startRun(t, d, e.request(j))
	waitUntil(t, ctx, "the torrent's tracker to work through the proxy", trackerIs(t, d, j.ID, trA.announceURL(), TrackerWorking))
	udp := "udp://127.0.0.1:1/announce"
	for _, u := range []string{trB.announceURL(), udp} {
		if err := d.EditTrackers(ctx, j.ID, func(t torrentmeta.Tiers) (torrentmeta.Tiers, error) { return t.Add(u, 0) }); err != nil {
			t.Fatal(err)
		}
	}
	waitUntil(t, ctx, "the added tracker to work", trackerIs(t, d, j.ID, trB.announceURL(), TrackerWorking))
	targets, _ := proxy.seen()
	if !contains(targets, strings.TrimPrefix(trB.URL, "http://")) {
		t.Errorf("the proxy was not asked for the added tracker: %v", targets)
	}
	waitUntil(t, ctx, "the UDP tracker to be listed as unreachable", trackerIs(t, d, j.ID, udp, TrackerError))
	list, _ := d.Trackers(ctx, j.ID)
	if tk, _ := findTracker(list, udp); !strings.Contains(tk.Message, "SOCKS5") {
		t.Errorf("the UDP tracker: %+v", tk)
	}
}
