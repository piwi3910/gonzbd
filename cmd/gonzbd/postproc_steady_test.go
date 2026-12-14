package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/engine"
)

// simDisk models the write path of one shared disk (GONZBD-112). Written
// bytes are dirty; the disk drains rate bytes/s and splits that equally
// between the files being fsynced and the background writeback of everything
// else, as a device shared by independent submitters does. A writer is held
// while more than limit bytes are dirty (the kernel's dirty throttle). An
// fsync returns when its file is clean. It models the mechanism, it is not a
// measurement of a disk.
type simDisk struct {
	rate, limit float64

	mu      sync.Mutex
	dirty   map[string]float64
	syncing map[string]int
	lastA   time.Time // last write of job A: its last article is in
	stop    chan struct{}
}

func newSimDisk(rate, limit float64) *simDisk {
	d := &simDisk{rate: rate, limit: limit, dirty: map[string]float64{}, syncing: map[string]int{}, stop: make(chan struct{})}
	go func() {
		const step = 2 * time.Millisecond
		t := time.NewTicker(step)
		defer t.Stop()
		for {
			select {
			case <-d.stop:
				return
			case <-t.C:
				d.drain(rate * step.Seconds())
			}
		}
	}()
	return d
}

func (d *simDisk) drain(budget float64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var waiters []string
	bg := false
	for n, v := range d.dirty {
		switch {
		case v <= 0:
		case d.syncing[n] > 0:
			waiters = append(waiters, n)
		default:
			bg = true
		}
	}
	streams := len(waiters)
	if bg {
		streams++
	}
	if streams == 0 {
		return
	}
	share := budget / float64(streams)
	for _, n := range waiters {
		d.dirty[n] -= share
	}
	if bg {
		for n, v := range d.dirty {
			if d.syncing[n] == 0 && v > 0 && share > 0 {
				take := min(v, share)
				d.dirty[n] -= take
				share -= take
			}
		}
	}
}

func (d *simDisk) total() (sum float64) {
	for _, v := range d.dirty {
		sum += max(v, 0)
	}
	return sum
}

type simWriter struct {
	io.WriterAt
	d *simDisk
}

func (w simWriter) WriteAt(p []byte, off int64) (int, error) {
	n, err := w.WriterAt.WriteAt(p, off)
	name := ""
	if f, ok := w.WriterAt.(*os.File); ok {
		name = f.Name()
	}
	w.d.mu.Lock()
	w.d.dirty[name] += float64(n)
	if strings.HasPrefix(filepath.Base(name), "conc.a") {
		w.d.lastA = time.Now()
	}
	w.d.mu.Unlock()
	for {
		w.d.mu.Lock()
		over := w.d.total() > w.d.limit
		w.d.mu.Unlock()
		if !over {
			return n, err
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func (d *simDisk) sync(f *os.File) error {
	name := f.Name()
	d.mu.Lock()
	d.syncing[name]++

	d.mu.Unlock()
	for {
		d.mu.Lock()
		clean := d.dirty[name] <= 0
		if clean {
			d.syncing[name]--
		}
		d.mu.Unlock()
		if clean {
			return f.Sync()
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// TestPostProcessingDuringDownload (GONZBD-112): job A (RAR with PAR2)
// finishes downloading while the plain job B is written to the same disk,
// which cannot keep up with both. The time from A's last article to its
// completion (final fsync, verify, extraction, publish) must stay within 50%
// of what it takes with no other job.
// Fails if: job B's writes compete with A's final fsync, so that A's fsync
// gets half the disk (the engine then lets other jobs' writers run during a
// job's final checkpoint) or if B may keep a large unsynced backlog.
func TestPostProcessingDuringDownload(t *testing.T) {
	if testing.Short() {
		t.Skip("takes about 30 s")
	}
	a, b := concRelease(t, 32<<20, 48<<20)
	run := func(withB bool) time.Duration {
		tb := time.Now()
		d := newSimDisk(8<<20, 64<<20)
		defer close(d.stop)
		got := runConcurrentOpts(t, a, b, true, withB, func(o *engine.Options) {
			o.SyncFile = d.sync
			o.WrapWriter = func(w io.WriterAt) io.WriterAt { return simWriter{w, d} }
			o.CheckpointBytes = 32 << 20 // the production default, scaled to the test's data
		})
		d.mu.Lock()
		defer d.mu.Unlock()
		if d.lastA.IsZero() {
			t.Fatal("job A's fsync was never observed")
		}
		t.Logf("B starts %v, B download %v, wall %v; last A write at %v, A done at %v", got.bStart, got.bDownload, got.wall, d.lastA.Sub(tb), got.aDoneAt.Sub(tb))
		return got.aDoneAt.Sub(d.lastA)
	}
	// Each run with B is judged against a run alone made just before it, in
	// the same minute and on the same load, so a busy machine slows both
	// sides and the ratio stays what the test is about.
	for i := range 2 {
		solo := run(false)
		t.Logf("A alone #%d: last article to completed %v", i, solo)
		with := run(true)
		t.Logf("A with B downloading #%d: %v", i, with)
		// 50%, plus the 25 ms poll and 250 ms tick of slack.
		if limit := solo*3/2 + 300*time.Millisecond; with > limit {
			t.Errorf("run %d: A took %v after its last article while B downloaded, alone %v (limit %v)", i, with, solo, limit)
		}
	}
}
