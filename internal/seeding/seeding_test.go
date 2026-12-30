package seeding

import (
	"context"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/anacrolix/torrent"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/storage"
	"github.com/piwi3910/gonzo/internal/store"
	"github.com/piwi3910/gonzo/internal/torrentdl"
	"github.com/piwi3910/gonzo/internal/torrentdl/torrenttest"
)

func payload(n int, seed int64) []byte {
	b := make([]byte, n)
	rand.New(rand.NewSource(seed)).Read(b) //nolint:gosec // test data
	return b
}

// fixture is a downloaded torrent job whose files wait in its folder to be seeded.
type fixture struct {
	t     *testing.T
	jobs  *job.Repo
	dl    *torrentdl.Downloader
	inc   string
	comp  string // where a published copy of the files is linked
	j     job.Job
	raw   []byte
	size  int64
	state string
	// paused is the seeding pause (GONZBD-312) the downloader and the manager read.
	paused atomic.Bool
}

func newFixture(t *testing.T, files map[string][]byte) *fixture {
	t.Helper()
	tmp := t.TempDir()
	st, err := store.Open(context.Background(), filepath.Join(tmp, "g.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	jobs := job.NewRepo(st)
	sw := torrenttest.New(t, "pack", files, 32<<10)
	f := &fixture{t: t, jobs: jobs, inc: filepath.Join(tmp, "incomplete"), comp: filepath.Join(tmp, "complete"), raw: sw.Torrent, state: filepath.Join(tmp, "state")}
	f.dl = torrentdl.New(torrentdl.Options{
		UploadPaused: f.paused.Load,
		Jobs:         jobs, StateDir: f.state, NoDHT: true, MetadataTimeout: 20 * time.Second,
		Network: torrentdl.Network{ListenHost: func(string) string { return "127.0.0.1" }},
		Client:  func(c *torrent.ClientConfig) { c.DisableIPv6 = true },
	})
	src := job.TorrentSource{Input: job.TorrentFile, Torrent: sw.Torrent, InfoHash: sw.InfoHash}
	js, err := jobs.SubmitBatch(context.Background(), []job.NewJob{{Name: "pack", Kind: job.KindTorrent, Torrent: &src}})
	if err != nil {
		t.Fatal(err)
	}
	f.j = js[0]
	res, err := f.dl.Run(context.Background(), torrentdl.Request{JobID: f.j.ID, Name: "pack", Dir: filepath.Join(f.inc, f.j.ID), KeepState: true,
		ProgressInterval: 20 * time.Millisecond, CheckpointInterval: 50 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	f.size = res.Size
	sw.Stop() // from here on every peer gets its data from gonzo
	// The job is published: its output is a hard link to each file.
	for rel := range files {
		to := filepath.Join(f.comp, "pack", filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(to), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.Link(filepath.Join(f.inc, f.j.ID, "pack", filepath.FromSlash(rel)), to); err != nil {
			// The torrent's top folder is not part of the job's files: they are below the job's folder.
			if err := os.Link(filepath.Join(f.inc, f.j.ID, filepath.FromSlash(rel)), to); err != nil {
				t.Fatal(err)
			}
		}
	}
	return f
}

func (f *fixture) manager(ctx context.Context, mod func(*Options)) *Manager {
	o := Options{
		Jobs: f.jobs, Torrents: f.dl, Folders: storage.NewFolders(storage.Settings{IncompleteDir: f.inc, CompleteDir: f.comp}),
		Interval: 20 * time.Millisecond, RecordEvery: 50 * time.Millisecond, Paused: f.paused.Load,
	}
	if mod != nil {
		mod(&o)
	}
	return New(ctx, o)
}

func (f *fixture) leech(t *testing.T) *torrenttest.Leecher {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for f.dl.LocalPort() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the torrent client did not start")
		}
		time.Sleep(10 * time.Millisecond)
	}
	return torrenttest.NewLeecher(t, f.raw, "127.0.0.1:"+strconv.Itoa(f.dl.LocalPort()))
}

func (f *fixture) waitEnded(t *testing.T) job.Seed {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for {
		rec, err := f.jobs.Seed(context.Background(), f.j.ID)
		if err != nil {
			t.Fatal(err)
		}
		if rec.State == job.SeedDone {
			return rec
		}
		if time.Now().After(deadline) {
			t.Fatalf("still seeding: %+v", rec)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// ownFolder is the job's folder in the incomplete folder.
func (f *fixture) ownFolder() string { return filepath.Join(f.inc, f.j.ID) }

// TestSeedLimits fails if a ratio or a seed time limit, set globally or by the job's category, does
// not end the seeding of a finished torrent at that point, or ends it without removing the job's own
// seeding files, or removes anything but those (the published copy, another job's folder, a file
// next to the incomplete folders), or keeps the torrent client alive afterwards; or if a limit that is
// 0 (none) ends the seeding.
func TestSeedLimits(t *testing.T) {
	files := map[string][]byte{"a/one.bin": payload(200<<10, 1), "two.bin": payload(120<<10, 2)}

	// guard puts what must survive next to the job's folder.
	guard := func(t *testing.T, f *fixture) (other, loose string) {
		t.Helper()
		other = filepath.Join(f.inc, "nzo_other", "keep.bin")
		loose = filepath.Join(filepath.Dir(f.inc), "loose.bin")
		for _, p := range []string{other, loose} {
			if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte("keep"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		return other, loose
	}
	survives := func(t *testing.T, f *fixture, other, loose string) {
		t.Helper()
		for _, p := range []string{other, loose, filepath.Join(f.comp, "pack", "two.bin"), filepath.Join(f.comp, "pack", "a", "one.bin")} {
			if _, err := os.Stat(p); err != nil {
				t.Errorf("%s was removed with the seeding files: %v", p, err)
			}
		}
		got, err := os.ReadFile(filepath.Join(f.comp, "pack", "two.bin")) //nolint:gosec // test path
		if err != nil || string(got) != string(files["two.bin"]) {
			t.Errorf("the published copy lost its data: %v", err)
		}
	}
	ended := func(t *testing.T, f *fixture, rec job.Seed, reason string) {
		t.Helper()
		if rec.Reason != reason {
			t.Errorf("seeding ended for %q, want %q", rec.Reason, reason)
		}
		if _, err := os.Stat(f.ownFolder()); !os.IsNotExist(err) {
			t.Errorf("the job's seeding files are still there (%v)", err)
		}
		if _, err := os.Stat(filepath.Join(f.state, f.j.ID+".pieces")); !os.IsNotExist(err) {
			t.Errorf("the state of the pieces is still there (%v)", err)
		}
		deadline := time.Now().Add(5 * time.Second)
		for f.dl.Running() {
			if time.Now().After(deadline) {
				t.Fatal("the torrent client runs after the last torrent stopped seeding")
			}
			time.Sleep(10 * time.Millisecond)
		}
	}

	t.Run("global ratio", func(t *testing.T) {
		f := newFixture(t, files)
		other, loose := guard(t, f)
		ctx, cancel := context.WithCancel(context.Background())
		defer func() { cancel() }()
		m := f.manager(ctx, func(o *Options) {
			g := settings.SeedingDefaults{Enabled: true, Ratio: 0.75}
			o.Policy = func(context.Context, job.Job) Policy { return PolicyFor(g, categories.Category{}) }
		})
		if err := m.Begin(ctx, f.j, f.ownFolder(), f.size); err != nil {
			t.Fatal(err)
		}
		// The ratio is below 1: seeding ends once three quarters are uploaded, so a leecher is not
		// promised the rest. It only has to draw the upload that ends the seeding.
		f.leech(t)
		rec := f.waitEnded(t)
		if rec.Uploaded < f.size*3/4 {
			t.Errorf("seeding ended at %d bytes uploaded, before a ratio of 0.75 of %d", rec.Uploaded, f.size)
		}
		ended(t, f, rec, job.SeedReasonRatio)
		survives(t, f, other, loose)
		cancel()
		m.Wait()
	})

	t.Run("seed time of the category", func(t *testing.T) {
		f := newFixture(t, files)
		other, loose := guard(t, f)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		var skew atomic.Int64 // nanoseconds the manager's clock is ahead
		cat := categories.Category{Name: "tv"}
		mins := 90
		cat.SeedMinutes = &mins
		zero := 0.0
		cat.SeedRatio = &zero // the category lifts the global ratio limit
		g := settings.SeedingDefaults{Enabled: true, Ratio: 0.1}
		m := f.manager(ctx, func(o *Options) {
			o.Now = func() time.Time { return time.Now().Add(time.Duration(skew.Load())) }
			o.Policy = func(context.Context, job.Job) Policy { return PolicyFor(g, cat) }
		})
		if err := m.Begin(ctx, f.j, f.ownFolder(), f.size); err != nil {
			t.Fatal(err)
		}
		l := f.leech(t)
		if !l.Wait(20 * time.Second) {
			t.Fatalf("the leecher got %d bytes", l.Have())
		}
		// Uploaded is far beyond the global ratio of 0.1, and a minute of seed time is not 90 minutes.
		skew.Store(int64(time.Hour))
		time.Sleep(300 * time.Millisecond)
		if rec, _ := f.jobs.Seed(ctx, f.j.ID); rec.State != job.SeedSeeding {
			t.Fatalf("an hour into a limit of 90 minutes the job is %+v", rec)
		}
		skew.Store(int64(91 * time.Minute))
		rec := f.waitEnded(t)
		ended(t, f, rec, job.SeedReasonTime)
		survives(t, f, other, loose)
		cancel()
		m.Wait()
	})

	t.Run("no limit seeds on", func(t *testing.T) {
		f := newFixture(t, files)
		ctx, cancel := context.WithCancel(context.Background())
		var m *Manager
		defer func() { cancel(); m.Wait() }()
		zero, zeroMin := 0.0, 0
		cat := categories.Category{SeedRatio: &zero, SeedMinutes: &zeroMin}
		g := settings.SeedingDefaults{Enabled: true, Ratio: 0.1, Minutes: 1}
		m = f.manager(ctx, func(o *Options) {
			o.Now = func() time.Time { return time.Now().Add(100 * 24 * time.Hour) }
			o.Policy = func(context.Context, job.Job) Policy { return PolicyFor(g, cat) }
		})
		if err := m.Begin(ctx, f.j, f.ownFolder(), f.size); err != nil {
			t.Fatal(err)
		}
		l := f.leech(t)
		if !l.Wait(20 * time.Second) {
			t.Fatalf("the leecher got %d bytes", l.Have())
		}
		time.Sleep(400 * time.Millisecond)
		if rec, _ := f.jobs.Seed(ctx, f.j.ID); rec.State != job.SeedSeeding {
			t.Fatalf("with no limit the job is %+v", rec)
		}
		if _, err := os.Stat(f.ownFolder()); err != nil {
			t.Fatalf("the seeding files went: %v", err)
		}
		if _, ok := m.Live(f.j.ID); !ok {
			t.Error("a job that seeds has no live state")
		}
	})

	t.Run("the user stops it", func(t *testing.T) {
		f := newFixture(t, files)
		other, loose := guard(t, f)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		m := f.manager(ctx, nil)
		if err := m.Begin(ctx, f.j, f.ownFolder(), f.size); err != nil {
			t.Fatal(err)
		}
		if err := m.Stop(ctx, f.j.ID, true); err != nil {
			t.Fatal(err)
		}
		rec, _ := f.jobs.Seed(ctx, f.j.ID)
		ended(t, f, rec, job.SeedReasonUser)
		survives(t, f, other, loose)
	})

	t.Run("a restart resumes", func(t *testing.T) {
		f := newFixture(t, files)
		ctx1, cancel1 := context.WithCancel(context.Background())
		m1 := f.manager(ctx1, nil)
		if err := m1.Begin(ctx1, f.j, f.ownFolder(), f.size); err != nil {
			t.Fatal(err)
		}
		l := f.leech(t)
		if !l.Wait(20 * time.Second) {
			t.Fatalf("the leecher got %d bytes", l.Have())
		}
		cancel1()
		m1.Wait()
		rec, _ := f.jobs.Seed(context.Background(), f.j.ID)
		if rec.State != job.SeedSeeding || rec.Uploaded < f.size {
			t.Fatalf("after the shutdown: %+v", rec)
		}
		// The next process: the same files, the state of the pieces and the record of the upload.
		ctx2, cancel2 := context.WithCancel(context.Background())
		m2 := f.manager(ctx2, nil)
		defer func() { cancel2(); m2.Wait() }()
		if err := m2.Start(ctx2); err != nil {
			t.Fatal(err)
		}
		l2 := f.leech(t)
		if !l2.Wait(20 * time.Second) {
			t.Fatalf("after the restart the second leecher got %d bytes", l2.Have())
		}
		if live, ok := m2.Live(f.j.ID); !ok || live.Uploaded < f.size {
			t.Errorf("live %+v %v: the upload before the restart is not counted", live, ok)
		}
	})
}

// TestSeedPolicy fails if a category's limit does not win over the global one, a null does not follow
// it, or a 0 does not lift it.
func TestSeedPolicy(t *testing.T) {
	g := settings.SeedingDefaults{Enabled: true, Ratio: 2, Minutes: 60}
	one, zero, five := 1.0, 0.0, 5
	cases := []struct {
		name string
		c    categories.Category
		want Policy
	}{
		{"follows the global", categories.Category{}, Policy{Enabled: true, Ratio: 2, Minutes: 60}},
		{"own ratio", categories.Category{SeedRatio: &one}, Policy{Enabled: true, Ratio: 1, Minutes: 60}},
		{"lifts the ratio", categories.Category{SeedRatio: &zero}, Policy{Enabled: true, Ratio: 0, Minutes: 60}},
		{"own minutes", categories.Category{SeedMinutes: &five}, Policy{Enabled: true, Ratio: 2, Minutes: 5}},
	}
	for _, c := range cases {
		if got := PolicyFor(g, c.c); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
	if got := PolicyFor(settings.SeedingDefaults{}, categories.Category{}); got.Enabled {
		t.Error("seeding is on while the setting is off")
	}
}

// goals collects what OnGoal is told.
type goals struct {
	mu sync.Mutex
	l  []Goal
}

func (g *goals) add(x Goal) { g.mu.Lock(); g.l = append(g.l, x); g.mu.Unlock() }
func (g *goals) all() []Goal {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]Goal(nil), g.l...)
}

// TestSeedGoalReportedOnce fails if OnGoal is not called exactly once, after the end is recorded,
// with the ratio and the job when a ratio or a time goal ends a seed; or if it is called for a seed
// the user stopped, or again when the manager starts again (GONZBD-327).
func TestSeedGoalReportedOnce(t *testing.T) {
	files := map[string][]byte{"a.bin": payload(200<<10, 1)}

	t.Run("ratio", func(t *testing.T) {
		f := newFixture(t, files)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		var got goals
		m := f.manager(ctx, func(o *Options) {
			g := settings.SeedingDefaults{Enabled: true, Ratio: 0.75}
			o.Policy = func(context.Context, job.Job) Policy { return PolicyFor(g, categories.Category{}) }
			o.OnGoal = func(x Goal) {
				if rec, _ := f.jobs.Seed(context.Background(), x.JobID); rec.State != job.SeedDone {
					t.Errorf("OnGoal ran before the end was recorded: %+v", rec)
				}
				got.add(x)
			}
		})
		if err := m.Begin(ctx, f.j, f.ownFolder(), f.size); err != nil {
			t.Fatal(err)
		}
		f.leech(t)
		f.waitEnded(t)
		deadline := time.Now().Add(5 * time.Second)
		for len(got.all()) == 0 && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		time.Sleep(200 * time.Millisecond)
		l := got.all()
		if len(l) != 1 || l[0].JobID != f.j.ID || l[0].Name != f.j.Name || l[0].Reason != job.SeedReasonRatio || l[0].Ratio < 0.75 || l[0].Uploaded < f.size*3/4 {
			t.Fatalf("goals = %+v", l)
		}
		cancel()
		m.Wait()
		// Another start of the manager finds nothing to seed and tells nothing.
		ctx2, cancel2 := context.WithCancel(context.Background())
		defer cancel2()
		m2 := f.manager(ctx2, func(o *Options) { o.OnGoal = got.add })
		if err := m2.Start(ctx2); err != nil {
			t.Fatal(err)
		}
		time.Sleep(100 * time.Millisecond)
		if n := len(got.all()); n != 1 {
			t.Errorf("a restart told %d goals", n)
		}
	})

	t.Run("time", func(t *testing.T) {
		f := newFixture(t, files)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		var got goals
		var skew atomic.Int64
		mins := 90
		cat := categories.Category{Name: "tv", SeedMinutes: &mins}
		zero := 0.0
		cat.SeedRatio = &zero
		m := f.manager(ctx, func(o *Options) {
			o.Now = func() time.Time { return time.Now().Add(time.Duration(skew.Load())) }
			o.Policy = func(context.Context, job.Job) Policy { return PolicyFor(settings.SeedingDefaults{Enabled: true}, cat) }
			o.OnGoal = got.add
		})
		if err := m.Begin(ctx, f.j, f.ownFolder(), f.size); err != nil {
			t.Fatal(err)
		}
		skew.Store(int64(91 * time.Minute))
		f.waitEnded(t)
		deadline := time.Now().Add(5 * time.Second)
		for len(got.all()) == 0 && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		if l := got.all(); len(l) != 1 || l[0].Reason != job.SeedReasonTime || l[0].Minutes < 90 {
			t.Fatalf("goals = %+v", l)
		}
		cancel()
		m.Wait()
	})

	t.Run("the user stops it", func(t *testing.T) {
		f := newFixture(t, files)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		var got goals
		m := f.manager(ctx, func(o *Options) { o.OnGoal = got.add })
		if err := m.Begin(ctx, f.j, f.ownFolder(), f.size); err != nil {
			t.Fatal(err)
		}
		if err := m.Stop(ctx, f.j.ID, true); err != nil {
			t.Fatal(err)
		}
		time.Sleep(100 * time.Millisecond)
		if l := got.all(); len(l) != 0 {
			t.Errorf("a stopped seed told a goal: %+v", l)
		}
	})
}

// TestSeedSecondsExcludePaused fails if the seed seconds of a torrent include the time it was held
// (here: a stall of an hour between two checks, as when the network path is down or the machine
// sleeps), or if the time it really seeded is not counted at all.
func TestSeedSecondsExcludePaused(t *testing.T) {
	f := newFixture(t, map[string][]byte{"a.bin": payload(120<<10, 3)})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var skew atomic.Int64 // nanoseconds the manager's clock is ahead
	m := f.manager(ctx, func(o *Options) {
		o.Now = func() time.Time { return time.Now().Add(time.Duration(skew.Load())) }
	})
	if err := m.Begin(ctx, f.j, f.ownFolder(), f.size); err != nil {
		t.Fatal(err)
	}
	time.Sleep(1200 * time.Millisecond) // seeding
	skew.Add(int64(time.Hour))          // held for an hour: no check saw it
	time.Sleep(1200 * time.Millisecond) // seeding again
	if err := m.Stop(ctx, f.j.ID, false); err != nil {
		t.Fatal(err)
	}
	rec := f.waitEnded(t)
	if rec.Reason != job.SeedReasonUser {
		t.Errorf("reason = %q, want user", rec.Reason)
	}
	if rec.SeedSeconds < 1 || rec.SeedSeconds > 30 {
		t.Errorf("seed seconds = %d, want about 2 (the hour it was held is not seed time)", rec.SeedSeconds)
	}
}

// TestSeedSecondsExcludeUserPause fails if the seed seconds of a torrent include the time the user
// paused seeding (GONZBD-312): a pause of 3 seconds is shorter than the longest gap between checks that
// counts as seeding, so only the pause flag keeps it out of seed_seconds. It also fails if the time
// before and after the pause is not counted.
func TestSeedSecondsExcludeUserPause(t *testing.T) {
	f := newFixture(t, map[string][]byte{"a.bin": payload(120<<10, 4)})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var skew atomic.Int64 // nanoseconds the manager's clock is ahead
	m := f.manager(ctx, func(o *Options) {
		o.Now = func() time.Time { return time.Now().Add(time.Duration(skew.Load())) }
	})
	if err := m.Begin(ctx, f.j, f.ownFolder(), f.size); err != nil {
		t.Fatal(err)
	}
	time.Sleep(1200 * time.Millisecond) // seeding
	f.paused.Store(true)
	time.Sleep(200 * time.Millisecond) // the manager has seen the pause
	skew.Add(int64(3 * time.Second))   // 3 seconds of pause pass
	time.Sleep(200 * time.Millisecond)
	f.paused.Store(false)
	time.Sleep(200 * time.Millisecond)
	time.Sleep(1200 * time.Millisecond) // seeding again
	if err := m.Stop(ctx, f.j.ID, false); err != nil {
		t.Fatal(err)
	}
	rec := f.waitEnded(t)
	if rec.SeedSeconds < 1 || rec.SeedSeconds > 3 {
		t.Errorf("seed seconds = %d, want about 2 to 3 (the 3 seconds of the pause are not seed time)", rec.SeedSeconds)
	}
	if rec.PausedSeconds < 3 {
		t.Errorf("paused seconds = %d, want at least 3", rec.PausedSeconds)
	}
}
