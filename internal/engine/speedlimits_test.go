package engine

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// fakeLimits is a Limits source the test changes while the engine reads it.
type fakeLimits struct {
	mu sync.Mutex
	l  SpeedLimits
}

func (f *fakeLimits) get() SpeedLimits { f.mu.Lock(); defer f.mu.Unlock(); return f.l }
func (f *fakeLimits) set(l SpeedLimits) {
	f.mu.Lock()
	f.l = l
	f.mu.Unlock()
}

// TestGlobalLimitSharedWithTorrents fails if the global limit stops being one budget for every
// protocol (GONZBD-251): torrents must get what the Usenet and direct downloads leave of it but at
// least half of it, what the torrents receive must be charged to the same budget so the others wait
// for it, the torrent limit and the upload limit must hold on their own, and the global limit must
// not cap the upload.
func TestGlobalLimitSharedWithTorrents(t *testing.T) {
	fl := &fakeLimits{l: SpeedLimits{Global: 1000}}
	e := New(Options{Limits: fl.get})
	e.refreshLimits()
	r := &jobRun{e: e}
	t0 := time.Now()

	// Nobody else downloads: the torrents may use the whole global limit.
	e.shareAt(t0)
	if l := e.torrentLimitsAt(r, t0.Add(time.Second)); l.ClientDown != 1000 || l.Down != 0 {
		t.Errorf("alone: limits %+v, want the whole global limit 1000 for all torrents", l)
	}

	// Usenet and direct downloads take 800 B/s of it over a second: the torrents get the rest.
	e.lim.taken.Add(800)
	if l := e.torrentLimitsAt(r, t0.Add(2*time.Second)); l.ClientDown != 600 {
		t.Errorf("sharing: ClientDown = %d, want 600: the others' averaged 400 B/s taken off the budget", l.ClientDown)
	}
	// Taking 1000 B/s: the torrents keep half of the budget, they are never starved.
	for i := 3; i < 12; i++ {
		e.lim.taken.Add(1000)
		e.torrentLimitsAt(r, t0.Add(time.Duration(i)*time.Second))
	}
	e.lim.taken.Add(1000)
	if l := e.torrentLimitsAt(r, t0.Add(12*time.Second)); l.ClientDown != 500 {
		t.Errorf("busy: ClientDown = %d, want half of the global limit, 500", l.ClientDown)
	}

	// What the torrents receive is charged to the budget the others take from.
	e.lim.setRate(0)
	e.lim.setRate(1000)
	e.chargeTorrent(600)
	e.lim.mu.Lock()
	tok := e.lim.tokens
	e.lim.mu.Unlock()
	if tok > -500 {
		t.Errorf("tokens after the torrents received 600 B = %.0f, want debt the other protocols wait for", tok)
	}
	e.chargeTorrent(100_000)
	e.lim.mu.Lock()
	tok = e.lim.tokens
	e.lim.mu.Unlock()
	if tok < -2100 {
		t.Errorf("the debt of the torrents grew to %.0f, want it bounded at two seconds of the limit", tok)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	if err := e.lim.take(ctx, 10); err == nil {
		t.Error("a Usenet read did not wait while the torrents had the budget in debt")
	}

	// The torrent limit caps the torrents below the share; the upload limit is its own and the
	// global limit does not cap it.
	fl.set(SpeedLimits{Global: 1000, Torrent: 300, TorrentUp: 5000})
	e.refreshLimits()
	e2 := New(Options{Limits: fl.get})
	e2.refreshLimits()
	if l := e2.torrentLimitsAt(&jobRun{e: e2}, t0); l.ClientDown != 300 || l.ClientUp != 5000 {
		t.Errorf("limits %+v, want download 300 (torrent limit), upload 5000 (above the global limit)", l)
	}

	// No global limit: nothing is shared and nothing is charged.
	fl.set(SpeedLimits{Torrent: 700})
	e2.refreshLimits()
	if l := e2.torrentLimitsAt(&jobRun{e: e2}, t0); l.ClientDown != 700 {
		t.Errorf("without a global limit: %+v, want the torrent limit 700", l)
	}
	e2.chargeTorrent(1 << 20)
	e2.lim.mu.Lock()
	if e2.lim.tokens != 0 {
		t.Errorf("the torrents were charged against no limit: %.0f", e2.lim.tokens)
	}
	e2.lim.mu.Unlock()
}

// TestEngineAppliesTheGroupLimits fails if the limits the engine is given do not reach the limiters
// of the groups, or an alternative change is not picked up by SetBandwidthLimit.
func TestEngineAppliesTheGroupLimits(t *testing.T) {
	fl := &fakeLimits{l: SpeedLimits{Global: 9000, Usenet: 4000, Direct: 3000, Torrent: 2000, TorrentUp: 1000}}
	e := New(Options{Limits: fl.get})
	e.refreshLimits()
	if e.lim.bps() != 9000 || e.usenetLim.bps() != 4000 || e.directLim.bps() != 3000 {
		t.Errorf("limiters: global %d usenet %d direct %d", e.lim.bps(), e.usenetLim.bps(), e.directLim.bps())
	}
	fl.set(SpeedLimits{Global: 500, Usenet: 500, Direct: 500})
	e.SetBandwidthLimit(12345) // the stored value is read from Limits, whatever the argument says
	if e.lim.bps() != 500 || e.usenetLim.bps() != 500 || e.directLim.bps() != 500 {
		t.Errorf("after a change: global %d usenet %d direct %d", e.lim.bps(), e.usenetLim.bps(), e.directLim.bps())
	}
	if e.torrentDown.Load() != 0 || e.torrentUp.Load() != 0 {
		t.Errorf("torrent limits %d/%d, want none", e.torrentDown.Load(), e.torrentUp.Load())
	}
	// Without a Limits source SetBandwidthLimit is the global limit, as before.
	e = New(Options{})
	e.SetBandwidthLimit(777)
	if e.lim.bps() != 777 {
		t.Errorf("global limit = %d, want 777", e.lim.bps())
	}
}

// TestUsenetGroupLimit fails if the limit of the Usenet group does not hold the NZB downloads back
// while the global limit is off.
func TestUsenetGroupLimit(t *testing.T) {
	run := func(t *testing.T, l SpeedLimits) time.Duration {
		v := newEnv(t)
		rel := bandwidthRelease(16, 3)
		oneServer(v, t, rel, nntptest.Options{}, 3)
		j := v.submit("grp", rel)
		start := time.Now()
		v.start(v.engine(func(o *Options) { o.Limits = func() SpeedLimits { return l } }))
		if done := v.waitState(j.ID, wait, job.Completed, job.Failed); done.State != job.Completed {
			t.Fatalf("state %s: %s", done.State, done.Explanation)
		}
		return time.Since(start)
	}
	free := run(t, SpeedLimits{})
	limited := run(t, SpeedLimits{Usenet: 1 << 20})
	if limited < 2*time.Second || limited < free+time.Second {
		t.Errorf("3 MiB at a Usenet limit of 1 MiB/s took %v (%v without a limit): the group limit did not hold", limited, free)
	}
}
