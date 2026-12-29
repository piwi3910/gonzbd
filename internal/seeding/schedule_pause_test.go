package seeding

import (
	"context"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/store"
)

// TestPauseSeedingWindowNotCounted (GONZBD-322): the pause a pause_seeding rule sets is the pause of
// GONZBD-312 and is read from the same setting the torrent client and the manager read, so the window
// is left out of the seed time like any pause. A clock moved 100 minutes ahead inside the window does
// not end a seed with a goal of 90 minutes; the 91 minutes of seeding after the window do.
// Fails if: the setting a rule writes is not the one the manager reads, or the window counts toward the goal.
func TestPauseSeedingWindowNotCounted(t *testing.T) {
	f := newFixture(t, pausedFiles)
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "s.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	sets := settings.New(st)
	var skew atomic.Int64
	ctx, cancel := context.WithCancel(context.Background())
	m := f.manager(ctx, func(o *Options) {
		o.Paused = sets.SeedingPausedCached
		o.Now = func() time.Time { return time.Now().Add(time.Duration(skew.Load())) }
		o.Policy = func(context.Context, job.Job) Policy { return Policy{Enabled: true, Minutes: 90} }
	})
	defer func() { cancel(); m.Wait() }()
	if err := m.Begin(ctx, f.j, f.ownFolder(), f.size); err != nil {
		t.Fatal(err)
	}
	if ch, err := sets.ScheduleSeedingPause(ctx, true); err != nil || !ch { // the window opens
		t.Fatalf("window opens: %v %v", ch, err)
	}
	time.Sleep(200 * time.Millisecond)
	skew.Store(int64(100 * time.Minute))
	time.Sleep(300 * time.Millisecond)
	if ch, err := sets.ScheduleSeedingPause(ctx, false); err != nil || !ch { // the window ends
		t.Fatalf("window ends: %v %v", ch, err)
	}
	time.Sleep(300 * time.Millisecond)
	if rec, _ := f.jobs.Seed(ctx, f.j.ID); rec.State != job.SeedSeeding || rec.PausedSeconds < 99*60 {
		t.Fatalf("after a window of 100 minutes: %+v, want a seed that goes on with the window recorded as paused", rec)
	}
	skew.Add(int64(91 * time.Minute))
	if rec := f.waitEnded(t); rec.Reason != job.SeedReasonTime {
		t.Errorf("the seed ended for %q, want %q", rec.Reason, job.SeedReasonTime)
	}
}
