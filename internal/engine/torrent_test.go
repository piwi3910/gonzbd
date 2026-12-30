package engine

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/anacrolix/torrent"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/torrentdl"
	"github.com/piwi3910/gonzo/internal/torrentdl/torrenttest"
	"github.com/piwi3910/gonzo/internal/torrentnet"
)

func (v *env) torrentDownloader(mod func(*torrentdl.Options)) *torrentdl.Downloader {
	o := torrentdl.Options{
		Jobs: v.repo, StateDir: filepath.Join(filepath.Dir(v.inc), "state", "torrent"), NoDHT: true, MetadataTimeout: 10 * time.Second,
		Network: torrentdl.Network{ListenHost: func(string) string { return "127.0.0.1" }},
	}
	if mod != nil {
		mod(&o)
	}
	d := torrentdl.New(o)
	v.t.Cleanup(d.Close)
	return d
}

func (v *env) submitTorrent(name string, src job.TorrentSource) job.Job {
	v.t.Helper()
	js, err := v.repo.SubmitBatch(context.Background(), []job.NewJob{{Name: name, Kind: job.KindTorrent, Torrent: &src}})
	if err != nil {
		v.t.Fatal(err)
	}
	return js[0]
}

// TestTorrentJobThroughTheEngine fails if a job of kind torrent does not run to completion through the
// engine's queue, is not published like any other job (a folder of the files the user selected, nothing
// of the files left out), shows no progress in the engine's events, or leaves its client running.
func TestTorrentJobThroughTheEngine(t *testing.T) {
	v := newEnv(t)
	files := map[string][]byte{"Season 1/ep1.mkv": remoteData(200_000, 41), "Season 1/ep2.mkv": remoteData(150_000, 42), "extra.nfo": []byte("nfo")}
	sw := torrenttest.New(t, "Show", files, 32<<10)
	dl := v.torrentDownloader(func(o *torrentdl.Options) { o.Client = func(c *torrent.ClientConfig) { c.DisableIPv6 = true } })
	// Magnet links are not used here: the selection is of a .torrent file.
	j := v.submitTorrent("The Show", job.TorrentSource{Input: job.TorrentFile, Torrent: sw.Torrent, InfoHash: sw.InfoHash, Selected: []int{0, 1}})
	log := &progressLog{}
	eng := v.engine(func(o *Options) {
		o.Torrent = dl
		o.Limits = func() SpeedLimits { return SpeedLimits{} }
		o.Events = log
	})
	v.start(eng)
	if done := v.waitState(j.ID, wait, job.Completed, job.Failed); done.State != job.Completed {
		t.Fatalf("state %s: %s", done.State, done.Explanation)
	}
	got := readTree(t, filepath.Join(v.comp, "The Show"))
	if len(got) != 2 || !bytes.Equal(got["Season 1/ep1.mkv"], files["Season 1/ep1.mkv"]) || !bytes.Equal(got["Season 1/ep2.mkv"], files["Season 1/ep2.mkv"]) {
		t.Fatalf("published %d files", len(got))
	}
	if _, err := os.Stat(filepath.Join(v.inc, j.ID)); err == nil {
		t.Error("the job's folder is still in the incomplete folder after the publish")
	}
	if dl.Running() {
		t.Error("the torrent client still runs after the last torrent job was published")
	}
	if p, ok := log.get(j.ID); !ok || p.BytesTotal != 350_000 || p.FilesTotal != 2 {
		t.Errorf("the engine's last progress of the torrent job: %+v (seen %v)", p, ok)
	}
	if dl.Bytes() < 350_000 {
		t.Errorf("the protocol counted %d bytes", dl.Bytes())
	}
}

// TestTorrentJobWithoutADownloader fails if a torrent job without a torrent downloader stays queued
// or fails without saying why.
func TestTorrentJobWithoutADownloader(t *testing.T) {
	v := newEnv(t)
	j := v.submitTorrent("Nobody", job.TorrentSource{Input: job.TorrentMagnet, Magnet: "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567", InfoHash: "0123456789abcdef0123456789abcdef01234567"})
	v.start(v.engine(nil))
	done := v.waitState(j.ID, wait, job.Failed, job.Completed)
	if done.State != job.Failed || done.Explanation == "" {
		t.Fatalf("state %s (%q)", done.State, done.Explanation)
	}
}

// TestTorrentLimitsOfTheJob fails if the rates the engine hands the torrent downloader are not the
// lowest of the job's, its category's and its scope's limit for this job's download, and for all
// torrents together the torrent limit (download), the upload limit and the share of the global limit.
func TestTorrentLimitsOfTheJob(t *testing.T) {
	if got := lowest(0, 0, 0); got != 0 {
		t.Errorf("no limit is %d", got)
	}
	if got := lowest(500, 0, 200, 900); got != 200 {
		t.Errorf("lowest %d", got)
	}
	var nilLim *limiter
	if nilLim.bps() != 0 {
		t.Error("a missing limiter limits")
	}
	e := New(Options{Limits: func() SpeedLimits { return SpeedLimits{Global: 5000, Torrent: 777, TorrentUp: 333} }})
	e.refreshLimits()
	r := &jobRun{e: e}
	jl := &limiter{}
	jl.setRate(3000)
	r.jobLim.Store(jl)
	l := e.torrentLimits(r)
	if l.Down != 3000 || l.ClientDown != 777 || l.ClientUp != 333 {
		t.Errorf("limits %+v", l)
	}
	r.jobLim.Store(nil)
	if l = e.torrentLimits(r); l.Down != 0 || l.ClientDown != 777 {
		t.Errorf("limits without a job limit: %+v", l)
	}
}

// TestTorrentJobLimitAboveTheCaps fails if a limit a person gave one torrent (its speed limit) lets it go
// faster than its category's cap or than the limits of all torrents together: the global limit and the
// protocol's, which the downloader applies beside the job's own (GONZBD-249).
func TestTorrentJobLimitAboveTheCaps(t *testing.T) {
	e := New(Options{Limits: func() SpeedLimits { return SpeedLimits{Global: 5000, Torrent: 3000, TorrentUp: 800} }})
	e.refreshLimits()
	r := &jobRun{e: e}
	jl, cl := &limiter{}, &limiter{}
	jl.setRate(9000)
	cl.setRate(4000)
	r.jobLim.Store(jl)
	r.catLim = cl
	l := e.torrentLimits(r)
	if l.Down != 4000 {
		t.Errorf("a job limit of 9000 under a category cap of 4000 gave %d", l.Down)
	}
	if l.ClientDown != 3000 || l.ClientUp != 800 {
		t.Errorf("all torrents together are held to the protocol's limits: %+v", l)
	}
	// The global limit is the other cap on all torrents: with others using most of it, the torrents get
	// what is left, never below half.
	e2 := New(Options{Limits: func() SpeedLimits { return SpeedLimits{Global: 1000, Torrent: 3000} }})
	e2.refreshLimits()
	if got := e2.clientLimitsAt(time.Now()).ClientDown; got != 1000 {
		t.Errorf("the global limit of 1000 and no other download gave %d", got)
	}
}

// TestTorrentReconcile fails if a torrent job that was interrupted by a shutdown (or a crash) does not
// start again with the next engine, does not continue from the pieces that were verified and
// checkpointed in the state directory, or fetches those pieces again.
func TestTorrentReconcile(t *testing.T) {
	v := newEnv(t)
	data := remoteData(2<<20, 51)
	sw := torrenttest.NewLimited(t, "Big", map[string][]byte{"big.bin": data}, 64<<10, 512<<10)
	tweak := func(o *torrentdl.Options) { o.Client = func(c *torrent.ClientConfig) { c.DisableIPv6 = true } }
	dl1 := v.torrentDownloader(tweak)
	j := v.submitTorrent("Interrupted", job.TorrentSource{Input: job.TorrentFile, Torrent: sw.Torrent, InfoHash: sw.InfoHash})
	stop := v.start(v.engine(func(o *Options) { o.Torrent = dl1; o.Limits = func() SpeedLimits { return SpeedLimits{} } }))
	state := filepath.Join(filepath.Dir(v.inc), "state", "torrent", j.ID+".pieces")
	deadline := time.Now().Add(wait)
	for {
		if fi, err := os.Stat(state); err == nil && fi.Size() > 0 && dl1.Bytes() > 256<<10 {
			break
		}
		if time.Now().After(deadline) {
			// Say what the wait saw: a state file that never came (the checkpoint) or a download that
			// never moved (the swarm), and what the job did meanwhile.
			fi, serr := os.Stat(state)
			js := v.state(j.ID)
			t.Fatalf("no checkpoint of the verified pieces was written: state file %v (%v), %d bytes fetched, job %s %q",
				fi, serr, dl1.Bytes(), js.State, js.Explanation)
		}
		time.Sleep(20 * time.Millisecond)
	}
	stop()
	if st := v.state(j.ID).State; st != job.Queued {
		t.Fatalf("after the shutdown the job is %s, want queued", st)
	}
	v.reopen()
	dl2 := v.torrentDownloader(tweak)
	v.start(v.engine(func(o *Options) { o.Torrent = dl2; o.Limits = func() SpeedLimits { return SpeedLimits{} } }))
	if done := v.waitState(j.ID, wait, job.Completed, job.Failed); done.State != job.Completed {
		t.Fatalf("state %s: %s", done.State, done.Explanation)
	}
	got, err := os.ReadFile(filepath.Join(v.comp, "Interrupted", "big.bin")) //nolint:gosec // test path
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("the resumed file differs (%v)", err)
	}
	if dl2.Bytes() > int64(len(data))-128<<10 {
		t.Errorf("after the restart %d of %d bytes were fetched: the verified pieces were fetched again", dl2.Bytes(), len(data))
	}
	if _, err := os.Stat(state); err == nil {
		t.Error("the state file of a published job is still in the state directory")
	}
}

// enginePath is a torrentnet.Path a test switches.
type enginePath struct {
	mu   sync.Mutex
	down string
	gate chan struct{} // when set, Resolve waits for it to be closed: the first look is slow
}

func (p *enginePath) Resolve(context.Context) (torrentnet.Route, error) {
	if p.gate != nil {
		<-p.gate
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.down != "" {
		return torrentnet.Route{}, &torrentnet.DownError{Reason: p.down}
	}
	return torrentnet.Route{Mode: torrentnet.Direct}, nil
}

func (p *enginePath) set(why string) { p.mu.Lock(); p.down = why; p.mu.Unlock() }

// TestTorrentNetworkDown fails if a torrent job whose VPN or proxy is down takes a slot or starts a
// client, if it does not say why it waits, if an NZB job is held by it, or if it does not run to the end
// by itself once the path is back (GONZBD-230).
func TestTorrentNetworkDown(t *testing.T) {
	files := map[string][]byte{"a.bin": remoteData(120_000, 51)}
	t.Run("queued job stays queued", func(t *testing.T) {
		v := newEnv(t)
		sw := torrenttest.New(t, "Pack", files, 32<<10)
		path := &enginePath{down: "interface wg0 is down"}
		dl := v.torrentDownloader(func(o *torrentdl.Options) {
			o.Path, o.PollInterval = path, 20*time.Millisecond
			o.Client = func(c *torrent.ClientConfig) { c.DisableIPv6 = true }
		})
		dl.Start(context.Background())
		t.Cleanup(dl.Close)
		j := v.submitTorrent("Pack", job.TorrentSource{Input: job.TorrentFile, Torrent: sw.Torrent, InfoHash: sw.InfoHash})
		eng := v.engine(func(o *Options) {
			o.Torrent = dl
			o.Limits = func() SpeedLimits { return SpeedLimits{} }
			o.Admitters = append(o.Admitters, NetworkAdmitter(dl.PathDown))
		})
		v.start(eng)
		deadline := time.Now().Add(5 * time.Second)
		for {
			if h, held := eng.HeldBy(j); held && h.Kind == "network" && h.Reason == "interface wg0 is down" {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("the job is not held by the network")
			}
			time.Sleep(10 * time.Millisecond)
		}
		time.Sleep(300 * time.Millisecond)
		if got, _ := v.repo.Get(context.Background(), j.ID); got.State != job.Queued || dl.Running() {
			t.Fatalf("state %s, client running %v: a held torrent job must neither start nor run a client", got.State, dl.Running())
		}
		if _, held := eng.HeldBy(job.Job{ID: "x", Kind: job.KindNZB, State: job.Queued}); held {
			t.Error("an NZB job is held by the torrent network")
		}
		path.set("")
		if done := v.waitState(j.ID, wait, job.Completed, job.Failed); done.State != job.Completed {
			t.Fatalf("after the path came back: state %s: %s", done.State, done.Explanation)
		}
	})

	// The engine may pick a job before the first look at the path came back: the job must not start on
	// that guess (the flake of the subtest above, GONZBD-230).
	t.Run("queued job waits for the first look", func(t *testing.T) {
		v := newEnv(t)
		sw := torrenttest.New(t, "Pack", files, 32<<10)
		path := &enginePath{down: "interface wg0 is down", gate: make(chan struct{})}
		dl := v.torrentDownloader(func(o *torrentdl.Options) {
			o.Path, o.PollInterval = path, 20*time.Millisecond
			o.Client = func(c *torrent.ClientConfig) { c.DisableIPv6 = true }
		})
		dl.Start(context.Background())
		t.Cleanup(dl.Close)
		release := sync.OnceFunc(func() { close(path.gate) })
		t.Cleanup(release) // runs before dl.Close, so a failed check does not leave the look blocked
		j := v.submitTorrent("Pack", job.TorrentSource{Input: job.TorrentFile, Torrent: sw.Torrent, InfoHash: sw.InfoHash})
		eng := v.engine(func(o *Options) {
			o.Torrent = dl
			o.Limits = func() SpeedLimits { return SpeedLimits{} }
			o.Admitters = append(o.Admitters, NetworkAdmitter(dl.PathDown))
		})
		v.start(eng)
		time.Sleep(300 * time.Millisecond) // many engine ticks with the first look pending
		if got, _ := v.repo.Get(context.Background(), j.ID); got.State != job.Queued {
			t.Fatalf("state %s before the path was looked at: the job started on a guess", got.State)
		}
		release()
		deadline := time.Now().Add(5 * time.Second)
		for {
			if h, held := eng.HeldBy(j); held && h.Kind == "network" && h.Reason == "interface wg0 is down" {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("the job is not held by the network after the look")
			}
			time.Sleep(10 * time.Millisecond)
		}
		if got, _ := v.repo.Get(context.Background(), j.ID); got.State != job.Queued || dl.Running() {
			t.Fatalf("state %s, client running %v", got.State, dl.Running())
		}
	})

	t.Run("running job reports the pause", func(t *testing.T) {
		v := newEnv(t)
		sw := torrenttest.New(t, "Pack", files, 32<<10)
		path := &enginePath{down: "the SOCKS5 proxy does not answer"}
		dl := v.torrentDownloader(func(o *torrentdl.Options) {
			o.Path, o.PollInterval = path, 20*time.Millisecond
			o.Client = func(c *torrent.ClientConfig) { c.DisableIPv6 = true }
		})
		t.Cleanup(dl.Close)
		j := v.submitTorrent("Pack", job.TorrentSource{Input: job.TorrentFile, Torrent: sw.Torrent, InfoHash: sw.InfoHash})
		log := &progressLog{}
		eng := v.engine(func(o *Options) {
			o.Torrent = dl
			o.Limits = func() SpeedLimits { return SpeedLimits{} }
			o.Events = log
		})
		v.start(eng)
		deadline := time.Now().Add(5 * time.Second)
		for {
			if p, ok := log.get(j.ID); ok && p.Paused && p.PauseReason == "the SOCKS5 proxy does not answer" {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("the job does not report why it is paused")
			}
			time.Sleep(10 * time.Millisecond)
		}
		if dl.Running() {
			t.Fatal("a client runs with the path down")
		}
		path.set("")
		if done := v.waitState(j.ID, wait, job.Completed, job.Failed); done.State != job.Completed {
			t.Fatalf("after the path came back: state %s: %s", done.State, done.Explanation)
		}
	})
}
