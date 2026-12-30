package engine

import (
	"fmt"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/nntptest"
)

// kjob is a queued job of a protocol; the name tells protocol and number.
func kjob(kind job.Kind, n, prio int) job.Job {
	id := fmt.Sprintf("%s-%d", kind, n)
	return job.Job{ID: id, Name: id, Kind: kind, State: job.Queued, Priority: prio}
}

func capEngine(caps map[job.Kind]int, running ...job.Kind) *Engine {
	e := New(Options{MaxJobsByKind: func() map[job.Kind]int { return caps }})
	e.mu.Lock()
	for i, k := range running {
		e.running[fmt.Sprintf("r%d", i)] = &runHandle{kind: k}
	}
	e.mu.Unlock()
	return e
}

func startAll(e *Engine, queue []job.Job, free int) []string {
	p := e.pickNext(slices.Clone(queue), nil, free, false)
	var got []string
	for {
		j, ok := p.next()
		if !ok {
			return got
		}
		p.started(j)
		got = append(got, j.ID)
	}
}

// TestAdmitHoldsFullProtocolOnly: GONZBD-307. A queued job whose protocol has its cap of jobs
// downloading is held, shows protocol_full with the protocol and the limit as params, and takes no
// slot; the jobs of other protocols behind it keep starting.
// Fails if: the full protocol's job starts, the hold has no params, or it blocks other protocols.
func TestAdmitHoldsFullProtocolOnly(t *testing.T) {
	e := capEngine(map[job.Kind]int{job.KindTorrent: 1}, job.KindTorrent)
	queue := []job.Job{kjob(job.KindTorrent, 1, 0), kjob(job.KindNZB, 1, 0), kjob(job.KindNZB, 2, 0)}
	if got := startAll(e, queue, 5); !slices.Equal(got, []string{"nzb-1", "nzb-2"}) {
		t.Errorf("started %v, want both nzb jobs and no torrent", got)
	}
	h, held := e.HeldBy(queue[0])
	if !held || h.Kind != "protocol_full" || h.Params["protocol"] != "torrent" || h.Params["limit"] != 1 {
		t.Errorf("HeldBy = %+v %v, want protocol_full with protocol torrent and limit 1", h, held)
	}
	if _, held := e.HeldBy(queue[1]); held {
		t.Error("a usenet job is held by the torrent cap")
	}
	// Absent and 0 mean no cap.
	e = capEngine(map[job.Kind]int{job.KindTorrent: 0}, job.KindTorrent, job.KindTorrent)
	if got := startAll(e, queue[:1], 5); len(got) != 1 {
		t.Errorf("a cap of 0 held the job: %v", got)
	}
}

// TestAdmitGlobalAndProtocolCaps: the global slots still apply on top of the caps, and a cap
// holds a protocol that has slots left.
// Fails if: a cap lets a protocol past the free slots, or the free slots let it past its cap.
func TestAdmitGlobalAndProtocolCaps(t *testing.T) {
	queue := []job.Job{kjob(job.KindTorrent, 1, 0), kjob(job.KindTorrent, 2, 0), kjob(job.KindTorrent, 3, 0), kjob(job.KindNZB, 1, 0)}
	e := capEngine(map[job.Kind]int{job.KindTorrent: 2})
	// Five slots: the cap holds the third torrent.
	if got := startAll(e, queue, 5); !slices.Equal(got, []string{"torrent-1", "torrent-2", "nzb-1"}) {
		t.Errorf("started %v, want two torrents and the nzb job", got)
	}
	// Two slots: the global limit holds the rest although the cap would allow more.
	e = capEngine(map[job.Kind]int{job.KindTorrent: 2})
	if got := startAll(e, queue, 2); !slices.Equal(got, []string{"torrent-1", "torrent-2"}) {
		t.Errorf("started %v, want the first two jobs only", got)
	}
	// Without caps nothing changes: the slots decide.
	e = capEngine(nil)
	if got := startAll(e, queue, 3); len(got) != 3 {
		t.Errorf("started %v, want three", got)
	}
}

// TestAdmitPriorityWithinProtocol: the order inside one protocol is the queue order and priority as
// before; the cap only decides how many start.
// Fails if: a lower priority job of a capped protocol starts before a higher one.
func TestAdmitPriorityWithinProtocol(t *testing.T) {
	e := capEngine(map[job.Kind]int{job.KindTorrent: 2}, job.KindTorrent)
	queue := []job.Job{kjob(job.KindTorrent, 1, 0), kjob(job.KindTorrent, 2, 1), kjob(job.KindTorrent, 3, 0), kjob(job.KindNZB, 1, 0)}
	if got := startAll(e, queue, 5); !slices.Equal(got, []string{"torrent-2", "nzb-1"}) {
		t.Errorf("started %v, want the high priority torrent (one place is left) and the nzb job", got)
	}
}

// TestLowerCapKeepsRunningJobs: lowering a cap below the jobs that download stops none of them; it
// holds new jobs of that protocol until the running ones finish.
// Fails if: a running job is stopped or returned to the queue when the cap drops.
func TestLowerCapKeepsRunningJobs(t *testing.T) {
	v := newEnv(t)
	rel := smallRelease(41)
	oneServer(v, t, rel, nntptest.Options{Latency: 250 * time.Millisecond}, 4)
	a, b, c := v.submit("a", rel), v.submit("b", rel), v.submit("c", rel)
	var cap atomic.Int64
	cap.Store(2)
	eng := v.engine(func(o *Options) {
		o.MaxJobs = func() int { return 3 }
		o.MaxJobsByKind = func() map[job.Kind]int { return map[job.Kind]int{job.KindNZB: int(cap.Load())} }
	})
	v.start(eng)
	waitFor(t, wait, "two jobs downloading", func() bool {
		n := 0
		for _, id := range []string{a.ID, b.ID, c.ID} {
			if v.state(id).State == job.Downloading {
				n++
			}
		}
		return n == 2
	})
	time.Sleep(600 * time.Millisecond) // a few ticks: the third stays held
	if got := v.state(c.ID).State; got != job.Queued {
		t.Fatalf("the third job is %s with a cap of 2, want queued", got)
	}
	if h, held := eng.HeldBy(v.state(c.ID)); !held || h.Kind != "protocol_full" {
		t.Errorf("HeldBy = %+v %v, want protocol_full", h, held)
	}
	cap.Store(1)
	time.Sleep(600 * time.Millisecond)
	for _, id := range []string{a.ID, b.ID} {
		if st := v.state(id).State; st == job.Queued || st == job.Failed || st == job.Cancelled {
			t.Fatalf("running job %s is %s after the cap dropped to 1, want it to keep going", id, st)
		}
	}
	if v.state(a.ID).State == job.Downloading && v.state(b.ID).State == job.Downloading {
		if got := v.state(c.ID).State; got != job.Queued {
			t.Fatalf("the third job is %s, want queued while two run over a cap of 1", got)
		}
	}
	for _, id := range []string{a.ID, b.ID, c.ID} {
		if done := v.waitState(id, wait, job.Completed, job.Failed); done.State != job.Completed {
			t.Fatalf("job %s ended %s %q", id, done.State, done.Explanation)
		}
	}
}
