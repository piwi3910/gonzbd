package seeding

import (
	"context"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/torrentdl"
	"github.com/piwi3910/gonzo/internal/torrentdl/torrenttest"
)

var pausedFiles = map[string][]byte{"a/one.bin": payload(200<<10, 11), "two.bin": payload(120<<10, 12)}

// TestSeedingPausedStopsUploads: while seeding is paused a torrent that seeds sends nothing, whether
// the pause came before the first peer or half way through a transfer, and the transfer goes on
// where it stopped once the pause is lifted.
// Fails if: a peer receives bytes while the flag is set, or uploading does not resume.
func TestSeedingPausedStopsUploads(t *testing.T) {
	f := newFixture(t, pausedFiles)
	ctx, cancel := context.WithCancel(context.Background())
	m := f.manager(ctx, func(o *Options) {
		// A slow upload, so a transfer can be stopped half way.
		o.Limits = func() torrentdl.Limits { return torrentdl.Limits{ClientUp: 48 << 10} }
	})
	defer func() { cancel(); m.Wait() }()

	f.paused.Store(true) // before the seed starts: a new seed must not upload
	if err := m.Begin(ctx, f.j, f.ownFolder(), f.size); err != nil {
		t.Fatal(err)
	}
	first := f.leech(t)
	time.Sleep(1500 * time.Millisecond)
	if n := first.Have(); n != 0 {
		t.Fatalf("a seed that started while paused uploaded %d bytes", n)
	}
	if live, ok := m.Live(f.j.ID); !ok || !live.Paused {
		t.Errorf("live = %+v %v, want a seed that reports paused", live, ok)
	}

	// A client does not accept a peer while it uploads nothing, so the first one is turned away; the
	// next one finds the seed as it was. The client looks at the flag every quarter second.
	f.paused.Store(false)
	time.Sleep(700 * time.Millisecond)
	l := f.leech(t)
	deadline := time.Now().Add(20 * time.Second)
	for l.Have() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("uploading did not start after the pause was lifted")
		}
		time.Sleep(20 * time.Millisecond)
	}

	f.paused.Store(true)               // half way through the transfer
	time.Sleep(600 * time.Millisecond) // what was requested already may arrive
	at := l.Have()
	if at >= f.size {
		t.Skipf("the transfer ended (%d of %d bytes) before it could be paused", at, f.size)
	}
	time.Sleep(1500 * time.Millisecond)
	if n := l.Have(); n != at {
		t.Fatalf("the peer got %d more bytes while paused", n-at)
	}

	f.paused.Store(false)
	if !l.Wait(30 * time.Second) {
		t.Fatalf("after the pause the peer has %d of %d bytes", l.Have(), f.size)
	}
}

// TestSeedingPausedDoesNotCountSeedTime: the time of a pause is left out of the seed time, also across a
// restart. A clock moved 100 minutes ahead while paused does not end a seed with a goal of 90 minutes;
// 91 minutes of seeding after it do.
// Fails if: the seed ends at the end of the pause, or the paused time is lost with the process.
func TestSeedingPausedDoesNotCountSeedTime(t *testing.T) {
	f := newFixture(t, pausedFiles)
	var skew atomic.Int64 // nanoseconds the manager's clock is ahead
	setup := func(o *Options) {
		o.Now = func() time.Time { return time.Now().Add(time.Duration(skew.Load())) }
		o.Policy = func(context.Context, job.Job) Policy { return Policy{Enabled: true, Minutes: 90} }
	}
	ctx1, cancel1 := context.WithCancel(context.Background())
	m1 := f.manager(ctx1, setup)
	if err := m1.Begin(ctx1, f.j, f.ownFolder(), f.size); err != nil {
		t.Fatal(err)
	}
	f.paused.Store(true)
	time.Sleep(200 * time.Millisecond) // the manager has seen the pause
	skew.Store(int64(100 * time.Minute))
	time.Sleep(300 * time.Millisecond) // and the 100 minutes of it
	f.paused.Store(false)
	time.Sleep(300 * time.Millisecond)
	if rec, _ := f.jobs.Seed(ctx1, f.j.ID); rec.State != job.SeedSeeding || rec.PausedSeconds < 99*60 {
		t.Fatalf("after a pause of 100 minutes: %+v, want a seed that goes on and has the paused time recorded", rec)
	}

	// A restart: the paused time comes from the record.
	cancel1()
	m1.Wait()
	ctx2, cancel2 := context.WithCancel(context.Background())
	m2 := f.manager(ctx2, setup)
	defer func() { cancel2(); m2.Wait() }()
	if err := m2.Start(ctx2); err != nil {
		t.Fatal(err)
	}
	time.Sleep(400 * time.Millisecond)
	if rec, _ := f.jobs.Seed(ctx2, f.j.ID); rec.State != job.SeedSeeding {
		t.Fatalf("after the restart the seed ended although only a few minutes of it were not paused: %+v", rec)
	}
	skew.Add(int64(91 * time.Minute))
	rec := f.waitEnded(t)
	if rec.Reason != job.SeedReasonTime {
		t.Errorf("the seed ended for %q, want %q", rec.Reason, job.SeedReasonTime)
	}
}

// TestSeedingPausedKeepsDownloads: with seeding paused a torrent that downloads still receives all its
// pieces, and the global pause of downloads holds a torrent as before (nothing arrives, and it completes
// once released).
// Fails if: the pause of seeding stops a download, or the global pause stops holding it.
func TestSeedingPausedKeepsDownloads(t *testing.T) {
	f := newFixture(t, pausedFiles)
	f.paused.Store(true)
	var n int
	download := func(t *testing.T, globalPause bool) (release func(), have func() int64, wait func() (int64, int64)) {
		t.Helper()
		n++
		name := "incoming" + strconv.Itoa(n)
		data := payload(400<<10, int64(20+n))
		sw := torrenttest.New(t, name, map[string][]byte{"movie.bin": data}, 32<<10)
		src := job.TorrentSource{Input: job.TorrentFile, Torrent: sw.Torrent, InfoHash: sw.InfoHash}
		js, err := f.jobs.SubmitBatch(context.Background(), []job.NewJob{{Name: name, Kind: job.KindTorrent, Torrent: &src}})
		if err != nil {
			t.Fatal(err)
		}
		var global atomic.Bool
		global.Store(globalPause)
		var got atomic.Int64
		type out struct {
			size int64
			err  error
		}
		ch := make(chan out, 1)
		go func() {
			res, err := f.dl.Run(context.Background(), torrentdl.Request{
				JobID: js[0].ID, Name: name, Dir: filepath.Join(f.inc, js[0].ID),
				Paused: global.Load, Progress: func(p torrentdl.Progress) { got.Store(p.BytesDone) },
				ProgressInterval: 20 * time.Millisecond, CheckpointInterval: 50 * time.Millisecond,
			})
			ch <- out{res.Size, err}
		}()
		return func() { global.Store(false) }, got.Load, func() (int64, int64) {
			select {
			case o := <-ch:
				if o.err != nil {
					t.Fatal(o.err)
				}
				return o.size, int64(len(data))
			case <-time.After(30 * time.Second):
				t.Fatalf("the download did not finish (%d bytes)", got.Load())
				return 0, 0
			}
		}
	}

	t.Run("seeding paused", func(t *testing.T) {
		_, _, wait := download(t, false)
		if size, want := wait(); size != want {
			t.Errorf("downloaded %d bytes, want %d", size, want)
		}
	})
	t.Run("global pause", func(t *testing.T) {
		release, have, wait := download(t, true)
		time.Sleep(1500 * time.Millisecond)
		if n := have(); n != 0 {
			t.Fatalf("the global pause let %d bytes in", n)
		}
		release()
		if size, want := wait(); size != want {
			t.Errorf("downloaded %d bytes, want %d", size, want)
		}
	})
}
